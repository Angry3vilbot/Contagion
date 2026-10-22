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
	Land    [][]bool
	Density [][]int
}

func NewWorld(pathToMask, pathToMap, pathToDensityMask string) (image.Image, *World) {
	img := ImportImage(pathToMask)
	worldMap := ImportImage(pathToMap)
	densityMap := ImportImage(pathToDensityMask)

	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()

	world := &World{
		Width:   w,
		Height:  h,
		Land:    make([][]bool, h),
		Density: make([][]int, h),
	}

	for y := range h {
		world.Land[y] = make([]bool, w)
		world.Density[y] = make([]int, w)
		for x := range w {
			colour := color.GrayModel.Convert(
				img.At(bounds.Min.X+x, bounds.Min.Y+y),
			).(color.Gray)
			// Black is land, white is water
			world.Land[y][x] = colour.Y < 128

			density := color.GrayModel.Convert(
				densityMap.At(bounds.Min.X+x, bounds.Min.Y+y),
			).(color.Gray)

			world.Density[y][x] = int(density.Y)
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

func isInWorldBounds(x, y int, world *World) bool {
	return x >= 0 && x < world.Width && y >= 0 && y < world.Height
}

func (world *World) IsLand(x, y int) bool {
	if !isInWorldBounds(x, y, world) {
		return false
	}
	return world.Land[y][x]
}

func (world *World) CheckDensity(x, y int) int {
	if !isInWorldBounds(x, y, world) {
		return 0
	}
	return world.Density[y][x]
}
