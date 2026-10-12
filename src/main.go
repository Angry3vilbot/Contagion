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
const infectionChance = 30
const progressionChance = 30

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

func printGrid(grid [gridX][gridY]State) {
	for row := range grid {
		for col := range gridY {
			fmt.Print(grid[row][col])
		}
		fmt.Println()
	}
	fmt.Println()
}

func initGrid(grid *[gridX][gridY]State) {
	for row := range gridX {
		for col := range gridY {
			num := rand.IntN(100)
			switch {
			case num >= 50:
				grid[row][col] = EMPTY
			case num >= 15:
				grid[row][col] = HEALTHY
			case num >= 5:
				grid[row][col] = INFECTED
			default:
				grid[row][col] = CONTAGIOUS
			}
		}
	}
}

func spreadInfection(grid *[gridX][gridY]State, row int, col int) {
	for _, offset := range offsets {
		oRow := row + offset[0]
		oCol := col + offset[1]
		isInBounds := oRow >= 0 && oRow < gridX && oCol >= 0 && oCol < gridY

		if !isInBounds || grid[oRow][oCol] != HEALTHY {
			continue
		}

		if rand.IntN(100) < infectionChance {
			grid[oRow][oCol] = INFECTED
		}
	}
}

func progressInfection(grid *[gridX][gridY]State, row int, col int) {
	if rand.IntN(100) < progressionChance {
		grid[row][col] = CONTAGIOUS
	}
}

func main() {
	var grid = [gridX][gridY]State{}

	initGrid(&grid)
	printGrid(grid)

	for range loopCount {
		for row := range gridX {
			for col := range gridY {
				if grid[row][col] == CONTAGIOUS {
					spreadInfection(&grid, row, col)
				} else if grid[row][col] == INFECTED {
					progressInfection(&grid, row, col)
				}
			}
		}
		printGrid(grid)
	}
}
