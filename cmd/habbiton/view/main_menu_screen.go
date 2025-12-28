package view

import "habitton/cmd/habbiton/data"
import "github.com/nsf/termbox-go"

func DrawScreen(input data.Input) {
	var bar = "********************"
	var barTitle = bar + input.Title + bar
	drawText(1, 1, barTitle, termbox.ColorWhite)
	drawText(5, 5, "1. List Active Windows", termbox.ColorBlue)
	drawText(5, 7, "2. SITH", termbox.ColorRed)
	drawText(1, 10, bar+bar, termbox.ColorWhite)
}

func drawText(x, y int, text string, fg termbox.Attribute) {
	for i, ch := range text {
		termbox.SetCell(x+i, y, ch, fg, termbox.ColorDefault)
	}
}
