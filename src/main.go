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
	immunityChance     int
	iterationsInfected int
}

const gridX = 10
const gridY = 50
const loopCount = 100000
const infectionChance = 30
const progressionChance = 30
const baseCureChance = 5
const timeToDeath = 15 // maximum cureChance = baseCureChance*timeToDeath, deathChance is the inverse of that
const moveChance = 50
const maxResistance = 1 // 1 = 0.1%, maximum probability of agent being immune to infection

// make sure any range is 1 <= range <= maxRange
const healthyMaxRange = 2 // currently unused
const infectedMaxRange = 3
const maxRange = 3

var offsetRings [maxRange][][2]int

func initOffsets() {
	for radius := 1; radius <= maxRange; radius++ {
		var newOffsets [][2]int

		abs := func(i int) int {
			if i < 0 {
				return -i
			}
			return i
		}

		for dx := -radius; dx <= radius; dx++ {
			for dy := -radius; dy <= radius; dy++ {
				if max(abs(dx), abs(dy)) != radius {
					continue
				}

				newOffsets = append(newOffsets, [2]int{dx, dy})
			}
		}
		offsetRings[radius-1] = newOffsets
	}
}

func shuffleRings() {
	for index, ring := range offsetRings {
		if index == 0 {
			continue
		}
		rand.Shuffle(len(ring), func(i, j int) {
			ring[i], ring[j] = ring[j], ring[i]
		})
	}
}

func newAgent(x, y, immunityChance int, state State) *Agent {
	return &Agent{
		x:                  x,
		y:                  y,
		state:              state,
		immunityChance:     immunityChance,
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
			case num >= 60:
				// Do nothing, the tile is empty
			case num >= 15:
				grid[row][col] = newAgent(row, col, rand.IntN(maxResistance), HEALTHY)
				*agents = append(*agents, grid[row][col])
			case num >= 10:
				grid[row][col] = newAgent(row, col, rand.IntN(maxResistance), INFECTED)
				*agents = append(*agents, grid[row][col])
			default:
				grid[row][col] = newAgent(row, col, rand.IntN(maxResistance), CONTAGIOUS)
				*agents = append(*agents, grid[row][col])
			}
		}
	}
}

func isInBounds(x, y int) bool {
	return x >= 0 && x < gridX && y >= 0 && y < gridY
}

func getDirection(agentPos, offsetPos int) int {
	if agentPos == offsetPos {
		return 0
	}
	if agentPos < offsetPos {
		return 1
	}
	return -1
}

func moveAgent(grid *[gridX][gridY]*Agent, agent *Agent) {
	randomNum := rand.IntN(100)
	if randomNum < moveChance {
		return
	}
	randomlyMoveAgent(grid, agent)
}

func seekHealthyAgent(grid *[gridX][gridY]*Agent, agent *Agent) {
	for _, offset := range offsetRings[0] {
		offX := offset[0] + agent.x
		offY := offset[1] + agent.y
		if isInBounds(offX, offY) && grid[offX][offY] != nil {
			if grid[offX][offY].state == HEALTHY {
				return
			}
		}
	}

	for i := 1; i <= infectedMaxRange-1; i++ {
		for _, offset := range offsetRings[i] {
			offX := offset[0] + agent.x
			offY := offset[1] + agent.y
			if isInBounds(offX, offY) && grid[offX][offY] != nil && grid[offX][offY].state == HEALTHY {
				newX := getDirection(agent.x, offX) + agent.x
				newY := getDirection(agent.y, offY) + agent.y

				if grid[newX][newY] == nil {
					//fmt.Printf("Found healthy agent at (%d, %d)\n", offX, offY)
					//fmt.Printf("Moved agent from (%d, %d) to (%d, %d)\n", agent.x, agent.y, newX, newY)
					grid[agent.x][agent.y] = nil
					agent.x = newX
					agent.y = newY
					grid[agent.x][agent.y] = agent
					return
				}

				//fmt.Printf("Agent at (%d, %d) was blocked to move to healthy agent at (%d, %d)\n", agent.x, agent.y, offX, offY)
				//printGrid(grid)
			}
		}
	}
	randomlyMoveAgent(grid, agent)
}

func randomlyMoveAgent(grid *[gridX][gridY]*Agent, agent *Agent) {
	randomNum := rand.IntN(8)
	newX := offsetRings[0][randomNum][0] + agent.x
	newY := offsetRings[0][randomNum][1] + agent.y
	if isInBounds(newX, newY) && grid[newX][newY] == nil {
		//fmt.Printf("Moved agent from (%d, %d) to (%d, %d)\n", agent.x, agent.y, newX, newY)
		grid[agent.x][agent.y] = nil
		agent.x = newX
		agent.y = newY
		grid[agent.x][agent.y] = agent
	}
}

func spreadInfection(grid *[gridX][gridY]*Agent, agent *Agent) {
	for _, offset := range offsetRings[0] {
		oRow := agent.x + offset[0]
		oCol := agent.y + offset[1]

		if !isInBounds(oRow, oCol) || grid[oRow][oCol] == nil || grid[oRow][oCol].state != HEALTHY {
			continue
		}

		if rand.IntN(100) < infectionChance {
			grid[oRow][oCol].state = INFECTED
		}
	}
}

func progressInfection(agent *Agent) {
	if rand.IntN(100) < progressionChance {
		agent.state = CONTAGIOUS
	}
}

func cureInfection(agent *Agent) bool {
	if rand.IntN(100) < baseCureChance*agent.iterationsInfected {
		agent.iterationsInfected = 0
		if rand.IntN(1000) <= agent.immunityChance { // <= intentional
			agent.state = CURED
		} else {
			agent.state = HEALTHY
		}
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

	initOffsets()
	initGrid(&grid, &agents)
	printGrid(&grid)
	for i := range loopCount {
		eradicated := true
		shuffleRings()
		for _, agent := range agents {
			switch agent.state {
			case HEALTHY:
				moveAgent(&grid, agent)
			case INFECTED:
				eradicated = false
				moveAgent(&grid, agent)
				progressInfection(agent)
			case CONTAGIOUS:
				eradicated = false
				spreadInfection(&grid, agent)
				if !cureInfection(agent) {
					if agent.iterationsInfected >= timeToDeath {
						die(agent)
						deaths++
					} else {
						agent.iterationsInfected++
						seekHealthyAgent(&grid, agent)
					}
				}
			case DEAD: // make them respawn maybe
				//grid[agent.x][agent.y] = nil // remove them from the grid for now
			case CURED: // nothing for now, potentially lose immunity after some time
			default:
				// Others don't matter
			}
		}
		//if i%1000 == 0 {
		//	fmt.Println(i)
		//	printGrid(&grid)
		//}
		//fmt.Println(i)
		//printGrid(&grid)
		if eradicated {
			fmt.Println("Infection eradicated, every infected person was cured or died")
			fmt.Println(i)
			break
		}
	}
	fmt.Println("Deaths: ", deaths)
	printGrid(&grid)
}
