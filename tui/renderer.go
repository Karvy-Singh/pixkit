package tui

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"log"
	"math"
	"os"

	"github.com/Karvy-Singh/pixkit/tools"
	_ "github.com/Karvy-Singh/pixkit/tools/brightness"
	_ "github.com/Karvy-Singh/pixkit/tools/contrast"
	_ "github.com/Karvy-Singh/pixkit/tools/crop"
	_ "github.com/Karvy-Singh/pixkit/tools/filters"
	_ "github.com/Karvy-Singh/pixkit/tools/grayscale"
	_ "github.com/Karvy-Singh/pixkit/tools/resizing"
	_ "github.com/Karvy-Singh/pixkit/tools/saturation"
	_ "github.com/Karvy-Singh/pixkit/tools/transform"
	"github.com/disintegration/imaging"
	"github.com/gdamore/tcell/v2"
	_ "golang.org/x/image/webp"
)

const (
	cellW = 10
	cellH = 20
)

type ImageRenderer struct {
	img                        image.Image
	format                     string
	inputPath                  string
	outputPath                 string
	saveMessage                string
	imgEncoded                 string
	undoState                  []image.Image
	redoState                  []image.Image
	totalUndoStates            int
	screen                     tcell.Screen
	termWidth, termHeight      int
	usableWidth                int
	cellsW, cellsH             int
	offsetXCells, offsetYCells int
	scaleFactor                float64
	selecting                  bool
	selStartCell, selEndCell   image.Point
	selStartImg, selEndImg     image.Point
	showCrosshair              bool
	crosshairCell              image.Point
}

func (ir *ImageRenderer) Encoder(img image.Image) error {
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, img); err != nil {
		return err
	}
	imgBytes := buf.Bytes()
	ir.imgEncoded = base64.StdEncoding.EncodeToString(imgBytes)
	return nil
}

func (ir *ImageRenderer) GetImage(path string) (image.Image, string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, "", err
	}
	defer f.Close()

	img, format, err := image.Decode(f)
	if err != nil {
		return nil, "", err
	}
	return img, format, nil
}

func (ir *ImageRenderer) NewImageRenderer(path string) error {
	img, format, err := ir.GetImage(path)
	if err != nil {
		return err
	}
	ir.img = img
	ir.format = format
	ir.inputPath = path

	if err := ir.Encoder(img); err != nil {
		return err
	}
	return nil
}

func (ir *ImageRenderer) savePath() string {
	if ir.outputPath != "" {
		return ir.outputPath
	}
	return ir.inputPath
}

func (ir *ImageRenderer) Save() error {
	return imaging.Save(ir.img, ir.savePath())
}

// drawKittyImageFit streams the image to kitty, scaling to cellsX×cellsY if scaleDown.
func (ir *ImageRenderer) drawKittyImageFit(row, col, cellsX, cellsY int, scaleDown bool) error {
	if cellsX <= 0 || cellsY <= 0 {
		return nil
	}
	// tcell coordinates start at zero, ANSI cursor positions start at one.
	fmt.Fprintf(os.Stdout, "\x1b[%d;%dH", row+1, col+1)

	data := ir.imgEncoded
	const chunkSize = 4096
	for off := 0; off < len(data); off += chunkSize {
		end := off + chunkSize
		if end > len(data) {
			end = len(data)
		}
		more := 1
		if end == len(data) {
			more = 0
		}
		if off == 0 {
			// Keep Kitty from moving the cursor and scrolling tcell's UI.
			if scaleDown {
				fmt.Fprintf(os.Stdout, "\x1b_Ga=T,f=100,C=1,c=%d,r=%d,z=-1,m=%d;%s\x1b\\", cellsX, cellsY, more, data[off:end])
			} else {
				fmt.Fprintf(os.Stdout, "\x1b_Ga=T,f=100,C=1,z=-1,m=%d;%s\x1b\\", more, data[off:end])
			}
		} else {
			fmt.Fprintf(os.Stdout, "\x1b_Gm=%d;%s\x1b\\", more, data[off:end])
		}
	}
	return nil
}

func (ir *ImageRenderer) clearKittyImageAt(row, col int) {
	fmt.Fprintf(os.Stdout, "\x1b[%d;%dH", row+1, col+1)
	fmt.Fprintf(os.Stdout, "\x1b_Ga=d,d=c\x1b\\")
}

func (ir *ImageRenderer) Resize() {
	ir.termWidth, ir.termHeight = ir.screen.Size()
	ir.usableWidth = ir.termWidth - 13
	usableHeight := ir.termHeight - 1 // reserve the bottom row for the status
	if ir.usableWidth < 1 || usableHeight < 1 {
		ir.cellsW, ir.cellsH = 0, 0
		return
	}

	iw := ir.img.Bounds().Dx()
	ih := ir.img.Bounds().Dy()

	nativeCellsW := iw / cellW
	nativeCellsH := ih / cellH

	if iw > ir.usableWidth*cellW || ih > usableHeight*cellH {
		wRatio := float64(ir.usableWidth*cellW) / float64(iw)
		hRatio := float64(usableHeight*cellH) / float64(ih)
		scale := math.Min(wRatio, hRatio)
		if scale <= 0 {
			scale = 1
		}
		ir.scaleFactor = scale
		ir.cellsW = int(float64(iw)*scale) / cellW
		ir.cellsH = int(float64(ih)*scale) / cellH
	} else {
		ir.scaleFactor = 1.0
		ir.cellsW = nativeCellsW
		ir.cellsH = nativeCellsH
	}
	if ir.cellsW < 1 {
		ir.cellsW = 1
	}
	if ir.cellsH < 1 {
		ir.cellsH = 1
	}

	ir.offsetXCells = 13 + (ir.usableWidth-ir.cellsW)/2
	ir.offsetYCells = (usableHeight - ir.cellsH) / 2
}

func (ir *ImageRenderer) MapToImage(xCell, yCell int) (int, int) {
	if yCell < ir.offsetYCells || yCell >= ir.offsetYCells+ir.cellsH ||
		xCell < ir.offsetXCells || xCell >= ir.offsetXCells+ir.cellsW {
		return -1, -1
	}
	relX := xCell - ir.offsetXCells
	relY := yCell - ir.offsetYCells
	ix := int(float64(relX*cellW) / ir.scaleFactor)
	iy := int(float64(relY*cellH) / ir.scaleFactor)
	if ix >= ir.img.Bounds().Dx() || iy >= ir.img.Bounds().Dy() {
		return -1, -1
	}
	return ix, iy
}

func (ir *ImageRenderer) clampCell(xCell, yCell int) (int, int) {
	if ir.cellsW > 0 {
		if xCell < ir.offsetXCells {
			xCell = ir.offsetXCells
		} else if maxX := ir.offsetXCells + ir.cellsW - 1; xCell > maxX {
			xCell = maxX
		}
	}
	if ir.cellsH > 0 {
		if yCell < ir.offsetYCells {
			yCell = ir.offsetYCells
		} else if maxY := ir.offsetYCells + ir.cellsH - 1; yCell > maxY {
			yCell = maxY
		}
	}
	return xCell, yCell
}

func (ir *ImageRenderer) selectionToImagePoint(xCell, yCell int) (image.Point, bool) {
	if ir.img == nil || ir.cellsW <= 0 || ir.cellsH <= 0 {
		return image.Point{}, false
	}
	bounds := ir.img.Bounds()
	ix, iy := ir.MapToImage(xCell, yCell)
	if ix < 0 || iy < 0 {
		cx, cy := ir.clampCell(xCell, yCell)
		ix, iy = ir.MapToImage(cx, cy)
		if ix < 0 {
			if cx <= ir.offsetXCells {
				ix = 0
			} else {
				ix = bounds.Dx() - 1
			}
		}
		if iy < 0 {
			if cy <= ir.offsetYCells {
				iy = 0
			} else {
				iy = bounds.Dy() - 1
			}
		}
	}
	return image.Pt(bounds.Min.X+ix, bounds.Min.Y+iy), true
}

func (ir *ImageRenderer) drawSelectionOutline() {
	if ir.screen == nil {
		return
	}
	style := tcell.StyleDefault.Foreground(tcell.ColorYellow)
	if !ir.selecting {
		if ir.showCrosshair {
			ir.screen.SetContent(ir.crosshairCell.X, ir.crosshairCell.Y, '+', nil, style)
		}
		return
	}
	minX := min(ir.selStartCell.X, ir.selEndCell.X)
	maxX := max(ir.selStartCell.X, ir.selEndCell.X)
	minY := min(ir.selStartCell.Y, ir.selEndCell.Y)
	maxY := max(ir.selStartCell.Y, ir.selEndCell.Y)
	if minX == maxX && minY == maxY {
		ir.screen.SetContent(minX, minY, '+', nil, style)
		return
	}
	for x := minX; x <= maxX; x++ {
		ir.screen.SetContent(x, minY, '─', nil, style)
		ir.screen.SetContent(x, maxY, '─', nil, style)
	}
	for y := minY; y <= maxY; y++ {
		ir.screen.SetContent(minX, y, '│', nil, style)
		ir.screen.SetContent(maxX, y, '│', nil, style)
	}
	if minX < maxX && minY < maxY {
		ir.screen.SetContent(minX, minY, '┌', nil, style)
		ir.screen.SetContent(maxX, minY, '┐', nil, style)
		ir.screen.SetContent(minX, maxY, '└', nil, style)
		ir.screen.SetContent(maxX, maxY, '┘', nil, style)
	}
}

func (ir *ImageRenderer) Draw() {
	ir.clearKittyImageAt(ir.offsetYCells, ir.offsetXCells)
	ir.screen.Clear()
	LayoutWidgets(ir.screen)
	for _, w := range tools.Widgets {
		w.Draw(ir.screen)
	}

	scaleDown := ir.scaleFactor < 1.0
	if err := ir.drawKittyImageFit(ir.offsetYCells, ir.offsetXCells, ir.cellsW, ir.cellsH, scaleDown); err != nil {
		log.Printf("kitty draw error: %v", err)
	}
	ir.drawSelectionOutline()
	ir.drawStatus("")
}
