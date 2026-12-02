// SPDX-License-Identifier: Unlicense OR MIT

package app

import (
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"sync"
	"unsafe"
)

// Dragging out of the window (Schnapp patch, ADR-0061 of the Schnapp project). Gio's
// io/transfer moves data between handlers of one window; DragSource hands data to
// another program through the platform's drag and drop.

// DragSource describes the data of a drag that leaves the window.
type DragSource struct {
	// MIMETypes are offered to the target, most preferred first.
	MIMETypes []string
	// Data returns the content of type mime once a target asks for it (after a
	// drop). It runs on its own goroutine and may block, for example until the
	// content is rendered.
	Data func(mime string) ([]byte, error)
	// Icon, if set, is shown under the pointer while dragging, its upper left
	// corner at the pointer, in buffer pixels; at most maxDragIcon pixels per
	// side, larger icons are left out (Schnapp patch, ADR-0061 Nachtrag 3).
	Icon image.Image
	// Ended, if set, is called once when the drag ends: dropped reports that a
	// target accepted the drop and finished reading. It is called from the
	// window's event loop.
	Ended func(dropped bool)
}

// ErrDragUnsupported reports that the platform, the compositor or the current
// input state does not allow dragging out of the window: no data device, or no
// mouse button held on the window.
var ErrDragUnsupported = errors.New("app: dragging out of the window is not supported here")

// dragStarter is implemented by drivers that can drag data out of the window.
type dragStarter interface {
	startDrag(src DragSource) error
}

// StartDrag starts dragging src out of the window. It must be called while a
// mouse button is held on the window, typically when a press moved past a
// threshold; the window receives a pointer.Cancel for that press. A drag still
// running ends as cancelled.
func (w *Window) StartDrag(src DragSource) error {
	if w.driver == nil || len(src.MIMETypes) == 0 || src.Data == nil {
		return ErrDragUnsupported
	}
	d, ok := w.driver.(dragStarter)
	if !ok {
		return ErrDragUnsupported
	}
	var err error
	w.Run(func() { err = d.startDrag(src) })
	return err
}

// dragState keeps the drag of one seat, keyed by the platform's handle of the
// data source, so that events of a replaced or foreign source are ignored. It
// holds no platform resources itself.
type dragState struct {
	mu     sync.Mutex
	handle unsafe.Pointer
	src    DragSource
}

// begin records a new drag and returns the source of a drag that was still
// running, which the caller ends as cancelled after releasing its handle.
func (d *dragState) begin(handle unsafe.Pointer, src DragSource) (old DragSource, oldHandle unsafe.Pointer, hadOld bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	old, oldHandle, hadOld = d.src, d.handle, d.handle != nil
	d.handle, d.src = handle, src
	return
}

// owns reports whether handle is the source of the running drag.
func (d *dragState) owns(handle unsafe.Pointer) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return handle != nil && d.handle == handle
}

// abort forgets the running drag, if any, and returns its handle and Ended
// callback.
func (d *dragState) abort() (handle unsafe.Pointer, ended func(bool), ok bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.handle == nil {
		return nil, nil, false
	}
	handle, ended = d.handle, d.src.Ended
	d.handle, d.src = nil, DragSource{}
	return handle, ended, true
}

// data returns the data function of the running drag for handle.
func (d *dragState) data(handle unsafe.Pointer) (func(string) ([]byte, error), bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if handle == nil || d.handle != handle {
		return nil, false
	}
	return d.src.Data, true
}

// end forgets the drag of handle and returns its Ended callback; ok is false for
// any other handle (the drag ends only once).
func (d *dragState) end(handle unsafe.Pointer) (ended func(bool), ok bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if handle == nil || d.handle != handle {
		return nil, false
	}
	ended = d.src.Ended
	d.handle, d.src = nil, DragSource{}
	return ended, true
}

// maxDragIcon is the largest side of a drag icon.
const maxDragIcon = 512

// fillDragIcon writes img into mem as premultiplied ARGB8888 in little-endian
// order (wl_shm), row by row without padding.
func fillDragIcon(mem []byte, img image.Image) {
	b := img.Bounds()
	i := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
			binary.LittleEndian.PutUint32(mem[i:], uint32(c.A)<<24|uint32(c.R)<<16|uint32(c.G)<<8|uint32(c.B))
			i += 4
		}
	}
}
