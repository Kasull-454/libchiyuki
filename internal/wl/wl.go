//go:build linux && (amd64 || arm64)

// Package wl speaks Wayland protocols through libwayland-client without
// cgo: interfaces are laid out in memory as wayland-scanner writes them in
// C, and requests go through wl_proxy_marshal_array_flags (libwayland
// 1.20). Each display gets its own event queue, so that the toolkit's
// dispatching (GTK's) never sees this package's objects.
//
// Requests are supported, and events through listeners the caller makes
// (purego.NewCallback): enough for protocols that set state on a surface,
// as KDE's appmenu and the blur protocols.
package wl

import (
	"log"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// message and iface are struct wl_message and struct wl_interface.
type message struct {
	name, signature uintptr // const char *
	types           uintptr // const struct wl_interface **
}

type iface struct {
	name        uintptr
	version     int32
	methodCount int32
	methods     uintptr
	eventCount  int32
	_           int32
	events      uintptr
}

// MarshalDestroy is WL_MARSHAL_FLAG_DESTROY: the request destroys the
// proxy.
const MarshalDestroy = 1

var lib struct {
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

	// keep holds what interfaces point to, which Go must not free.
	keep []any
}

// The core interfaces, from libwayland-client.
var Registry, Compositor, Region, Surface uintptr

// Load loads libwayland-client, once; false where it is missing or too
// old.
func Load() bool {
	lib.once.Do(func() {
		h, err := purego.Dlopen("libwayland-client.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			log.Printf("wl: %v", err)
			return
		}
		sym := func(name string) uintptr {
			p, err := purego.Dlsym(h, name)
			if err != nil {
				return 0
			}
			return p
		}
		if sym("wl_proxy_marshal_array_flags") == 0 {
			log.Printf("wl: libwayland-client has no wl_proxy_marshal_array_flags")
			return
		}
		purego.RegisterLibFunc(&lib.marshal, h, "wl_proxy_marshal_array_flags")
		purego.RegisterLibFunc(&lib.addListener, h, "wl_proxy_add_listener")
		purego.RegisterLibFunc(&lib.version, h, "wl_proxy_get_version")
		purego.RegisterLibFunc(&lib.createQueue, h, "wl_display_create_queue")
		purego.RegisterLibFunc(&lib.createWrapper, h, "wl_proxy_create_wrapper")
		purego.RegisterLibFunc(&lib.wrapperDstroy, h, "wl_proxy_wrapper_destroy")
		purego.RegisterLibFunc(&lib.setQueue, h, "wl_proxy_set_queue")
		purego.RegisterLibFunc(&lib.roundtripQ, h, "wl_display_roundtrip_queue")
		purego.RegisterLibFunc(&lib.flush, h, "wl_display_flush")
		Registry, Compositor = sym("wl_registry_interface"), sym("wl_compositor_interface")
		Region, Surface = sym("wl_region_interface"), sym("wl_surface_interface")
		lib.ok = Registry != 0 && Compositor != 0 && Region != 0 && Surface != 0
	})
	return lib.ok
}

// cstr is a C string kept alive for the process.
func cstr(s string) uintptr {
	b := append([]byte(s), 0)
	lib.keep = append(lib.keep, b)
	return uintptr(unsafe.Pointer(&b[0]))
}

// Message is a request (or event) of an interface: its name, its signature
// as wayland-scanner writes it ("no", "?o", "ss"…), and the interfaces of
// its object and new_id arguments, 0 for the others.
type Message struct {
	Name, Signature string
	Types           []uintptr
}

// Interface is an interface being declared; Ptr is its struct
// wl_interface *, to pass where an interface is wanted.
type Interface struct{ i *iface }

// Declare declares an interface of name and version, its requests to be
// set with SetRequests (an interface's requests may name the interface).
func Declare(name string, version int) *Interface {
	i := &iface{name: cstr(name), version: int32(version)}
	lib.keep = append(lib.keep, i)
	return &Interface{i}
}

// Ptr is the interface's struct wl_interface *.
func (x *Interface) Ptr() uintptr { return uintptr(unsafe.Pointer(x.i)) }

// SetRequests sets the interface's requests, in their order in the XML.
func (x *Interface) SetRequests(ms ...Message) {
	out := x.messages(ms)
	x.i.methodCount = int32(len(out))
	if len(out) > 0 {
		x.i.methods = uintptr(unsafe.Pointer(&out[0]))
	}
}

// messages lays ms out as struct wl_message[], kept alive.
func (x *Interface) messages(ms []Message) []message {
	out := make([]message, len(ms))
	for k, m := range ms {
		types := make([]uintptr, max(len(m.Types), 1))
		copy(types, m.Types)
		lib.keep = append(lib.keep, types)
		out[k] = message{cstr(m.Name), cstr(m.Signature), uintptr(unsafe.Pointer(&types[0]))}
	}
	lib.keep = append(lib.keep, out)
	return out
}

// SetEvents sets the interface's events, in their order in the XML.
func (x *Interface) SetEvents(ms ...Message) {
	out := x.messages(ms)
	x.i.eventCount = int32(len(out))
	if len(out) > 0 {
		x.i.events = uintptr(unsafe.Pointer(&out[0]))
	}
}

// AddListener sets proxy's listener: one callback (purego.NewCallback) per
// event, in their order. The listener stays alive for the process.
func AddListener(proxy uintptr, callbacks ...uintptr) {
	l := append([]uintptr(nil), callbacks...)
	lib.keep = append(lib.keep, l)
	lib.addListener(proxy, uintptr(unsafe.Pointer(&l[0])), 0)
}

// Roundtrip sends the requests made and waits for the compositor to have
// answered them, dispatching the events of this package's queue (on the
// main thread, as GTK's display is).
func (c *Client) Roundtrip() { lib.roundtripQ(c.Display, c.Queue) }

// Marshal sends request opcode on proxy with args, each an argument as a
// union wl_argument: integers and object pointers as they are, 0 for a
// new_id, strings from CString. iface and version are those of the object a
// new_id makes, 0 otherwise. It returns the new object, or 0.
func Marshal(proxy uintptr, opcode uint32, iface uintptr, version, flags uint32, args ...uint64) uintptr {
	a := append(args, 0) // never empty
	return lib.marshal(proxy, opcode, iface, version, flags, unsafe.Pointer(&a[0]))
}

// CString is a string argument: keep b alive until Marshal returns.
func CString(s string) (b []byte, arg uint64) {
	b = append([]byte(s), 0)
	return b, uint64(uintptr(unsafe.Pointer(&b[0])))
}

// Global is a global of the registry.
type Global struct{ Name, Version uint32 }

// Client is this package's connection to a display.
type Client struct {
	Display, Queue, registry uintptr
	Globals                  map[string]Global
}

var (
	clientsMu sync.Mutex
	clients   = map[uintptr]*Client{}

	// filling is the client whose registry the listener fills during a
	// roundtrip, on the main thread.
	filling  *Client
	listener *[2]uintptr
)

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

// Connect returns the client of display (a struct wl_display *), with the
// registry's globals, once per display; nil where libwayland is missing.
// Call it on the thread that dispatches the display (GTK's main thread).
func Connect(display uintptr) *Client {
	clientsMu.Lock()
	defer clientsMu.Unlock()
	if c, ok := clients[display]; ok {
		return c
	}
	clients[display] = nil
	if display == 0 || !Load() {
		return nil
	}
	if listener == nil {
		listener = &[2]uintptr{
			purego.NewCallback(func(data, registry, name, ifc, version uintptr) uintptr {
				if filling != nil {
					filling.Globals[goString(ifc)] = Global{uint32(name), uint32(version)}
				}
				return 0
			}),
			purego.NewCallback(func(data, registry, name uintptr) uintptr { return 0 }),
		}
	}
	c := &Client{Display: display, Queue: lib.createQueue(display), Globals: map[string]Global{}}
	wrapper := lib.createWrapper(display)
	lib.setQueue(wrapper, c.Queue)
	c.registry = Marshal(wrapper, 1, Registry, lib.version(wrapper), 0, 0) // wl_display.get_registry
	lib.wrapperDstroy(wrapper)
	if c.registry == 0 {
		return nil
	}
	lib.addListener(c.registry, uintptr(unsafe.Pointer(listener)), 0)
	filling = c
	lib.roundtripQ(display, c.Queue)
	filling = nil
	clients[display] = c
	return c
}

// Bind binds the global of interface name (iface its declaration), at its
// version or maxVersion, whichever is lower; 0 where there is none.
func (c *Client) Bind(name string, iface uintptr, maxVersion uint32) (proxy uintptr, version uint32) {
	g, ok := c.Globals[name]
	if !ok {
		return 0, 0
	}
	version = min(g.Version, maxVersion)
	b, s := CString(name)
	proxy = Marshal(c.registry, 0, iface, version, 0, uint64(g.Name), s, uint64(version), 0) // wl_registry.bind
	runtime.KeepAlive(b)
	return proxy, version
}

// Flush sends the requests made.
func (c *Client) Flush() { lib.flush(c.Display) }
