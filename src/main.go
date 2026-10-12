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
	DEAD
)

const gridX = 10
const gridY = 50
const loopCount = 1000
const infectionChance = 30
const progressionChance = 30
const infectedCureChance = 10
const contagiousCureChance = 30
const deathChance = 2 // 1 = 0.1% chance, 0.3% seems to kill them all off, however covid was at 2.7% in the first year and is currently at 0.1-0.2%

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

func printGrid(grid *[gridX][gridY]State) {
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

func cureInfection(grid *[gridX][gridY]State, row int, col int, cureChance int) bool {
	if rand.IntN(100) < cureChance {
		grid[row][col] = HEALTHY
		return true
	}
	return false
}

func die(grid *[gridX][gridY]State, row int, col int) {
	if rand.IntN(1000) < deathChance {
		grid[row][col] = DEAD
	}
}

func main() {
	var grid = [gridX][gridY]State{}

	initGrid(&grid)
	printGrid(&grid)

	for i := range loopCount {
		eradicated := true
		for row := range gridX {
			for col := range gridY {
				switch grid[row][col] {
				case EMPTY: // nothing
				case HEALTHY: // no breaks needed
				case INFECTED:
					eradicated = false
					progressInfection(&grid, row, col)
					cureInfection(&grid, row, col, infectedCureChance)
				case CONTAGIOUS:
					eradicated = false
					spreadInfection(&grid, row, col)
					if !cureInfection(&grid, row, col, contagiousCureChance) {
						die(&grid, row, col)
					}
				case DEAD: // make them respawn maybe
				default:
					panic("Invalid state")
				}
			}
		}
		fmt.Println(i)
		printGrid(&grid)
		if eradicated {
			fmt.Println("Infection eradicated, everyone was cured or died")
			break
		}
	}
}
