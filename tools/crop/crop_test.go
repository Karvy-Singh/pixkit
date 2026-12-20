package crop

import (
	"image"
	"image/color"
	"testing"
)

func makePatternImage(w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8(x * 10),
				G: uint8(y * 10),
				B: 100,
				A: 255,
			})
		}
	}
	return img
}

func TestNormalizeSelectionAllDirectionsAndClamp(t *testing.T) {
	bounds := image.Rect(0, 0, 20, 15)
	want := image.Rect(4, 3, 12, 10)

	cases := []struct {
		name   string
		p1, p2 image.Point
	}{
		{"top-left to bottom-right", image.Pt(4, 3), image.Pt(12, 10)},
		{"bottom-right to top-left", image.Pt(12, 10), image.Pt(4, 3)},
		{"top-right to bottom-left", image.Pt(12, 3), image.Pt(4, 10)},
		{"bottom-left to top-right", image.Pt(4, 10), image.Pt(12, 3)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := NormalizeSelection(tc.p1, tc.p2, bounds)
			if got != want {
				t.Fatalf("got %v, want %v", got, want)
			}
		})
	}

	clamped := NormalizeSelection(image.Pt(-5, -2), image.Pt(30, 25), bounds)
	if clamped != bounds {
		t.Fatalf("clamped = %v, want %v", clamped, bounds)
	}
}

func TestCropStatelessAndClamped(t *testing.T) {
	src := makePatternImage(10, 8)
	origPixel := src.NRGBAAt(5, 4)

	// Reversed coordinates should still crop [2, 1, 7, 6)
	cropped := Crop(src, image.Rect(7, 6, 2, 1))
	if cropped.Bounds().Dx() != 5 || cropped.Bounds().Dy() != 5 {
		t.Fatalf("unexpected cropped dimensions: %v", cropped.Bounds())
	}

	// Source image remains unchanged (stateless)
	if src.Bounds().Dx() != 10 || src.Bounds().Dy() != 8 {
		t.Fatalf("source bounds mutated: %v", src.Bounds())
	}
	if src.NRGBAAt(5, 4) != origPixel {
		t.Fatalf("source pixel mutated")
	}

	// Pixel (0, 0) of cropped corresponds to (2, 1) of source
	r1, g1, b1, a1 := cropped.At(0, 0).RGBA()
	r2, g2, b2, a2 := src.At(2, 1).RGBA()
	if r1 != r2 || g1 != g2 || b1 != b2 || a1 != a2 {
		t.Fatalf("cropped pixel mismatch: got (%d,%d,%d,%d), want (%d,%d,%d,%d)",
			r1, g1, b1, a1, r2, g2, b2, a2)
	}
}

func TestCropEmptyOrInvalidLeavesUnchanged(t *testing.T) {
	src := makePatternImage(10, 8)

	for _, rect := range []image.Rectangle{
		image.Rect(3, 3, 3, 3),
		image.Rect(3, 1, 3, 5),
		image.Rect(1, 3, 5, 3),
		image.Rect(20, 20, 30, 30),
	} {
		got := Crop(src, rect)
		if got != src {
			t.Fatalf("rect %v: expected unchanged image, got %v", rect, got.Bounds())
		}
	}

	if got := Crop(nil, image.Rect(0, 0, 5, 5)); got != nil {
		t.Fatalf("expected nil for nil input, got %v", got)
	}
}
