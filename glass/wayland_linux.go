//go:build linux && (amd64 || arm64)

package glass

import (
	"log"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// The blur behind a Wayland surface, spoken through libwayland-client
// without cgo: the interfaces are laid out in memory as wayland-scanner
// would write them in C, and requests go through
// wl_proxy_marshal_array_flags. Two protocols, the first the compositor
// has:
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

// wlMessage and wlInterface are struct wl_message and struct wl_interface.
type wlMessage struct {
	name, signature uintptr // const char *
	types           uintptr // const struct wl_interface **
}

type wlInterface struct {
	name        uintptr
	version     int32
	methodCount int32
	methods     uintptr
	eventCount  int32
	_           int32
	events      uintptr
}

// wlMarshalDestroy is WL_MARSHAL_FLAG_DESTROY.
const wlMarshalDestroy = 1

var wl struct {
	once sync.Once
	ok   bool

	marshal       func(proxy uintptr, opcode uint32, iface uintptr, version, flags uint32, args unsafe.Pointer) uintptr
	addListener   func(proxy, listener, data uintptr) int32
	version       func(proxy uintptr) uint32
	createQueue   func(display uintptr) uintptr
	createWrapper func(proxy uintptr) uintptr
	wrapperDstroy func(wrapper uintptr)
	setQueue      func(proxy, queue uintptr)
	roundtripQ    func(display, queue uintptr) int32
	flush         func(display uintptr) int32

	registryIface, compositorIface, regionIface, surfaceIface uintptr

	// keep holds what the interfaces point to, which Go must not free.
	keep []any

	extManager, extSurface *wlInterface
	kdeManager, kdeBlur    *wlInterface
}

// cstr is a C string that stays alive in wl.keep.
func cstr(s string) uintptr {
	b := append([]byte(s), 0)
	wl.keep = append(wl.keep, b)
	return uintptr(unsafe.Pointer(&b[0]))
}

// types is a const struct wl_interface *[] that stays alive in wl.keep;
// a 0 entry is an argument that is not an object.
func types(ifaces ...uintptr) uintptr {
	t := make([]uintptr, max(len(ifaces), 1))
	copy(t, ifaces)
	wl.keep = append(wl.keep, t)
	return uintptr(unsafe.Pointer(&t[0]))
}

func messages(ms ...wlMessage) uintptr {
	wl.keep = append(wl.keep, ms)
	return uintptr(unsafe.Pointer(&ms[0]))
}

func ptr(i *wlInterface) uintptr { return uintptr(unsafe.Pointer(i)) }

func loadWayland() bool {
	wl.once.Do(func() {
		lib, err := purego.Dlopen("libwayland-client.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			log.Printf("glass: %v", err)
			return
		}
		sym := func(name string) uintptr {
			p, err := purego.Dlsym(lib, name)
			if err != nil {
				return 0
			}
			return p
		}
		if sym("wl_proxy_marshal_array_flags") == 0 { // libwayland 1.20
			log.Printf("glass: libwayland-client has no wl_proxy_marshal_array_flags")
			return
		}
		purego.RegisterLibFunc(&wl.marshal, lib, "wl_proxy_marshal_array_flags")
		purego.RegisterLibFunc(&wl.addListener, lib, "wl_proxy_add_listener")
		purego.RegisterLibFunc(&wl.version, lib, "wl_proxy_get_version")
		purego.RegisterLibFunc(&wl.createQueue, lib, "wl_display_create_queue")
		purego.RegisterLibFunc(&wl.createWrapper, lib, "wl_proxy_create_wrapper")
		purego.RegisterLibFunc(&wl.wrapperDstroy, lib, "wl_proxy_wrapper_destroy")
		purego.RegisterLibFunc(&wl.setQueue, lib, "wl_proxy_set_queue")
		purego.RegisterLibFunc(&wl.roundtripQ, lib, "wl_display_roundtrip_queue")
		purego.RegisterLibFunc(&wl.flush, lib, "wl_display_flush")
		wl.registryIface = sym("wl_registry_interface")
		wl.compositorIface = sym("wl_compositor_interface")
		wl.regionIface = sym("wl_region_interface")
		wl.surfaceIface = sym("wl_surface_interface")
		if wl.registryIface == 0 || wl.compositorIface == 0 || wl.regionIface == 0 || wl.surfaceIface == 0 {
			return
		}

		// ext-background-effect-v1.
		extSurface := &wlInterface{name: cstr("ext_background_effect_surface_v1"), version: 1, methodCount: 2}
		extManager := &wlInterface{name: cstr("ext_background_effect_manager_v1"), version: 1, methodCount: 2, eventCount: 1}
		wl.keep = append(wl.keep, extSurface, extManager)
		extSurface.methods = messages(
			wlMessage{cstr("destroy"), cstr(""), types()},
			wlMessage{cstr("set_blur_region"), cstr("?o"), types(wl.regionIface)},
		)
		extManager.methods = messages(
			wlMessage{cstr("destroy"), cstr(""), types()},
			wlMessage{cstr("get_background_effect"), cstr("no"), types(ptr(extSurface), wl.surfaceIface)},
		)
		extManager.events = messages(wlMessage{cstr("capabilities"), cstr("u"), types(0)})

		// org_kde_kwin_blur.
		kdeBlur := &wlInterface{name: cstr("org_kde_kwin_blur"), version: 1, methodCount: 3}
		kdeManager := &wlInterface{name: cstr("org_kde_kwin_blur_manager"), version: 1, methodCount: 2}
		wl.keep = append(wl.keep, kdeBlur, kdeManager)
		kdeBlur.methods = messages(
			wlMessage{cstr("commit"), cstr(""), types()},
			wlMessage{cstr("set_region"), cstr("?o"), types(wl.regionIface)},
			wlMessage{cstr("release"), cstr(""), types()},
		)
		kdeManager.methods = messages(
			wlMessage{cstr("create"), cstr("no"), types(ptr(kdeBlur), wl.surfaceIface)},
			wlMessage{cstr("unset"), cstr("o"), types(wl.surfaceIface)},
		)
		wl.extManager, wl.extSurface, wl.kdeManager, wl.kdeBlur = extManager, extSurface, kdeManager, kdeBlur
		wl.ok = true
	})
	return wl.ok
}

// client is what this package binds on a wl_display, on its own queue so
// that GTK's dispatching never sees it.
type client struct {
	display, queue    uintptr
	compositor        uintptr
	compositorVersion uint32
	manager           uintptr
	ext               bool // ext-background-effect, else org_kde_kwin_blur
}

var (
	clientsMu sync.Mutex
	clients   = map[uintptr]*client{} // wl_display → client, nil where there is no blur

	// globals is filled by the registry listener, caps by the manager's,
	// during a roundtrip on the main thread.
	globals map[string]global
	caps    uint32
	// registryListener is struct wl_registry_listener (global,
	// global_remove), capsListener ext_background_effect_manager_v1's.
	registryListener *[2]uintptr
	capsListener     *[1]uintptr
)

type global struct{ name, version uint32 }

// capBlur is ext_background_effect_manager_v1.capability.blur.
const capBlur = 1

func goString(p uintptr) string {
	if p == 0 {
		return ""
	}
	b := *(**byte)(unsafe.Pointer(&p)) // a C pointer, which Go does not move
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(b), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(b, n))
}

// connect binds wl_compositor and a blur manager on display, once.
func connect(display uintptr) *client {
	clientsMu.Lock()
	defer clientsMu.Unlock()
	if c, ok := clients[display]; ok {
		return c
	}
	clients[display] = nil
	if !loadWayland() {
		return nil
	}
	if registryListener == nil {
		registryListener = &[2]uintptr{
			purego.NewCallback(func(data, registry, name, iface, version uintptr) uintptr {
				if globals != nil {
					globals[goString(iface)] = global{uint32(name), uint32(version)}
				}
				return 0
			}),
			purego.NewCallback(func(data, registry, name uintptr) uintptr { return 0 }),
		}
		capsListener = &[1]uintptr{
			purego.NewCallback(func(data, manager, flags uintptr) uintptr {
				caps = uint32(flags)
				return 0
			}),
		}
	}
	queue := wl.createQueue(display)
	wrapper := wl.createWrapper(display)
	wl.setQueue(wrapper, queue)
	none := [1]uint64{}
	registry := wl.marshal(wrapper, 1, wl.registryIface, wl.version(wrapper), 0, unsafe.Pointer(&none[0])) // wl_display.get_registry
	wl.wrapperDstroy(wrapper)
	if registry == 0 {
		return nil
	}
	globals = map[string]global{}
	wl.addListener(registry, uintptr(unsafe.Pointer(registryListener)), 0)
	wl.roundtripQ(display, queue)
	found := globals
	globals = nil

	bind := func(g global, iface uintptr, ifaceName string, version uint32) uintptr {
		version = min(version, g.version)
		a := [4]uint64{uint64(g.name), uint64(cstr(ifaceName)), uint64(version), 0}
		return wl.marshal(registry, 0, iface, version, 0, unsafe.Pointer(&a[0])) // wl_registry.bind
	}
	cg, ok := found["wl_compositor"]
	if !ok {
		return nil
	}
	c := &client{display: display, queue: queue, compositorVersion: min(cg.version, 4)}
	c.compositor = bind(cg, wl.compositorIface, "wl_compositor", c.compositorVersion)
	if g, ok := found["ext_background_effect_manager_v1"]; ok {
		c.manager, c.ext = bind(g, ptr(wl.extManager), "ext_background_effect_manager_v1", 1), true
		caps = 0
		wl.addListener(c.manager, uintptr(unsafe.Pointer(capsListener)), 0)
		wl.roundtripQ(display, queue) // the capabilities come with the bind
		debugf("ext_background_effect_manager_v1, capabilities %#x", caps)
		if caps&capBlur == 0 {
			// KWin's blur effect is off: no blur, until it is turned on
			// and the app restarts.
			return nil
		}
	} else if g, ok := found["org_kde_kwin_blur_manager"]; ok {
		c.manager = bind(g, ptr(wl.kdeManager), "org_kde_kwin_blur_manager", 1)
		debugf("org_kde_kwin_blur_manager")
	} else {
		debugf("no blur protocol among %d globals", len(found))
		return nil
	}
	if c.compositor == 0 || c.manager == 0 {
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
	a := [2]uint64{0, uint64(surface)}
	var b uintptr
	if c.ext {
		b = wl.marshal(c.manager, 1, ptr(wl.extSurface), 1, 0, unsafe.Pointer(&a[0])) // get_background_effect
	} else {
		b = wl.marshal(c.manager, 0, ptr(wl.kdeBlur), 1, 0, unsafe.Pointer(&a[0])) // create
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
	none := [1]uint64{}
	var region uintptr
	if rects != nil {
		region = wl.marshal(c.compositor, 1, wl.regionIface, c.compositorVersion, 0, unsafe.Pointer(&none[0])) // create_region
		if region == 0 {
			return false
		}
		for _, r := range rects {
			a := [4]uint64{uint64(uint32(int32(r[0]))), uint64(uint32(int32(r[1]))), uint64(uint32(int32(r[2]))), uint64(uint32(int32(r[3])))}
			wl.marshal(region, 1, 0, c.compositorVersion, 0, unsafe.Pointer(&a[0])) // wl_region.add
		}
	}
	a := [1]uint64{uint64(region)}
	wl.marshal(b.blur, 1, 0, 1, 0, unsafe.Pointer(&a[0])) // set_blur_region, set_region
	if !c.ext {
		wl.marshal(b.blur, 0, 0, 1, 0, unsafe.Pointer(&none[0])) // org_kde_kwin_blur.commit
	}
	if region != 0 {
		wl.marshal(region, 0, 0, c.compositorVersion, wlMarshalDestroy, unsafe.Pointer(&none[0])) // wl_region.destroy
	}
	wl.flush(c.display)
	return true
}

func (b *wlBlur) release() {
	none := [1]uint64{}
	op := uint32(2) // org_kde_kwin_blur.release
	if b.c.ext {
		op = 0 // ext_background_effect_surface_v1.destroy
	}
	wl.marshal(b.blur, op, 0, 1, wlMarshalDestroy, unsafe.Pointer(&none[0]))
	wl.flush(b.c.display)
}
