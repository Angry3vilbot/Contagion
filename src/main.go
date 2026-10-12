package main

import (
	"fmt"
	"math/rand/v2"
)

type State int

const (
	EMPTY State = iota
	HEALTHY
	INFECTED
	CONTAGIOUS
)

const gridX = 10
const gridY = 10
const loopCount = 10

func printGrid(grid [gridX][gridY]State) {
	for row := range grid {
		for col := range gridY {
			fmt.Print(grid[row][col])
		}
		fmt.Println()
	}
	fmt.Println()
}

func main() {
	// 0 = empty
	// 1 = occupied and not infected
	// 2 = infected
	// 3 = infected and contagious

	var grid = [gridX][gridY]State{}

	for row := range gridX {
		for col := range gridY {
			num := rand.IntN(100)
			if num >= 50 {
				grid[row][col] = EMPTY
			} else if num >= 15 {
				grid[row][col] = HEALTHY
			} else if num >= 5 {
				grid[row][col] = INFECTED
			} else {
				grid[row][col] = CONTAGIOUS
			}
		}
	}
	printGrid(grid)

	var offsets = [8][2]int{
		{-1, -1},
		{-1, 0},
		{-1, 1},
		{0, -1},
		{0, 1},
		{1, -1},
		{1, 0},
		{1, 1},
	}

	for range loopCount {
		for row := range gridX {
			for col := range gridY {
				if grid[row][col] == CONTAGIOUS {
					for _, offset := range offsets {
						oRow := row + offset[0]
						oCol := col + offset[1]
						if oRow >= 0 && oRow < gridX && oCol >= 0 && oCol < gridY {
							if grid[oRow][oCol] == HEALTHY {
								num := rand.IntN(100)
								if num < 30 {
									grid[oRow][oCol] = INFECTED
								}
							}
						}
					}
				} else if grid[row][col] == INFECTED {
					num := rand.IntN(100)
					if num < 30 {
						grid[row][col] = CONTAGIOUS
					}
				}
			}
		}
		printGrid(grid)
	}
}
