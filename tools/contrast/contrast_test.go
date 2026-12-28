package contrast

import (
	"image"
	"image/color"
	"testing"
)

func TestApply(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	pixel := color.NRGBA{64, 128, 192, 150}
	src.SetNRGBA(1, 0, pixel)

	for _, tc := range []struct {
		amount float64
		want   color.NRGBA
	}{
		{20, color.NRGBA{48, 128, 208, 150}},
		{-20, color.NRGBA{77, 128, 179, 150}},
		{0, pixel},
	} {
		got := Apply(src, tc.amount)
		if got.Bounds() != src.Bounds() {
			t.Fatalf("amount %g: bounds %v, want %v", tc.amount, got.Bounds(), src.Bounds())
		}
		if p := got.At(1, 0); p != tc.want {
			t.Errorf("amount %g: pixel %v, want %v", tc.amount, p, tc.want)
		}
		if src.NRGBAAt(1, 0) != pixel {
			t.Fatal("source image changed")
		}
	}
}
