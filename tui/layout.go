package tui

import (
	"github.com/Karvy-Singh/pixkit/tools"
	"github.com/gdamore/tcell/v2"
)

func LayoutWidgets(scr tcell.Screen) {
	_, h := scr.Size()
	iconW, iconH := 11, 1
	totalH := len(tools.Widgets) * iconH
	startY := max(0, (h-1-totalH)/2)
	startX := 0

	for idx, w := range tools.Widgets {
		if ic, ok := w.(*tools.Tool); ok {
			ic.X = startX
			ic.Y = startY + idx*iconH
			if ic.Y >= h-1 {
				ic.Y = -1 // hide tools that would overlap the status row
			}
			ic.Width = iconW
			ic.Height = iconH
		}
	}
}
