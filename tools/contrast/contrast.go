package contrast

import (
	"image"

	"github.com/Karvy-Singh/pixkit/tools"
	"github.com/disintegration/imaging"
)

func init() {
	const step = 20
	tools.RegisterTool(&tools.Tool{
		Runes: []rune(" + | C | - "),
		OnClickFuncs: []func(image.Image) image.Image{
			1: func(img image.Image) image.Image { return Apply(img, step) },
			9: func(img image.Image) image.Image { return Apply(img, -step) },
		},
	})
}

// Apply adjusts contrast by a percentage from -100 to 100.
func Apply(img image.Image, amount float64) image.Image {
	return imaging.AdjustContrast(img, amount)
}
