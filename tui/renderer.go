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

func (ir *ImageRenderer) Save() error {
	path := ir.outputPath
	if path == "" {
		path = ir.inputPath
	}
	return imaging.Save(ir.img, path)
}

// drawKittyImageFit streams the image to kitty, scaling to cellsX×cellsY if scaleDown.
func (ir *ImageRenderer) drawKittyImageFit(row, col, cellsX, cellsY int, scaleDown bool) error {
	fmt.Fprintf(os.Stdout, "\x1b[%d;%dH", row, col)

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
				fmt.Fprintf(os.Stdout, "\x1b_Ga=T,f=100,C=1,c=%d,r=%d,m=%d;%s\x1b\\", cellsX, cellsY, more, data[off:end])
			} else {
				fmt.Fprintf(os.Stdout, "\x1b_Ga=T,f=100,C=1,m=%d;%s\x1b\\", more, data[off:end])
			}
		} else {
			fmt.Fprintf(os.Stdout, "\x1b_Gm=%d;%s\x1b\\", more, data[off:end])
		}
	}
	return nil
}

func (ir *ImageRenderer) clearKittyImageAt(row, col int) {
	fmt.Fprintf(os.Stdout, "\x1b[%d;%dH", row, col)
	fmt.Fprintf(os.Stdout, "\x1b_Ga=d,d=c\x1b\\")
}

func (ir *ImageRenderer) Resize() {
	ir.termWidth, ir.termHeight = ir.screen.Size()
	ir.usableWidth = ir.termWidth - 13
	if ir.usableWidth < 1 {
		ir.usableWidth = 1
	}

	iw := ir.img.Bounds().Dx()
	ih := ir.img.Bounds().Dy()

	nativeCellsW := iw / cellW
	nativeCellsH := ih / cellH

	if nativeCellsW > ir.usableWidth || nativeCellsH > ir.termHeight {
		wRatio := float64(ir.termHeight*cellW) / float64(iw)
		hRatio := float64(ir.usableWidth*cellH) / float64(ih)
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
	ir.offsetYCells = 1 + (ir.termHeight-ir.cellsH)/2
}

func (ir *ImageRenderer) MapToImage(xCell, yCell int) (int, int) {
	if yCell < ir.offsetYCells || yCell >= ir.offsetYCells+ir.cellsH ||
		xCell < ir.offsetXCells || xCell >= ir.offsetXCells+ir.cellsW {
		return -1, -1
	}
	relX := xCell - ir.offsetXCells
	relY := yCell - ir.offsetYCells
	ix := int(float64(relX) / ir.scaleFactor)
	iy := int(float64(relY) / ir.scaleFactor)
	if ix >= ir.img.Bounds().Dx() || iy >= ir.img.Bounds().Dy() {
		return -1, -1
	}
	return ix, iy
}

func (ir *ImageRenderer) Draw() {
	ir.screen.Clear()
	LayoutWidgets(ir.screen)
	for _, w := range tools.Widgets {
		w.Draw(ir.screen)
	}

	scaleDown := ir.scaleFactor < 1.0
	if err := ir.drawKittyImageFit(ir.offsetYCells, ir.offsetXCells, ir.cellsW, ir.cellsH, scaleDown); err != nil {
		log.Printf("kitty draw error: %v", err)
	}
}
