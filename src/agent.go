package main

import (
	"math/rand/v2"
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

type Grid [][]*Agent

const (
	healthySpawnCount = 5000 // lower means more infected spawn at beginning
	infectionChance   = 30
	progressionChance = 30
	baseCureChance    = 5
	timeToDeath       = 15 // maximum cureChance = baseCureChance*timeToDeath, deathChance is the inverse of that
	moveChance        = 50
	maxResistance     = 5 // 1 = 0.1%, maximum probability of an agent becoming immune to infection

	// make sure any range is 1 <= range <= maxRange
	healthyMaxRange  = 2 // currently unused
	infectedMaxRange = 5
	maxRange         = 5
)

var OffsetRings [maxRange][][2]int
var world *World
var (
	gridX, gridY int
)
var (
	healthyCount    = 0
	contagiousCount = 0
	infectedCount   = 0
	curedCount      = 0
)

func InitOffsets() {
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
		OffsetRings[radius-1] = newOffsets
	}
}

func shuffleRings() {
	for index, ring := range OffsetRings {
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

func InitGrid(game *Game) Grid {
	world = game.world
	gridX = world.Width
	gridY = world.Height
	grid := make(Grid, gridX)
	for x := range gridX {
		grid[x] = make([]*Agent, gridY)
		for y := range gridY {
			if !world.IsLand(x, y) {
				continue
			}

			density := world.CheckDensity(x, y)
			if density <= 0 {
				continue
			}

			// Invert the density: 0 becomes 255, 255 becomes 0.
			d := float64(255-density) / 255.0
			probability := d*0.5 + d*d*0.5

			if rand.Float64() >= probability {
				continue
			}

			num := rand.IntN(healthySpawnCount)
			switch {
			case num <= 1:
				grid[x][y] = newAgent(x, y, rand.IntN(maxResistance), CONTAGIOUS)
				game.agents = append(game.agents, grid[x][y])
				contagiousCount++
			case num <= 2:
				grid[x][y] = newAgent(x, y, rand.IntN(maxResistance), INFECTED)
				game.agents = append(game.agents, grid[x][y])
				infectedCount++
			default:
				grid[x][y] = newAgent(x, y, rand.IntN(maxResistance), HEALTHY)
				game.agents = append(game.agents, grid[x][y])
				healthyCount++
			}
		}
	}
	return grid
}

func isInBounds(x, y int) bool {
	return x >= 0 && x < gridX && y >= 0 && y < gridY && world.IsLand(x, y)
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

func moveAgent(grid Grid, agent *Agent) {
	randomNum := rand.IntN(100)
	if randomNum >= moveChance {
		randomlyMoveAgent(grid, agent)
	}
}

func seekHealthyAgent(grid Grid, agent *Agent) {
	for _, offset := range OffsetRings[0] {
		offX := offset[0] + agent.x
		offY := offset[1] + agent.y
		if isInBounds(offX, offY) && grid[offX][offY] != nil {
			if grid[offX][offY].state == HEALTHY {
				return
			}
		}
	}

	for i := 1; i <= infectedMaxRange-1; i++ {
		for _, offset := range OffsetRings[i] {
			offX := offset[0] + agent.x
			offY := offset[1] + agent.y
			if isInBounds(offX, offY) && grid[offX][offY] != nil && grid[offX][offY].state == HEALTHY {
				newX := getDirection(agent.x, offX) + agent.x
				newY := getDirection(agent.y, offY) + agent.y

				if grid[newX][newY] == nil {
					grid[agent.x][agent.y] = nil
					agent.x = newX
					agent.y = newY
					grid[agent.x][agent.y] = agent
					return
				}
			}
		}
	}
	randomlyMoveAgent(grid, agent)
}

func randomlyMoveAgent(grid Grid, agent *Agent) {
	randomNum := rand.IntN(8)
	newX := OffsetRings[0][randomNum][0] + agent.x
	newY := OffsetRings[0][randomNum][1] + agent.y
	if isInBounds(newX, newY) && grid[newX][newY] == nil {
		grid[agent.x][agent.y] = nil
		agent.x = newX
		agent.y = newY
		grid[agent.x][agent.y] = agent
	}
}

func spreadInfection(grid Grid, agent *Agent) {
	for _, offset := range OffsetRings[0] {
		oRow := agent.x + offset[0]
		oCol := agent.y + offset[1]

		if !isInBounds(oRow, oCol) || grid[oRow][oCol] == nil || grid[oRow][oCol].state != HEALTHY {
			continue
		}

		if rand.IntN(100) < infectionChance {
			grid[oRow][oCol].state = INFECTED
			infectedCount++
			healthyCount--
		}
	}
}

func progressInfection(agent *Agent) {
	if rand.IntN(100) < progressionChance {
		agent.state = CONTAGIOUS
		infectedCount--
		contagiousCount++
	}
}

func cureInfection(agent *Agent) bool {
	if rand.IntN(100) < baseCureChance*agent.iterationsInfected {
		agent.iterationsInfected = 0
		if rand.IntN(1000) <= agent.immunityChance { // <= intentional
			agent.state = CURED
			curedCount++
		} else {
			agent.state = HEALTHY
			healthyCount++
		}
		contagiousCount--
		return true
	}
	return false
}

func die(agent *Agent) {
	agent.state = DEAD
}

func updateCounters(game *Game) {
	game.healthy = healthyCount
	game.infected = infectedCount
	game.contagious = contagiousCount
	game.cured = curedCount
}

func GameIter(game *Game) {
	game.eradicated = true
	shuffleRings()
	for _, agent := range game.agents {
		switch agent.state {
		case HEALTHY:
			moveAgent(game.grid, agent)
		case INFECTED:
			game.eradicated = false
			moveAgent(game.grid, agent)
			progressInfection(agent)
		case CONTAGIOUS:
			game.eradicated = false
			spreadInfection(game.grid, agent)
			if !cureInfection(agent) {
				if agent.iterationsInfected >= timeToDeath {
					die(agent)
					game.deaths++
					contagiousCount--
				} else {
					agent.iterationsInfected++
					seekHealthyAgent(game.grid, agent)
				}
			}
		case DEAD: // make them respawn maybe
		case CURED: // nothing for now, potentially lose immunity after some time
			moveAgent(game.grid, agent)
		default:
			// Others don't matter
		}
	}
	updateCounters(game)
}
