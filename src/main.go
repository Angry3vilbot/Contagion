package main

import (
	"fmt"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	screenWidth  int = 1920
	screenHeight int = 1080
)

func main() {
	fmt.Println("Choose map:")
	fmt.Println("1. Ireland (density map not yet implemented)")
	fmt.Println("2. UK")

	var choice int
	_, err := fmt.Scan(&choice)
	if err != nil {
		return
	}

	var mapIMG string
	var maskIMG string
	var densityIMG string
	switch choice {
	case 1:
		mapIMG = "Ireland_map.png"
		maskIMG = "Ireland_mask.png"
		densityIMG = "Ireland_density_mask.png"
	case 2:
		mapIMG = "UK_map.png"
		maskIMG = "UK_mask.png"
		densityIMG = "UK_density_mask.png"
	default:
		fmt.Println("Invalid choice, loading Ireland map")
	}

	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Contagion")
	game := &Game{}

	mapImg, world, err := NewWorld("./src/img/"+maskIMG, "./src/img/"+mapIMG, "./src/img/"+densityIMG)
	if err != nil {
		log.Fatal(err)
	}
	game.world = world
	game.worldMap = ebiten.NewImageFromImage(mapImg)
	camera = &Camera{
		x:    float64(game.worldMap.Bounds().Dx()) / 2,
		y:    float64(game.worldMap.Bounds().Dy()) / 2,
		zoom: 0.8,
	}

	game.grid = InitGrid(&game.agents, game.world)
	InitOffsets()
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
