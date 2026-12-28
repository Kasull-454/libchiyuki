//go:build linux && (amd64 || arm64)

package glass

import (
	"sync"

	"github.com/ebitengine/purego"

	"github.com/Kasull-454/libchiyuki/internal/wl"
)

// The blur behind a Wayland surface, through internal/wl. Two protocols,
// the first the compositor has:
//
// ext-background-effect-v1 (wayland-protocols staging; KWin 6.7 and later,
// which no longer announce KDE's own):
//
//	ext_background_effect_manager_v1: destroy() (destructor), get_background_effect(new_id ext_background_effect_surface_v1, object wl_surface)
//	                                  event capabilities(uint flags): blur = 1
//	ext_background_effect_surface_v1: destroy() (destructor), set_blur_region(object wl_region, allow-null)
//
// org_kde_kwin_blur (plasma-wayland-protocols; older KWin):
//
//	org_kde_kwin_blur_manager: create(new_id org_kde_kwin_blur, object wl_surface), unset(object wl_surface)
//	org_kde_kwin_blur:         commit(), set_region(object wl_region, allow-null), release() (destructor)
//
// Both are double-buffered: the region applies with the surface's next
// commit, which GTK makes with its next frame.

var protocols struct {
	once                   sync.Once
	extManager, extSurface *wl.Interface
	kdeManager, kdeBlur    *wl.Interface
	caps                   uintptr // the capabilities listener
}

// capabilities is what the capabilities event says, while a roundtrip
// dispatches it, on the main thread.
var capabilities uint32

// capBlur is ext_background_effect_manager_v1.capability.blur.
const capBlur = 1

func declare() {
	p := &protocols
	p.once.Do(func() {
		p.extSurface = wl.Declare("ext_background_effect_surface_v1", 1)
		p.extManager = wl.Declare("ext_background_effect_manager_v1", 1)
		p.extSurface.SetRequests(
			wl.Message{Name: "destroy"},
			wl.Message{Name: "set_blur_region", Signature: "?o", Types: []uintptr{wl.Region}},
		)
		p.extManager.SetRequests(
			wl.Message{Name: "destroy"},
			wl.Message{Name: "get_background_effect", Signature: "no", Types: []uintptr{p.extSurface.Ptr(), wl.Surface}},
		)
		p.extManager.SetEvents(wl.Message{Name: "capabilities", Signature: "u", Types: []uintptr{0}})

		p.kdeBlur = wl.Declare("org_kde_kwin_blur", 1)
		p.kdeManager = wl.Declare("org_kde_kwin_blur_manager", 1)
		p.kdeBlur.SetRequests(
			wl.Message{Name: "commit"},
			wl.Message{Name: "set_region", Signature: "?o", Types: []uintptr{wl.Region}},
			wl.Message{Name: "release"},
		)
		p.kdeManager.SetRequests(
			wl.Message{Name: "create", Signature: "no", Types: []uintptr{p.kdeBlur.Ptr(), wl.Surface}},
			wl.Message{Name: "unset", Signature: "o", Types: []uintptr{wl.Surface}},
		)
		p.caps = purego.NewCallback(func(data, manager, flags uintptr) uintptr {
			capabilities = uint32(flags)
			return 0
		})
	})
}

// client is what this package binds on a display: the compositor, for
// regions, and a blur manager.
type client struct {
	wl                *wl.Client
	compositor        uintptr
	compositorVersion uint32
	manager           uintptr
	ext               bool // ext-background-effect, else org_kde_kwin_blur
}

var (
	clientsMu sync.Mutex
	clients   = map[uintptr]*client{} // wl_display → client, nil where there is no blur
)

// connect binds the compositor and a blur manager on display, once.
func connect(display uintptr) *client {
	clientsMu.Lock()
	defer clientsMu.Unlock()
	if c, ok := clients[display]; ok {
		return c
	}
	clients[display] = nil
	w := wl.Connect(display)
	if w == nil {
		return nil
	}
	declare()
	p := &protocols
	c := &client{wl: w}
	c.compositor, c.compositorVersion = w.Bind("wl_compositor", wl.Compositor, 4)
	if c.compositor == 0 {
		return nil
	}
	if m, _ := w.Bind("ext_background_effect_manager_v1", p.extManager.Ptr(), 1); m != 0 {
		c.manager, c.ext = m, true
		capabilities = 0
		wl.AddListener(m, p.caps)
		w.Roundtrip() // the capabilities come with the bind
		debugf("ext_background_effect_manager_v1, capabilities %#x", capabilities)
		if capabilities&capBlur == 0 {
			// KWin's blur effect is off: no blur, until it is turned on
			// and the app restarts.
			return nil
		}
	} else if m, _ := w.Bind("org_kde_kwin_blur_manager", p.kdeManager.Ptr(), 1); m != 0 {
		c.manager = m
		debugf("org_kde_kwin_blur_manager")
	} else {
		debugf("no blur protocol among %d globals", len(w.Globals))
		return nil
	}
	clients[display] = c
	return c
}

// wlBlur is a surface's blur object.
type wlBlur struct {
	c    *client
	blur uintptr
}

// blurFor makes the blur object of a surface, nil where there is no blur.
func blurFor(display, surface uintptr) *wlBlur {
	if display == 0 || surface == 0 {
		return nil
	}
	c := connect(display)
	if c == nil {
		return nil
	}
	p := &protocols
	var b uintptr
	if c.ext {
		b = wl.Marshal(c.manager, 1, p.extSurface.Ptr(), 1, 0, 0, uint64(surface)) // get_background_effect
	} else {
		b = wl.Marshal(c.manager, 0, p.kdeBlur.Ptr(), 1, 0, 0, uint64(surface)) // create
	}
	if b == 0 {
		return nil
	}
	return &wlBlur{c: c, blur: b}
}

// set blurs rects behind the surface, or nothing for none, from its next
// commit.
func (b *wlBlur) set(rects [][4]int) bool {
	c := b.c
	var region uintptr
	if rects != nil {
		region = wl.Marshal(c.compositor, 1, wl.Region, c.compositorVersion, 0, 0) // create_region
		if region == 0 {
			return false
		}
		for _, r := range rects {
			wl.Marshal(region, 1, 0, c.compositorVersion, 0, // wl_region.add
				uint64(uint32(int32(r[0]))), uint64(uint32(int32(r[1]))), uint64(uint32(int32(r[2]))), uint64(uint32(int32(r[3]))))
		}
	}
	wl.Marshal(b.blur, 1, 0, 1, 0, uint64(region)) // set_blur_region, set_region
	if !c.ext {
		wl.Marshal(b.blur, 0, 0, 1, 0) // org_kde_kwin_blur.commit
	}
	if region != 0 {
		wl.Marshal(region, 0, 0, c.compositorVersion, wl.MarshalDestroy) // wl_region.destroy
	}
	c.wl.Flush()
	return true
}

func (b *wlBlur) release() {
	op := uint32(2) // org_kde_kwin_blur.release
	if b.c.ext {
		op = 0 // ext_background_effect_surface_v1.destroy
	}
	wl.Marshal(b.blur, op, 0, 1, wl.MarshalDestroy)
	b.c.wl.Flush()
}
