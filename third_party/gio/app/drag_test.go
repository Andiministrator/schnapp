// SPDX-License-Identifier: Unlicense OR MIT

package app

import (
	"image"
	"image/color"
	"testing"
	"unsafe"
)

// Schnapp patch (ADR-0061): the drag of a seat ends once, events of other or
// replaced sources are ignored, and a new drag hands back the running one.
func TestDragState(t *testing.T) {
	var d dragState
	var x, y, z [1]byte
	h10, h11, h20 := unsafe.Pointer(&x), unsafe.Pointer(&y), unsafe.Pointer(&z)
	if d.owns(nil) || d.owns(h10) {
		t.Fatal("empty state owns a source")
	}
	var endedA []bool
	a := DragSource{MIMETypes: []string{"image/png"}, Data: func(string) ([]byte, error) { return []byte("a"), nil },
		Ended: func(dropped bool) { endedA = append(endedA, dropped) }}
	if _, _, had := d.begin(h10, a); had {
		t.Fatal("first drag reports an old one")
	}
	if get, ok := d.data(h10); !ok || get == nil {
		t.Fatal("no data function for the running drag")
	}
	if _, ok := d.data(h11); ok {
		t.Error("data for a foreign source")
	}
	if _, ok := d.end(h11); ok {
		t.Error("foreign source ended the drag")
	}
	b := DragSource{MIMETypes: []string{"text/uri-list"}, Data: a.Data}
	old, oldHandle, had := d.begin(h20, b)
	if !had || oldHandle != h10 || old.Ended == nil {
		t.Fatalf("replaced drag not handed back: %v %p", had, oldHandle)
	}
	old.Ended(false)
	if _, ok := d.end(h10); ok {
		t.Error("replaced source still ends the drag")
	}
	ended, ok := d.end(h20)
	if !ok || ended != nil {
		t.Errorf("end of the running drag: %v", ok)
	}
	if _, ok := d.end(h20); ok || d.owns(h20) {
		t.Error("drag ended twice")
	}
	if len(endedA) != 1 || endedA[0] {
		t.Errorf("Ended of the first drag %v", endedA)
	}
}

func TestStartDragWithoutDriver(t *testing.T) {
	var w Window
	if err := w.StartDrag(DragSource{MIMETypes: []string{"image/png"}, Data: func(string) ([]byte, error) { return nil, nil }}); err != ErrDragUnsupported {
		t.Errorf("StartDrag without driver: %v", err)
	}
}

func TestFillDragIcon(t *testing.T) {
	img := image.NewNRGBA(image.Rect(3, 5, 5, 6))
	img.SetNRGBA(3, 5, color.NRGBA{R: 255, G: 128, B: 0, A: 128})
	img.SetNRGBA(4, 5, color.NRGBA{R: 1, G: 2, B: 3, A: 255})
	mem := make([]byte, 8)
	fillDragIcon(mem, img)
	// Premultiplied ARGB8888, little-endian: B, G, R, A.
	want := []byte{0, 64, 128, 128, 3, 2, 1, 255}
	for i := range want {
		if mem[i] != want[i] {
			t.Fatalf("pixels %v, want %v", mem, want)
		}
	}
}

func TestDragStateAbort(t *testing.T) {
	var d dragState
	if _, _, ok := d.abort(); ok {
		t.Fatal("abort without drag")
	}
	var a int
	h := unsafe.Pointer(&a)
	called := false
	d.begin(h, DragSource{Ended: func(bool) { called = true }})
	got, ended, ok := d.abort()
	if !ok || got != h || ended == nil {
		t.Fatalf("abort %v %v", got, ok)
	}
	ended(false)
	if !called || d.owns(h) {
		t.Error("drag still owned after abort")
	}
	if _, ok := d.end(h); ok {
		t.Error("end after abort")
	}
}
