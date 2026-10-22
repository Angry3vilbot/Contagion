package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

var (
	screenWidth  = 1280
	screenHeight = 720
)

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Contagion")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	game := &Game{}
	SelectionMenu.options = append(SelectionMenu.options, *NewMapOption("ireland"))
	SelectionMenu.options = append(SelectionMenu.options, *NewMapOption("uk"))

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
