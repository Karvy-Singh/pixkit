package tui

import (
	"image"
	"image/color"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func newTestRenderer(t *testing.T, imgW, imgH, termW, termH int) (*ImageRenderer, tcell.SimulationScreen) {
	t.Helper()
	scr := tcell.NewSimulationScreen("UTF-8")
	if err := scr.Init(); err != nil {
		t.Fatalf("init simulation screen: %v", err)
	}
	scr.SetSize(termW, termH)

	img := image.NewNRGBA(image.Rect(0, 0, imgW, imgH))
	for y := 0; y < imgH; y++ {
		for x := 0; x < imgW; x++ {
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8(x % 256),
				G: uint8(y % 256),
				B: 180,
				A: 255,
			})
		}
	}

	ir := &ImageRenderer{
		img:    img,
		screen: scr,
	}
	if err := ir.Encoder(img); err != nil {
		t.Fatalf("encode initial image: %v", err)
	}
	ir.Resize()
	return ir, scr
}

func dragMouse(ir *ImageRenderer, start, end image.Point) {
	ir.handleEvent(tcell.NewEventMouse(start.X, start.Y, tcell.Button1, tcell.ModCtrl))
	ir.handleEvent(tcell.NewEventMouse(end.X, end.Y, tcell.Button1, tcell.ModCtrl))
	ir.handleEvent(tcell.NewEventMouse(end.X, end.Y, tcell.ButtonNone, tcell.ModNone))
}

func TestCropSelectionDirectionsAndUndoRedo(t *testing.T) {
	directions := []struct {
		name     string
		dx1, dy1 int
		dx2, dy2 int
	}{
		{"top-left to bottom-right", 2, 1, 7, 5},
		{"bottom-right to top-left", 7, 5, 2, 1},
		{"top-right to bottom-left", 7, 1, 2, 5},
		{"bottom-left to top-right", 2, 5, 7, 1},
	}

	var expectedBounds image.Rectangle
	for i, dir := range directions {
		t.Run(dir.name, func(t *testing.T) {
			ir, scr := newTestRenderer(t, 200, 200, 80, 40)
			defer scr.Fini()

			origImg := ir.img
			p1 := image.Pt(ir.offsetXCells+dir.dx1, ir.offsetYCells+dir.dy1)
			p2 := image.Pt(ir.offsetXCells+dir.dx2, ir.offsetYCells+dir.dy2)

			ir.handleEvent(tcell.NewEventMouse(p1.X, p1.Y, tcell.Button1, tcell.ModCtrl))
			ir.handleEvent(tcell.NewEventMouse(p2.X, p2.Y, tcell.Button1, tcell.ModCtrl))
			if !ir.selecting {
				t.Fatalf("expected selecting=true during drag")
			}

			minX, maxX := min(p1.X, p2.X), max(p1.X, p2.X)
			minY, maxY := min(p1.Y, p2.Y), max(p1.Y, p2.Y)
			if r, _, _, _ := scr.GetContent(minX, minY); r != '┌' {
				t.Fatalf("expected top-left selection corner '┌', got %q", r)
			}
			if r, _, _, _ := scr.GetContent(maxX, maxY); r != '┘' {
				t.Fatalf("expected bottom-right selection corner '┘', got %q", r)
			}

			ir.handleEvent(tcell.NewEventMouse(p2.X, p2.Y, tcell.ButtonNone, tcell.ModNone))
			if ir.selecting {
				t.Fatalf("expected selecting=false after release")
			}
			if i == 0 {
				expectedBounds = ir.img.Bounds()
			} else if ir.img.Bounds() != expectedBounds {
				t.Fatalf("bounds mismatch across directions: got %v, want %v", ir.img.Bounds(), expectedBounds)
			}
			if expectedBounds.Dx() != 5*cellW || expectedBounds.Dy() != 4*cellH {
				t.Fatalf("unexpected cropped bounds: %v", expectedBounds)
			}
			if len(ir.undoState) != 1 || ir.totalUndoStates != 1 {
				t.Fatalf("expected 1 undo state, got len=%d total=%d", len(ir.undoState), ir.totalUndoStates)
			}

			// Undo restores original image
			ir.handleEvent(tcell.NewEventKey(tcell.KeyCtrlZ, 0, tcell.ModNone))
			if ir.img != origImg {
				t.Fatalf("Ctrl+Z did not restore original image")
			}
			if len(ir.redoState) != 1 {
				t.Fatalf("expected 1 redo state after undo, got %d", len(ir.redoState))
			}

			// Redo re-applies crop
			ir.handleEvent(tcell.NewEventKey(tcell.KeyCtrlY, 0, tcell.ModNone))
			if ir.img.Bounds() != expectedBounds {
				t.Fatalf("Ctrl+Y did not restore cropped image: got %v, want %v", ir.img.Bounds(), expectedBounds)
			}
		})
	}
}

func TestCropClickWithoutValidRectLeavesImageUnchanged(t *testing.T) {
	ir, scr := newTestRenderer(t, 200, 200, 80, 40)
	defer scr.Fini()

	origImg := ir.img
	pt := image.Pt(ir.offsetXCells+3, ir.offsetYCells+3)
	dragMouse(ir, pt, pt)

	if ir.img != origImg {
		t.Fatalf("single click should leave image unchanged")
	}
	if len(ir.undoState) != 0 {
		t.Fatalf("single click should not push undo state")
	}

	// Zero-height horizontal drag should also leave image unchanged
	dragMouse(ir, pt, image.Pt(pt.X+4, pt.Y))
	if ir.img != origImg || len(ir.undoState) != 0 {
		t.Fatalf("zero-height drag should leave image unchanged")
	}
}

func TestCropClampsToImageBoundsWhenDraggedOutside(t *testing.T) {
	ir, scr := newTestRenderer(t, 200, 200, 80, 40)
	defer scr.Fini()

	start := image.Pt(ir.offsetXCells+2, ir.offsetYCells+2)
	outside := image.Pt(ir.offsetXCells+ir.cellsW+10, ir.offsetYCells+ir.cellsH+10)
	dragMouse(ir, start, outside)

	if ir.img.Bounds().Empty() {
		t.Fatalf("expected non-empty clamped crop")
	}
	if ir.img.Bounds().Max.X > 200 || ir.img.Bounds().Max.Y > 200 {
		t.Fatalf("crop exceeded original image bounds: %v", ir.img.Bounds())
	}
}

func TestCropWorksAfterScalingAndTerminalResize(t *testing.T) {
	// Large image forces scaleFactor < 1.0 in 80x30 terminal
	ir, scr := newTestRenderer(t, 1200, 1200, 80, 30)
	defer scr.Fini()

	if ir.scaleFactor >= 1.0 {
		t.Fatalf("expected scaled-down image (scaleFactor < 1.0), got %v", ir.scaleFactor)
	}

	// Resize terminal and verify cropping works using updated offsets/scale
	scr.SetSize(100, 45)
	ir.handleEvent(tcell.NewEventResize(100, 45))

	start := image.Pt(ir.offsetXCells+1, ir.offsetYCells+1)
	end := image.Pt(ir.offsetXCells+5, ir.offsetYCells+4)
	dragMouse(ir, start, end)

	if ir.img.Bounds().Dx() <= 0 || ir.img.Bounds().Dy() <= 0 {
		t.Fatalf("expected valid crop after scaling and resize, got %v", ir.img.Bounds())
	}
	if ir.img.Bounds().Dx() >= 1200 || ir.img.Bounds().Dy() >= 1200 {
		t.Fatalf("expected image to be smaller than original after crop, got %v", ir.img.Bounds())
	}
}
