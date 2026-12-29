package tui

import (
	"image"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestHistoryLimit(t *testing.T) {
	ir, scr := newTestRenderer(t, 20, 40, 80, 24)
	defer scr.Fini()
	images := []image.Image{ir.img}
	for i := 0; i < historyLimit+2; i++ {
		// Alternate orientations to skip the crossfade.
		size := ir.img.Bounds().Size()
		next := image.NewNRGBA(image.Rect(0, 0, size.Y, size.X))
		images = append(images, next)
		ir.applyImage(next)
	}
	if len(ir.undoState) != historyLimit {
		t.Fatalf("kept %d undo states, want %d", len(ir.undoState), historyLimit)
	}

	press := func(key tcell.Key, want int) {
		t.Helper()
		ir.handleEvent(tcell.NewEventKey(key, 0, tcell.ModNone))
		if ir.img != images[want] {
			t.Fatalf("expected image %d after key %v", want, key)
		}
	}
	for i := len(images) - 2; i >= 2; i-- {
		press(tcell.KeyCtrlZ, i)
	}
	press(tcell.KeyCtrlZ, 2)
	for i := 3; i < len(images); i++ {
		press(tcell.KeyCtrlY, i)
	}
	press(tcell.KeyCtrlY, len(images)-1)
}

func TestEditAfterUndo(t *testing.T) {
	ir, scr := newTestRenderer(t, 20, 40, 80, 24)
	defer scr.Fini()
	original := ir.img
	undo := tcell.NewEventKey(tcell.KeyCtrlZ, 0, tcell.ModNone)
	redo := tcell.NewEventKey(tcell.KeyCtrlY, 0, tcell.ModNone)
	ir.applyImage(image.NewNRGBA(image.Rect(0, 0, 40, 20)))
	ir.handleEvent(undo)
	replacement := image.NewNRGBA(image.Rect(0, 0, 40, 20))
	ir.applyImage(replacement)
	ir.handleEvent(redo)
	if ir.img != replacement {
		t.Fatal("redo restored a discarded edit")
	}
	ir.handleEvent(undo)
	if ir.img != original {
		t.Fatal("undo did not restore the original")
	}
	ir.handleEvent(redo)
	if ir.img != replacement {
		t.Fatal("redo did not restore the new edit")
	}
}
