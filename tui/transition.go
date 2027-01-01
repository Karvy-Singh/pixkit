package tui

import (
	"image"
	"time"

	"github.com/disintegration/imaging"
)

func (ir *ImageRenderer) TransitionTo(img image.Image) error {
	// A terminal reduced to the status row has no room for transition frames.
	if ir.cellsW == 0 || ir.cellsH == 0 {
		return ir.Encoder(img)
	}
	// A quarter turn (including undo/redo) leaves the old corners visible
	// if we crossfade inside the previous rectangle.
	before, after := ir.img.Bounds().Size(), img.Bounds().Size()
	if before != after && before.X == after.Y && before.Y == after.X {
		if err := ir.Encoder(img); err != nil {
			return err
		}
		ir.clearKittyImageAt(ir.offsetYCells, ir.offsetXCells)
		return nil
	}
	wpx := ir.cellsW * cellW
	hpx := ir.cellsH * cellH
	oldScaled := imaging.Resize(ir.img, wpx, hpx, imaging.Lanczos)
	newScaled := imaging.Resize(img, wpx, hpx, imaging.Lanczos)

	const steps = 8
	for i := 1; i <= steps; i++ {
		t := float64(i) / float64(steps)
		frame := imaging.Overlay(oldScaled, newScaled, image.Pt(0, 0), t)

		err := ir.Encoder(frame)
		if err != nil {
			return err
		}

		if err := ir.drawKittyImageFit(ir.offsetYCells, ir.offsetXCells, ir.cellsW, ir.cellsH, false); err != nil {
			return err
		}
		ir.screen.Show()

		time.Sleep(3 * time.Millisecond)
	}

	err := ir.Encoder(img)
	if err != nil {
		return err
	}

	return nil
}
