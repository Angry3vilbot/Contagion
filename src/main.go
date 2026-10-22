package main

import (
	"image"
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

	irelandPrev := ImportImage("./src/img/ireland_prev.png")
	ukPrev := ImportImage("./src/img/uk_prev.png")
	// TODO: Move initialisation to a constructor
	SelectionMenu.options = append(SelectionMenu.options, MapOptions{
		preview:     ebiten.NewImageFromImage(irelandPrev),
		bounds:      image.Rectangle{},
		mapName:     "Ireland_map.png",
		maskName:    "Ireland_mask.png",
		densityName: "Ireland_density_mask.png",
	})
	SelectionMenu.options = append(SelectionMenu.options, MapOptions{
		preview:     ebiten.NewImageFromImage(ukPrev),
		bounds:      image.Rectangle{},
		mapName:     "UK_map.png",
		maskName:    "UK_mask.png",
		densityName: "UK_density_mask.png",
	})

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
