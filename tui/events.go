package tui

import (
	"fmt"
	"image"

	"github.com/Karvy-Singh/pixkit/tools"
	"github.com/Karvy-Singh/pixkit/tools/crop"
	"github.com/gdamore/tcell/v2"
)

func (ir *ImageRenderer) applyImage(newpic image.Image) {
	if newpic == nil || newpic == ir.img {
		return
	}
	ir.undoState = append(ir.undoState, ir.img)
	ir.redoState = nil
	if err := ir.TransitionTo(newpic); err != nil {
		ir.undoState = ir.undoState[:len(ir.undoState)-1]
		return
	}
	ir.clearKittyImageAt(ir.offsetYCells, ir.offsetXCells)
	ir.img = newpic
	ir.totalUndoStates++
	ir.Resize()
	ir.Draw()
}

func (ir *ImageRenderer) redrawOverlay() {
	ir.screen.Clear()
	LayoutWidgets(ir.screen)
	for _, w := range tools.Widgets {
		w.Draw(ir.screen)
	}
	ir.drawSelectionOutline()
}

func (ir *ImageRenderer) eventLoop() {
	for {
		if ir.handleEvent(ir.screen.PollEvent()) {
			return
		}
	}
}

func (ir *ImageRenderer) handleEvent(event tcell.Event) bool {
	switch ev := event.(type) {
	case *tcell.EventResize:
		ir.selecting = false
		ir.clearKittyImageAt(ir.offsetYCells, ir.offsetXCells)
		ir.screen.Clear()
		ir.Resize()
		ir.Draw()
		ir.screen.Show()

	case *tcell.EventMouse:
		x, y := ev.Position()

		if ev.Buttons()&tcell.Button1 != 0 {
			if !ir.selecting {
				clickedWidget := false
				for _, w := range tools.Widgets {
					if w.Contains(x, y) {
						clickedWidget = true
						if newpic := w.OnClick(x, y, ir.img); newpic != nil {
							ir.applyImage(newpic)
						}
					}
				}
				if !clickedWidget && (crop.CropMode || ev.Modifiers()&tcell.ModCtrl != 0) {
					if ix, iy := ir.MapToImage(x, y); ix >= 0 && iy >= 0 {
						pt := image.Pt(ir.img.Bounds().Min.X+ix, ir.img.Bounds().Min.Y+iy)
						ir.selecting = true
						ir.selStartCell = image.Pt(x, y)
						ir.selEndCell = image.Pt(x, y)
						ir.selStartImg = pt
						ir.selEndImg = pt
						ir.redrawOverlay()
					}
				}
			} else {
				cx, cy := ir.clampCell(x, y)
				ir.selEndCell = image.Pt(cx, cy)
				if pt, ok := ir.selectionToImagePoint(x, y); ok {
					ir.selEndImg = pt
				}
				ir.redrawOverlay()
			}
		} else if ir.selecting {
			if pt, ok := ir.selectionToImagePoint(x, y); ok {
				ir.selEndImg = pt
			}
			ir.selecting = false
			rect := crop.NormalizeSelection(ir.selStartImg, ir.selEndImg, ir.img.Bounds())
			if !rect.Empty() {
				ir.applyImage(crop.Crop(ir.img, rect))
			} else {
				ir.redrawOverlay()
			}
		}

		ix, iy := ir.MapToImage(x, y)
		wantCrosshair := !ir.selecting && ix >= 0 && iy >= 0 && (crop.CropMode || ev.Modifiers()&tcell.ModCtrl != 0)
		if wantCrosshair != ir.showCrosshair || (wantCrosshair && ir.crosshairCell != image.Pt(x, y)) {
			ir.showCrosshair = wantCrosshair
			ir.crosshairCell = image.Pt(x, y)
			ir.redrawOverlay()
		}
		w, h := ir.termWidth, ir.termHeight-1
		style := tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack)
		for col := 0; col < w; col++ {
			ir.screen.SetContent(col, h, ' ', nil, style)
		}
		var msg string
		if ix >= 0 && iy >= 0 {
			msg = fmt.Sprintf("Pointer over image: (%d, %d)", ix, iy)
		} else {
			msg = fmt.Sprintf("Pointer outside image: (%d, %d)", x, y)
		}
		for i, r := range msg {
			if i >= w {
				break
			}
			ir.screen.SetContent(i, h, r, nil, style)
		}
		ir.screen.Show()

	case *tcell.EventKey:
		if ev.Key() == tcell.KeyEscape || ev.Key() == tcell.KeyCtrlC {
			return true
		}
		if ev.Key() == tcell.KeyCtrlS {
			if err := ir.Save(); err != nil {
				return false
			}
		}
		if ev.Key() == tcell.KeyCtrlZ {
			if len(ir.undoState) == 0 {
				return false
			}
			ir.redoState = append(ir.redoState, ir.img)
			previous := ir.undoState[len(ir.undoState)-1]
			ir.undoState = ir.undoState[:len(ir.undoState)-1]
			if err := ir.TransitionTo(previous); err != nil {
				return false
			}
			ir.clearKittyImageAt(ir.offsetYCells, ir.offsetXCells)
			ir.img = previous
			ir.totalUndoStates--
			ir.Resize()
			ir.Draw()
			ir.screen.Show()
		}
		if ev.Key() == tcell.KeyCtrlY {
			if len(ir.redoState) == 0 {
				return false
			}
			ir.undoState = append(ir.undoState, ir.img)
			next := ir.redoState[len(ir.redoState)-1]
			ir.redoState = ir.redoState[:len(ir.redoState)-1]
			if err := ir.TransitionTo(next); err != nil {
				return false
			}
			ir.clearKittyImageAt(ir.offsetYCells, ir.offsetXCells)
			ir.img = next
			ir.totalUndoStates++
			ir.Resize()
			ir.Draw()
			ir.screen.Show()
		}
	}
	return false
}
