package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
)

type World struct {
	Width   int
	Height  int
	Padding int
	Land    [][]bool
	Density [][]int
}

func NewWorld(pathToMask, pathToMap, pathToDensityMask string) (image.Image, *World) {
	const padding = maxRange
	img := ImportImage(pathToMask)
	worldMap := ImportImage(pathToMap)
	densityMap := ImportImage(pathToDensityMask)

	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()

	pw := w + 2*padding
	ph := h + 2*padding

	world := &World{
		Width:   pw,
		Height:  ph,
		Padding: padding,
		Land:    make([][]bool, ph),
		Density: make([][]int, ph),
	}

	for y := range ph {
		world.Land[y] = make([]bool, pw)
		world.Density[y] = make([]int, pw)
	}

	for y := range h {
		for x := range w {
			colour := color.GrayModel.Convert(
				img.At(bounds.Min.X+x, bounds.Min.Y+y),
			).(color.Gray)
			// Black is land, white is water
			world.Land[y+padding][x+padding] = colour.Y < 128

			density := color.GrayModel.Convert(
				densityMap.At(bounds.Min.X+x, bounds.Min.Y+y),
			).(color.Gray)

			world.Density[y+padding][x+padding] = int(density.Y)
		}
	}

	return worldMap, world
}

func ImportImage(pathToImage string) image.Image {
	file, err1 := os.Open(pathToImage)
	if err1 != nil {
		panic(err1)
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			panic(err)
		}
	}(file)

	img, err2 := png.Decode(file)
	if err2 != nil {
		panic(err2)
	}
	return img
}
