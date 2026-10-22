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
	//var mapIMG string
	//var maskIMG string
	//var densityIMG string
	//switch choice {
	//case 1:
	//	mapIMG = "Ireland_map.png"
	//	maskIMG = "Ireland_mask.png"
	//	densityIMG = "Ireland_density_mask.png"
	//case 2:
	//	mapIMG = "UK_map.png"
	//	maskIMG = "UK_mask.png"
	//	densityIMG = "UK_density_mask.png"
	//default:
	//	fmt.Println("Invalid choice, loading Ireland map")
	//}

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
