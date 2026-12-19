package resizing

import (
	"image"

	"github.com/Karvy-Singh/pixkit/tools"
	"github.com/disintegration/imaging"
)

func init() {
	runes := []rune{' ', '', ' ', '|', ' ', '⛶', ' ', '|', ' ', '', ' '}
	noOp := func(image.Image) image.Image { return nil }

	const sizingStep = 20

	var buffer image.Image
	var originalW, originalH float64
	apply := func(amount float64) func(image.Image) image.Image {
		return func(img image.Image) image.Image {
			if buffer == nil {
				buffer = img
				originalW = float64(img.Bounds().Dx())
				originalH = float64(img.Bounds().Dy())
			}

			iW := float64(img.Bounds().Dx())
			iH := float64(img.Bounds().Dy())

			if iW < originalW*2.5 || iW > originalW*0.25 {
				iW += amount
				iH = originalH * (iW / originalW)
			}

			return Apply(buffer, int(iW), int(iH))
		}
	}
	handlers := map[rune]func(image.Image) image.Image{
		'': apply(sizingStep),
		'': apply(-sizingStep),
	}

	funcs := make([]func(image.Image) image.Image, len(runes))
	for i, r := range runes {
		if handler, found := handlers[r]; found {
			funcs[i] = handler
		} else {
			funcs[i] = noOp
		}
	}

	tools.RegisterTool(&tools.Tool{
		Runes:        runes,
		OnClickFuncs: funcs,
	})
}

func Apply(img image.Image, width, height int) image.Image {
	return imaging.Resize(img, width, height, imaging.CatmullRom)
}
