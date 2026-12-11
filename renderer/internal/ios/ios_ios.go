package ios

/*
#cgo CFLAGS: -fobjc-arc -Wall
#cgo LDFLAGS: -framework UIKit -framework Foundation -framework QuartzCore -framework CoreGraphics -framework CoreText
#include "host_ios.h"
*/
import "C"

import (
	"errors"
	"runtime"
	"unsafe"

	"ella.to/microui/renderer/internal/host"
)

func init() {
	// UIKit must run on the process's first thread. Goroutine 1 starts there;
	// this keeps it there.
	runtime.LockOSThread()

	var name [64]C.char
	east := C.muiTimeZone(&name[0], C.int(len(name)))
	host.SetTimeZone(C.GoString(&name[0]), int(east))
}

type iosHost struct{}

// handler receives events once Run is called. Main thread only.
var handler host.Handler

// New returns the host.
func New() host.Host { return iosHost{} }

// chars returns s's bytes for C to read during a call.
func chars(s string) (*C.char, C.int) {
	return (*C.char)(unsafe.Pointer(unsafe.StringData(s))), C.int(len(s))
}

func (iosHost) DefineFont(id int32, f host.Font) float64 {
	p, n := chars(f.Family)
	return float64(C.muiDefineFont(C.int32_t(id), C.double(f.Size), C.int(f.Weight), C.bool(f.Italic), p, n))
}

func (iosHost) RegisterFont(family string, data []byte) {
	p, n := chars(family)
	C.muiRegisterFont(p, n, unsafe.Pointer(unsafe.SliceData(data)), C.int(len(data)))
}

func (iosHost) TextWidth(font int32, s string) float64 {
	p, n := chars(s)
	return float64(C.muiTextWidth(C.int32_t(font), p, n))
}

func (iosHost) Apply(ops []byte) {
	C.muiApply((*C.uint8_t)(unsafe.Pointer(unsafe.SliceData(ops))), C.int(len(ops)))
}

func (iosHost) DefineImage(id int32, data []byte) {
	C.muiDefineImage(C.int32_t(id), unsafe.Pointer(unsafe.SliceData(data)), C.int(len(data)))
}

func (iosHost) DefineIcon(id int32, path string, solid bool) {
	p, n := chars(path)
	C.muiDefineIcon(C.int32_t(id), p, n, C.bool(solid))
}

func (iosHost) SetURL(string, int) {}

func (iosHost) SetClipboard(text string) {
	p, n := chars(text)
	C.muiSetClipboard(p, n)
}

func (iosHost) RequestFrame() { C.muiRequestFrame() }

func (iosHost) Run(h host.Handler) error {
	if handler != nil {
		return errors.New("renderer: Run called twice")
	}
	handler = h
	C.muiMain()
	return nil
}

// Stop does nothing: an iOS app does not quit itself.
func (iosHost) Stop() {}

//export muiGoEvent
func muiGoEvent(kind, slot C.int32_t, a, b, c, d, e, f C.float) {
	handler.Event(host.Event{
		Kind: host.Kind(kind), Slot: int32(slot),
		A: float32(a), B: float32(b), C: float32(c), D: float32(d), E: float32(e), F: float32(f),
	})
}

//export muiGoEdit
func muiGoEdit(slot C.int32_t, s *C.char, n C.int) {
	handler.Event(host.Event{Kind: host.Edit, Slot: int32(slot), Text: C.GoStringN(s, n)})
}

//export muiGoFrame
func muiGoFrame() { handler.Frame() }
