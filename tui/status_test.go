package tui

import (
	"image"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Karvy-Singh/pixkit/tools"
	"github.com/gdamore/tcell/v2"
)

func statusRow(scr tcell.Screen) string {
	w, h := scr.Size()
	var text strings.Builder
	for x := 0; x < w; {
		r, comb, _, width := scr.GetContent(x, h-1)
		text.WriteRune(r)
		text.WriteString(string(comb))
		x += max(1, width)
	}
	return strings.TrimRight(text.String(), " ")
}

func TestStatusTracksImageAndSave(t *testing.T) {
	t.Chdir(t.TempDir())
	ir, scr := newTestRenderer(t, 60, 40, 96, 24)
	defer scr.Fini()
	ir.inputPath, ir.format = "in/photo.jpg", "jpeg"
	ir.outputPath = "edited.png"
	ir.Draw()
	check := func(parts ...string) {
		t.Helper()
		text := statusRow(scr)
		for _, part := range parts {
			if !strings.Contains(text, part) {
				t.Fatalf("status %q is missing %q", text, part)
			}
		}
	}
	check("photo.jpg", "JPEG", "60x40", ir.outputPath)
	key := func(k tcell.Key) { ir.handleEvent(tcell.NewEventKey(k, 0, tcell.ModNone)) }
	key(tcell.KeyCtrlS)
	check("Saved", ir.outputPath)
	if _, _, err := ir.GetImage(ir.outputPath); err != nil {
		t.Fatal(err)
	}

	ir.applyImage(image.NewNRGBA(image.Rect(0, 0, 40, 30)))
	check("40x30")
	if strings.Contains(statusRow(scr), "Saved") {
		t.Fatal("stale save message after edit")
	}
	key(tcell.KeyCtrlZ)
	check("60x40")
	// The image area can disappear during a resize. History should still work.
	scr.SetSize(20, 1)
	ir.handleEvent(tcell.NewEventResize(20, 1))
	key(tcell.KeyCtrlY)
	check("40x30")
	scr.SetSize(96, 24)
	ir.handleEvent(tcell.NewEventResize(96, 24))
	ir.outputPath = filepath.Join("missing", "copy.png")
	key(tcell.KeyCtrlS)
	check("Save failed", "copy.png")
	ir.handleEvent(tcell.NewEventMouse(ir.offsetXCells, ir.offsetYCells, tcell.ButtonNone, tcell.ModNone))
	check("Save failed", "40x30", "Pointer over image")
}

func TestStatusFitsAfterTerminalResize(t *testing.T) {
	ir, scr := newTestRenderer(t, 40, 600, 80, 32)
	defer scr.Fini()
	ir.inputPath, ir.format = "pictures/猫.png", "png"
	ir.Draw()
	if row := statusRow(scr); !strings.Contains(row, ir.inputPath) {
		t.Fatalf("missing default save path in %q", row)
	}
	ir.outputPath = strings.Repeat("folder/", 20) + "画布.png"
	scr.SetSize(45, 7)
	ir.handleEvent(tcell.NewEventResize(45, 7))
	row := statusRow(scr)
	if !strings.Contains(row, "猫.png") || !strings.Contains(row, "…") || !strings.HasSuffix(row, "画布.png") {
		t.Fatalf("truncated status %q", row)
	}
	for x := 0; x < 45; x++ {
		if ix, _ := ir.MapToImage(x, 6); ix >= 0 {
			t.Fatal("image overlaps status")
		}
		for _, w := range tools.Widgets {
			if w.Contains(x, 6) {
				t.Fatal("tool overlaps status")
			}
		}
	}
}
