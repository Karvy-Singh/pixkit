package tui

import (
	"image"
	"slices"
)

const historyLimit = 10

func (ir *ImageRenderer) applyImage(next image.Image) {
	if next == nil || next == ir.img || ir.TransitionTo(next) != nil {
		return
	}
	if len(ir.undoState) == historyLimit {
		ir.undoState = slices.Delete(ir.undoState, 0, 1)
	}
	ir.undoState = append(ir.undoState, ir.img)
	ir.redoState = nil
	ir.displayImage(next)
}

// Undo and redo move an image between stacks, so only a new edit can grow history.
func (ir *ImageRenderer) moveHistory(from, to *[]image.Image) {
	if len(*from) == 0 {
		return
	}
	last := len(*from) - 1
	next := (*from)[last]
	if ir.TransitionTo(next) != nil {
		return
	}
	*from = slices.Delete(*from, last, last+1)
	*to = append(*to, ir.img)
	ir.displayImage(next)
	ir.screen.Show()
}

func (ir *ImageRenderer) displayImage(img image.Image) {
	ir.clearKittyImageAt(ir.offsetYCells, ir.offsetXCells)
	ir.img = img
	ir.Resize()
	ir.Draw()
}
