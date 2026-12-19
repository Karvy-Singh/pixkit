package tui

import (
	"github.com/gdamore/tcell/v2"
)

func Run(args []string) error {
	screen, err := tcell.NewScreen()
	if err != nil {
		return err
	}
	if err := screen.Init(); err != nil {
		return err
	}
	defer screen.Fini()
	screen.EnableMouse()
	ir := &ImageRenderer{screen: screen}
	if err := ir.NewImageRenderer(args[1]); err != nil {
		return err
	}
	if len(args) > 2 {
		ir.outputPath = args[2]
	}

	// Clear any stale Kitty graphics from previous runs.
	ir.clearKittyImageAt(1, 1)

	// initial layout & draw
	ir.Resize()
	ir.Draw()
	screen.Show()
	ir.totalUndoStates = 0

	ir.eventLoop()

	// Remove Kitty graphics on exit to avoid stale artifacts.
	ir.clearKittyImageAt(ir.offsetYCells, ir.offsetXCells)

	return nil
}

// package tui
//
// import (
// 	"bytes"
// 	"encoding/base64"
// 	"fmt"
// 	"image"
// 	"time"
// 	"image/png"
// 	_ "image/jpeg"
// 	_ "image/png"
// 	"log"
// 	"math"
// 	"os"
//
// 	"github.com/gdamore/tcell/v2"
// 	"github.com/disintegration/imaging"
// 	"github.com/Karvy-Singh/pixkit/tools"
// 	_ "github.com/Karvy-Singh/pixkit/tools/brightness"
// )
//
// const (
// 	cellW = 10
// 	cellH = 20 )
//
// type ImageRenderer struct {
// 	img                        image.Image
// 	imgEncoded                 string
// 	undoState									 []image.Image
// 	totalUndoStates						 int
// 	screen                     tcell.Screen
// 	termWidth, termHeight      int // in cells terminal dimension
// 	usableWidth                int
// 	cellsW, cellsH             int // image footprint in cells
// 	offsetXCells, offsetYCells int // top-left corner of the image
// 	scaleFactor                float64
// }
//
// func (ir *ImageRenderer) Encoder(img image.Image)(error){
//
// 	var buf bytes.Buffer
// 	enc := png.Encoder{CompressionLevel: png.BestSpeed}
// 	if err := enc.Encode(&buf, img); err != nil {
// 			return err
// 	}
// 	imgBytes := buf.Bytes()
// 	ir.imgEncoded=base64.StdEncoding.EncodeToString(imgBytes)
// 	return nil
// }
//
// func (ir *ImageRenderer) GetImage(path string) image.Image {
//     f, err := os.Open(path)
//     if err != nil {
//         return nil
//     }
//     defer f.Close()
//     img, _, err := image.Decode(f)
//     if err != nil {
//         return nil
//     }
// 		return img
// }
//
// func(ir *ImageRenderer) NewImageRenderer(path string) (error) {
//
// 	img := ir.GetImage(path)
//
// 	err := ir.Encoder(img)
// 	if err!=nil{
// 		return err
// 	}
//
// 	ir.img=img;
// 	return nil
// }
//
// // drawKittyImageFit streams the image to kitty, scaling to cellsX×cellsY if scaleDown.
// func (ir *ImageRenderer) drawKittyImageFit(row, col, cellsX, cellsY int, scaleDown bool) error {
//
// 	fmt.Fprintf(os.Stdout,"\x1b[%d;%dH", row, col)
//
// 	data:= ir.imgEncoded
// 	const chunkSize = 4096
// 	for off := 0; off < len(data); off += chunkSize {
// 	end := off + chunkSize
// 	if end > len(data) {
// 		end = len(data)
// 	}
// 	more := 1
// 	if end == len(data) {
// 		more = 0
// 	}
// 	if off == 0 {
// 			if scaleDown {
// 				fmt.Fprintf(os.Stdout,"\x1b_Ga=T,f=100,c=%d,r=%d,m=%d;%s\x1b\\", cellsX, cellsY, more, data[off:end])
// 			} else {
// 				fmt.Fprintf(os.Stdout,"\x1b_Ga=T,f=100,m=%d;%s\x1b\\", more, data[off:end])
// 			}
// 		} else {
// 			fmt.Fprintf(os.Stdout,"\x1b_Gm=%d;%s\x1b\\", more, data[off:end])
// 		}
// 	}
// 	return nil
// }
//
// func (ir *ImageRenderer) TransitionTo(img image.Image) error {
//
// 		ir.undoState= append(ir.undoState, ir.img)
//
//     wpx := ir.cellsW * cellW
//     hpx := ir.cellsH * cellH
//     oldScaled := imaging.Resize(ir.img, wpx, hpx, imaging.Lanczos)
//     newScaled := imaging.Resize(img, wpx, hpx, imaging.Lanczos)
//
//     const steps = 8
//     for i := 1; i <= steps; i++ {
//         t := float64(i) / float64(steps)
//         frame := imaging.Overlay(oldScaled, newScaled,image.Pt(0, 0), t)
//
// 				err := ir.Encoder(frame)
// 				if err!=nil{
// 					return err
// 				}
//
//         if err := ir.drawKittyImageFit(ir.offsetYCells, ir.offsetXCells, ir.cellsW, ir.cellsH, false); err != nil {
//             return err
//         }
// 				ir.screen.Show()
//
//         time.Sleep(3 * time.Millisecond)
//     }
//     ir.img = img
//
// 		err := ir.Encoder(newScaled)
// 		if err!=nil{
// 			return err
// 		}
//
//     return nil
// }
//
// func (ir *ImageRenderer) clearKittyImageAt(row, col int) {
// 	fmt.Fprintf(os.Stdout,"\x1b[%d;%dH", row, col)
// 	fmt.Fprintf(os.Stdout,"\x1b_Ga=d,d=a\x1b\\")
// }
//
// func (ir *ImageRenderer) Resize() {
// 	ir.termWidth, ir.termHeight = ir.screen.Size()
// 	ir.usableWidth = ir.termWidth - 13
//
// 	iw := ir.img.Bounds().Dx()
// 	ih := ir.img.Bounds().Dy()
//
// 	nativeCellsW := iw / cellW
// 	nativeCellsH := ih / cellH
//
// 	if nativeCellsW > ir.usableWidth || nativeCellsH > ir.termHeight {
// 		wRatio := float64(ir.termHeight*cellW) / float64(iw)
// 		hRatio := float64(ir.usableWidth*cellH) / float64(ih)
// 		scale := math.Min(wRatio, hRatio)
// 		ir.scaleFactor = scale
// 		ir.cellsW = int(float64(iw)*scale) / cellW
// 		ir.cellsH = int(float64(ih)*scale) / cellH
// 	} else {
// 		ir.scaleFactor = 1.0
// 		ir.cellsW = nativeCellsW
// 		ir.cellsH = nativeCellsH
// 	}
//
// 	ir.offsetXCells = (ir.usableWidth - ir.cellsW)/2
// 	ir.offsetYCells = 1 + (ir.termHeight-ir.cellsH)/2
// }
//
// func layoutWidgets(scr tcell.Screen) {
// 	_, h := scr.Size()
// 	iconW, iconH := 11, 1
// 	totalH := len(tools.Widgets) * iconH
// 	startY := (h - totalH) / 2
// 	startX := 0
//
// 	for idx, w := range tools.Widgets {
// 		if ic, ok := w.(*tools.Tool); ok {
// 			ic.X = startX
// 			ic.Y = startY + idx*iconH
// 			ic.Width = iconW
// 			ic.Height = iconH
// 		}
// 	}
// }
//
// func (ir *ImageRenderer) Draw() {
// 	ir.screen.Clear()
// 	layoutWidgets(ir.screen)
// 	for _, w := range tools.Widgets {
// 		w.Draw(ir.screen)
// 	}
//
// 	scaleDown := ir.scaleFactor < 1.0
// 	if err := ir.drawKittyImageFit(ir.offsetYCells, ir.offsetXCells, ir.cellsW, ir.cellsH, scaleDown); err != nil {
// 		log.Printf("kitty draw error: %v", err)
// 	}
// }
//
// func (ir *ImageRenderer) MapToImage(xCell, yCell int) (int, int) {
// 	if yCell < ir.offsetYCells || yCell >= ir.offsetYCells+ir.cellsH ||
// 		xCell < ir.offsetXCells || xCell >= ir.offsetXCells+ir.cellsW {
// 		return -1, -1
// 	}
// 	relX := xCell - ir.offsetXCells
// 	relY := yCell - ir.offsetYCells
// 	ix := int(float64(relX) / ir.scaleFactor)
// 	iy := int(float64(relY) / ir.scaleFactor)
// 	if ix >= ir.img.Bounds().Dx() || iy >= ir.img.Bounds().Dy() {
// 		return -1, -1
// 	}
// 	return ix, iy
// }
//
// func Render(args []string) {
//
// 	var ir ImageRenderer
//
// 	tools.Tool_.Path=args[1]
//
// 	screen, err := tcell.NewScreen()
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	if err := screen.Init(); err != nil {
// 		log.Fatal(err)
// 	}
// 	screen.EnableMouse()
//
// 	ir.screen=screen
//
// 	err = ir.NewImageRenderer(args[1])
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	defer screen.Fini()
//
//
// 	// initial layout & draw
// 	ir.Resize()
// 	ir.Draw()
// 	ir.screen.Show()
// 	ir.totalUndoStates=0
//
// 	for {
// 		switch ev := ir.screen.PollEvent().(type) {
// 		case *tcell.EventResize:
// 			ir.clearKittyImageAt(ir.offsetXCells, ir.offsetYCells)
// 			ir.screen.Clear()
// 			ir.Resize()
// 			ir.Draw()
// 			ir.screen.Show()
//
// 		case *tcell.EventMouse:
// 			x, y := ev.Position()
//
// 			if ev.Buttons() == tcell.Button1 {
// 				for _, w := range tools.Widgets {
// 					if w.Contains(x, y) {
//  						newpic:=w.OnClick(x,y)
// 						img:=ir.GetImage(newpic)
// 						ir.TransitionTo(img)
// 						ir.totalUndoStates++
// 					}
// 				}
// 			}
//
// 			ix, iy := ir.MapToImage(x, y)
// 			w, h := ir.termWidth, ir.termHeight-1
// 			style := tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack)
// 			for col := 0; col < w; col++ {
// 				ir.screen.SetContent(col, h, ' ', nil, style)
// 			}
// 			var msg string
// 			if ix >= 0 && iy >= 0 {
// 				msg = fmt.Sprintf("Pointer over image: (%d, %d)", ix, iy)
// 			} else {
// 				msg = fmt.Sprintf("Pointer outside image: (%d, %d)", x, y)
// 			}
// 			for i, r := range msg {
// 				if i >= w {
// 					break
// 				}
// 				ir.screen.SetContent(i, h, r, nil, style)
// 			}
// 			ir.screen.Show()
//
// 		case *tcell.EventKey:
// 			if ev.Key() == tcell.KeyEscape || ev.Key() == tcell.KeyCtrlC {
// 				return
// 			}
// 			if ev.Key()==tcell.KeyCtrlZ {
// 				ir.TransitionTo(ir.undoState[ir.totalUndoStates-1])
// 				ir.totalUndoStates--
// 			}
// 		}
// 	}
// }
//
