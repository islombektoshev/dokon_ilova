// Package main presents the simpliest giu hello-world app.
package main

import (
	"image/color"

	g "github.com/AllenDang/giu"
)

var content string
var rang = color.RGBA{0, 0, 0, 255}

func loop() {
	w := g.SingleWindow()
	w.Layout(
		g.Label("Assalomu Aleykum, Xush keldingiz"),
		g.InputTextMultiline(&content).Size(g.Auto, g.Auto),
	)
}

func main() {
	wnd := g.NewMasterWindow("Bizning Dastur", 800, 400,
		g.MasterWindowFlagsFloating|g.MasterWindowFlagsFrameless)
	wnd.SetBgColor(rang)
	wnd.Run(loop)
}
