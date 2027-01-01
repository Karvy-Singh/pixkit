package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

// Keep the filename end of a path without splitting a wide or combined character.
func pathTail(path string, cells int) string {
	width := uniseg.StringWidth(path)
	if width <= cells {
		return path
	}
	g := uniseg.NewGraphemes(path)
	for g.Next() {
		width -= g.Width()
		if width < cells {
			_, end := g.Positions()
			return "…" + path[end:]
		}
	}
	return "…"
}

func (ir *ImageRenderer) drawStatus(pointer string) {
	w, y := ir.termWidth, ir.termHeight-1
	if y < 0 || w < 1 {
		return
	}
	size := ir.img.Bounds().Size()
	text := fmt.Sprintf("%s %dx%d", strings.ToUpper(ir.format), size.X, size.Y)
	if ir.saveMessage != "" {
		text = ir.saveMessage + " | " + text
	}

	available := w - uniseg.StringWidth(text) - len(" | ")
	if available > 0 {
		text += " | "
		path := ir.savePath()
		// On narrow screens give the save destination priority.
		if ir.outputPath != "" && available >= 12 {
			available -= len(" -> ")
			name := pathTail(filepath.Base(ir.inputPath), max(available/2, available-uniseg.StringWidth(path)))
			text += name + " -> "
			available -= uniseg.StringWidth(name)
		}
		text += pathTail(path, available)
	}
	if pointer != "" && uniseg.StringWidth(text+" | "+pointer) <= w {
		text += " | " + pointer
	}

	style := tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack)
	for col := 0; col < w; col++ {
		ir.screen.SetContent(col, y, ' ', nil, style)
	}
	col := 0
	g := uniseg.NewGraphemes(text)
	for g.Next() {
		width := g.Width()
		if width == 0 {
			continue
		}
		if col+width > w {
			break
		}
		runes := g.Runes()
		ir.screen.SetContent(col, y, runes[0], runes[1:], style)
		col += width
	}
}
