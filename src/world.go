package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
)

type World struct {
	Width  int
	Height int
	Land   [][]bool
}

func NewWorld(pathToMask string, pathToMap string) (image.Image, *World, error) {
	file, err1 := os.Open(pathToMask)
	if err1 != nil {
		return nil, nil, err1
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			panic(err)
		}
	}(file)

	img, err2 := png.Decode(file)
	if err2 != nil {
		return nil, nil, err2
	}

	file, err1 = os.Open(pathToMap)
	if err1 != nil {
		return nil, nil, err1
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			panic(err)
		}
	}(file)

	worldMap, err3 := png.Decode(file)
	if err3 != nil {
		return nil, nil, err3
	}

	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()

	world := &World{
		Width:  w,
		Height: h,
		Land:   make([][]bool, h),
	}

	for y := range h {
		world.Land[y] = make([]bool, w)
		for x := range w {
			colour := color.GrayModel.Convert(
				img.At(bounds.Min.X+x, bounds.Min.Y+y),
			).(color.Gray)
			// Black is land, white is water
			world.Land[y][x] = colour.Y < 128
		}
	}

	return worldMap, world, nil
}

func (world *World) IsLand(x, y int) bool {
	if x < 0 || y < 0 ||
		x >= world.Width || y >= world.Height {
		return false
	}

	return world.Land[y][x]
}
