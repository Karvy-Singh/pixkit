package tui

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestContrastToolbarUndo(t *testing.T) {
	ir, scr := newTestRenderer(t, 40, 40, 80, 24)
	defer scr.Fini()
	ir.redrawOverlay()

	// Locate the contrast row independently of tool registration order.
	y := 0
	for ; y < ir.termHeight; y++ {
		if r, _, _, _ := scr.GetContent(5, y); r == 'C' {
			break
		}
	}
	if y == ir.termHeight {
		t.Fatal("contrast tool missing from toolbar")
	}

	original := ir.img
	// The test image has blue above mid-gray, so increasing contrast raises it.
	_, _, before, _ := original.At(0, 0).RGBA()
	for _, x := range []int{1, 9} {
		ir.handleEvent(tcell.NewEventMouse(x, y, tcell.Button1, tcell.ModNone))
		_, _, after, _ := ir.img.At(0, 0).RGBA()
		if (x == 1 && after <= before) || (x == 9 && after >= before) {
			t.Fatalf("click at column %d: blue changed from %d to %d in the wrong direction", x, before, after)
		}
		ir.handleEvent(tcell.NewEventKey(tcell.KeyCtrlZ, 0, tcell.ModNone))
		if ir.img != original {
			t.Fatalf("Ctrl+Z did not undo contrast at column %d", x)
		}
	}
}
