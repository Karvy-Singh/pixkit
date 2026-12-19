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

	var buffer, lastImage image.Image
	var originalW, originalH int
	apply := func(amount int) func(image.Image) image.Image {
		return func(img image.Image) image.Image {
			if img == nil {
				return nil
			}
			if buffer == nil || lastImage != img {
				buffer = img
				originalW = img.Bounds().Dx()
				originalH = img.Bounds().Dy()
			}
			if originalW <= 0 || originalH <= 0 {
				return nil
			}

			iW := img.Bounds().Dx()
			nextW := iW + amount
			minW := originalW / 4
			maxW := (originalW * 5) / 2
			if nextW < minW {
				nextW = minW
			}
			if nextW > maxW {
				nextW = maxW
			}
			if nextW == iW {
				return nil
			}

			nextH := originalH * nextW / originalW

			lastImage = Apply(buffer, nextW, nextH)
			return lastImage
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
