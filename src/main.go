package main

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
)

type State int

const (
	EMPTY State = iota
	HEALTHY
	INFECTED
	CONTAGIOUS
	CURED
	DEAD
)

type Agent struct {
	x, y               int
	state              State
	resistance         int
	iterationsInfected int
}

const gridX = 10
const gridY = 50
const loopCount = 1000
const infectionChance = 30
const progressionChance = 30
const baseCureChance = 10
const timeToDeath = 7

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

func newAgent(x, y, resistance int, state State) *Agent {
	return &Agent{
		x:                  x,
		y:                  y,
		state:              state,
		resistance:         resistance,
		iterationsInfected: 0,
	}
}

func printGrid(grid *[gridX][gridY]*Agent) {
	buffer := strings.Builder{}

	for row := range grid {
		for col := range gridY {
			if grid[row][col] != nil {
				value := strconv.Itoa(int(grid[row][col].state))
				buffer.WriteString(value)
			} else {
				buffer.WriteByte('0')
			}
		}
		buffer.WriteByte('\n')
	}
	buffer.WriteByte('\n')

	fmt.Println(buffer.String())
}

func initGrid(grid *[gridX][gridY]*Agent, agents *[]*Agent) {
	for row := range gridX {
		for col := range gridY {
			num := rand.IntN(100)
			switch {
			case num >= 50:
				// Do nothing, the tile is empty
			case num >= 15:
				grid[row][col] = newAgent(row, col, rand.IntN(infectionChance), HEALTHY)
				*agents = append(*agents, grid[row][col])
			case num >= 5:
				grid[row][col] = newAgent(row, col, rand.IntN(infectionChance), INFECTED)
				*agents = append(*agents, grid[row][col])
			default:
				grid[row][col] = newAgent(row, col, rand.IntN(infectionChance), CONTAGIOUS)
				*agents = append(*agents, grid[row][col])
			}
		}
	}
}

func moveAgent(grid *[gridX][gridY]*Agent, agent *Agent) {
	// Clamps the resulting values to not go OOB
	newX := max(0, min(gridX-1, rand.IntN(3)-1))
	newY := max(0, min(gridY-1, rand.IntN(3)-1))
	if grid[newX][newY] == nil {
		grid[agent.x][agent.y] = nil
		agent.x = newX
		agent.y = newY
		grid[agent.x][agent.y] = agent
	}
}

func spreadInfection(grid *[gridX][gridY]*Agent, agent *Agent) {
	agent.iterationsInfected++
	for _, offset := range offsets {
		oRow := agent.y + offset[0]
		oCol := agent.x + offset[1]
		isInBounds := oRow >= 0 && oRow < gridX && oCol >= 0 && oCol < gridY

		if !isInBounds || grid[oRow][oCol] == nil || grid[oRow][oCol].state != HEALTHY {
			continue
		}

		if rand.IntN(100) < infectionChance {
			grid[oRow][oCol].state = INFECTED
		}
	}
}

func progressInfection(agent *Agent) {
	agent.iterationsInfected++
	if rand.IntN(100) < progressionChance {
		agent.state = CONTAGIOUS
	}
}

func cureInfection(agent *Agent) bool {
	if rand.IntN(100) < baseCureChance*agent.iterationsInfected {
		agent.state = CURED
		return true
	}
	return false
}

func die(agent *Agent) {
	agent.state = DEAD
}

func main() {
	var grid [gridX][gridY]*Agent
	var agents []*Agent
	var deaths = 0

	initGrid(&grid, &agents)
	printGrid(&grid)

	for i := range loopCount {
		eradicated := true
		for _, agent := range agents {
			if agent.state != DEAD {
				moveAgent(&grid, agent)
			}

			switch agent.state {
			case INFECTED:
				eradicated = false
				progressInfection(agent)
				cureInfection(agent)
			case CONTAGIOUS:
				eradicated = false
				spreadInfection(&grid, agent)
				if !cureInfection(agent) && agent.iterationsInfected >= timeToDeath {
					die(agent)
					deaths++
				}
			case DEAD: // make them respawn maybe
			default:
				// Others don't matter
			}
		}
		fmt.Println(i)
		printGrid(&grid)
		if eradicated {
			fmt.Println("Infection eradicated, every infected person was cured or died")
			break
		}
	}
	fmt.Println("Deaths: ", deaths)
}
