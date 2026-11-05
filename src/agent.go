package main

import (
	"math/rand/v2"
	"sync"
	"sync/atomic"
)

type State int32

const (
	HEALTHY State = iota
	INFECTED
	CONTAGIOUS
	IMMUNE
	DEAD
)

type Agent struct {
	x, y               int
	state              atomic.Int32
	immunityChance     int
	iterationsInfected int
}

type Grid [][]atomic.Pointer[Agent]

type Counter struct {
	count, total int
	mu           sync.Mutex
}

// var gridMu = sync.RWMutex{}
var eradicated = false

const (
	healthySpawnCount = 1000 // lower means more infected spawn at beginning
	infectionChance   = 90
	progressionChance = 30
	baseCureChance    = 5
	timeToDeath       = 15 // maximum cureChance = baseCureChance*timeToDeath, deathChance is the inverse of that
	moveChance        = 50
	maxResistance     = 5 // 1 = 0.1%, maximum probability of an agent becoming immune to infection

	// make sure any range is 1 <= range <= maxRange
	healthyMaxRange  = 2
	infectedMaxRange = 5
	maxRange         = 5
)

var (
	OffsetRings  [maxRange][][2]int
	world        *World
	gridX, gridY int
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
	for _, ring := range OffsetRings {
		rand.Shuffle(len(ring), func(i, j int) {
			ring[i], ring[j] = ring[j], ring[i]
		})
	}
}

func newAgent(x, y, immunityChance int, state State) *Agent {
	a := &Agent{
		x:                  x,
		y:                  y,
		immunityChance:     immunityChance,
		iterationsInfected: 0,
	}
	a.state.Store(int32(state))
	return a
}

func (a *Agent) getState() State {
	return State(a.state.Load())
}

func InitGrid(game *Game) Grid {
	world = game.world
	gridX = world.Width
	gridY = world.Height
	grid := make(Grid, gridX)
	for x := range gridX {
		grid[x] = make([]atomic.Pointer[Agent], gridY)
		//grid[x] = make([]*Agent, gridY)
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
				a := newAgent(x, y, rand.IntN(maxResistance), CONTAGIOUS)
				grid[x][y].Store(a)
				game.agents = append(game.agents, a)
				game.contagious.Add(1)
			case num <= 2:
				a := newAgent(x, y, rand.IntN(maxResistance), INFECTED)
				grid[x][y].Store(a)
				game.agents = append(game.agents, a)
				game.infected.Add(1)
			default:
				a := newAgent(x, y, rand.IntN(maxResistance), HEALTHY)
				grid[x][y].Store(a)
				game.agents = append(game.agents, a)
				game.healthy.Add(1)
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
		target := grid[offX][offY].Load()
		if isInBounds(offX, offY) && target != nil {
			if target.getState() == HEALTHY {
				return
			}
		}
	}

	for i := 1; i <= infectedMaxRange-1; i++ {
		if checkAndMoveAgent(grid, agent, i, 1, HEALTHY) {
			return
		}
	}
	randomlyMoveAgent(grid, agent)
}

func runAwayFromContagiousAgent(grid Grid, agent *Agent) {
	for i := range healthyMaxRange {
		if checkAndMoveAgent(grid, agent, i, -1, CONTAGIOUS) {
			return
		}
	}
	randomlyMoveAgent(grid, agent)
}

func tryMove(newX, newY int, grid Grid, agent *Agent) bool {
	if grid[newX][newY].Load() == nil {
		grid[agent.x][agent.y].Store(nil)
		agent.x = newX
		agent.y = newY
		grid[agent.x][agent.y].Store(agent)
		return true
	}
	return false
}

func checkAndMoveAgent(grid Grid, agent *Agent, i, dir int, checkState State) bool {
	for _, offset := range OffsetRings[i] {
		offX := offset[0] + agent.x
		offY := offset[1] + agent.y

		if isInBounds(offX, offY) {
			target := grid[offX][offY].Load()

			if target != nil && target.getState() == checkState {
				newX := getDirection(agent.x, offX)*dir + agent.x
				newY := getDirection(agent.y, offY)*dir + agent.y

				if isInBounds(newX, newY) && tryMove(newX, newY, grid, agent) {
					return true
				}
			}
		}
	}
	return false
}

func randomlyMoveAgent(grid Grid, agent *Agent) {
	randomNum := rand.IntN(8)
	newX := OffsetRings[0][randomNum][0] + agent.x
	newY := OffsetRings[0][randomNum][1] + agent.y

	if isInBounds(newX, newY) {
		tryMove(newX, newY, grid, agent)
	}
}

func spreadInfection(grid Grid, agent *Agent, game *Game) {
	for _, offset := range OffsetRings[0] {
		oRow := agent.x + offset[0]
		oCol := agent.y + offset[1]

		target := grid[oRow][oCol].Load()

		if !isInBounds(oRow, oCol) || target == nil || target.getState() != HEALTHY {
			continue
		}

		if rand.IntN(100) < infectionChance {
			if target.state.CompareAndSwap(int32(HEALTHY), int32(INFECTED)) {
				game.infected.Add(1)
				game.healthy.Add(-1)
			}
		}
	}
}

func progressInfection(agent *Agent, game *Game) {
	if rand.IntN(100) < progressionChance {
		agent.state.Store(int32(CONTAGIOUS))
		game.infected.Add(-1)
		game.contagious.Add(1)
	}
}

func cureInfection(agent *Agent, game *Game) bool {
	if rand.IntN(100) < baseCureChance*agent.iterationsInfected {
		agent.iterationsInfected = 0
		if rand.IntN(1000) <= agent.immunityChance { // <= intentional
			agent.state.Store(int32(IMMUNE))
			game.cured.Add(1)
		} else {
			agent.state.Store(int32(HEALTHY))
			game.healthy.Add(1)
		}
		game.contagious.Add(-1)
		return true
	}
	return false
}

func die(agent *Agent) {
	agent.state.Store(int32(DEAD))
}

func Worker(game *Game, counter *Counter) {
	defer game.wg.Done()
	for {
		counter.mu.Lock()
		if counter.count >= counter.total {
			counter.mu.Unlock()
			return
		}
		agent := game.agents[counter.count]
		counter.count++
		counter.mu.Unlock()

		switch State(agent.state.Load()) {
		case HEALTHY:
			runAwayFromContagiousAgent(game.grid, agent)
		case INFECTED:
			eradicated = false
			moveAgent(game.grid, agent)
			progressInfection(agent, game)
		case CONTAGIOUS:
			eradicated = false
			spreadInfection(game.grid, agent, game)
			if !cureInfection(agent, game) {
				if agent.iterationsInfected >= timeToDeath {
					die(agent)
					game.deaths.Add(1)
					game.contagious.Add(-1)
				} else {
					agent.iterationsInfected++
					seekHealthyAgent(game.grid, agent)
				}
			}
		case IMMUNE:
			runAwayFromContagiousAgent(game.grid, agent)
		default:
			// Others don't matter
		}
	}
}

func GameIter(game *Game) {
	eradicated = true
	shuffleRings()

	counter := &Counter{total: len(game.agents)}
	game.wg.Add(game.workers)

	for range game.workers {
		go Worker(game, counter)
	}

	game.wg.Wait()
	game.eradicated = eradicated
	game.iterations++
}
