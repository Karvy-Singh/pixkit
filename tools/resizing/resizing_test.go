package resizing

import (
	"image"
	"testing"

	"github.com/Karvy-Singh/pixkit/tools"
)

func TestResize(t *testing.T) {
	var resizeTool *tools.Tool
	for _, widget := range tools.Widgets {
		if tool, ok := widget.(*tools.Tool); ok && string(tool.Runes) == "  | ⛶ |  " {
			resizeTool = tool
			break
		}
	}
	if resizeTool == nil {
		t.Fatal("resize tool was not registered")
	}
	resizeTool.Width, resizeTool.Height = len(resizeTool.Runes), 1

	src := image.NewNRGBA(image.Rect(0, 0, 100, 40))
	first := resizeTool.OnClick(1, 0, src)
	second := resizeTool.OnClick(1, 0, first)
	if first.Bounds().Dx() != 120 || first.Bounds().Dy() != 48 {
		t.Fatalf("unexpected first resize dimensions: %v", first.Bounds())
	}
	if second.Bounds().Dx() != 140 || second.Bounds().Dy() != 56 {
		t.Fatalf("resize compounded instead of using the buffer: %v", second.Bounds())
	}

	current := second
	for i := 0; i < 10; i++ {
		if resized := resizeTool.OnClick(9, 0, current); resized != nil {
			current = resized
		}
	}
	if current.Bounds().Dx() != 25 || current.Bounds().Dy() != 10 {
		t.Fatalf("unexpected minimum dimensions: %v", current.Bounds())
	}
	if resized := resizeTool.OnClick(9, 0, current); resized != nil {
		t.Fatalf("expected no resize beyond the minimum scale, got %v", resized.Bounds())
	}
}
