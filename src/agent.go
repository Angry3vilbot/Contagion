package main

import (
	"math/rand/v2"
	"sync/atomic"
)

type State int32

const (
	HEALTHY State = iota
	INFECTED
	CONTAGIOUS
	IMMUNE
	ZOMBIE
	ZCOM
	DEAD
)

type Agent struct {
	x, y               int
	state              atomic.Int32
	immunityChance     int
	iterationsInfected int
}

type Grid [][]atomic.Pointer[Agent]

const (
	healthySpawnCount = 1000 // lower means more infected spawn at beginning
	infectionChance   = 90
	progressionChance = 30
	baseCureChance    = 5
	timeToDeath       = 15 // maximum cureChance = baseCureChance*timeToDeath, deathChance is the inverse of that
	moveChance        = 50
	maxResistance     = 5 // 1 = 0.1%, maximum probability of an agent becoming immune to infection
	killChance        = 40

	// make sure any range is 1 <= range <= maxRange
	healthyMaxRange  = 2
	zcomMaxRange     = 3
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

func InitGrid(game *Game, seeded bool) Grid {
	world = game.world
	gridX = world.Width
	gridY = world.Height
	grid := make(Grid, gridX)
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	if seeded {
		rng = rand.New(rand.NewPCG(67, 69))
	}
	for x := range gridX {
		grid[x] = make([]atomic.Pointer[Agent], gridY)
		for y := range gridY {
			if !world.Land[y][x] {
				continue
			}

			density := world.Density[y][x]
			if density <= 0 {
				continue
			}

			// Invert the density: 0 becomes 255, 255 becomes 0.
			d := float64(255-density) / 255.0
			probability := d*0.5 + d*d*0.5

			if rng.Float64() >= probability {
				continue
			}

			num := rng.IntN(healthySpawnCount)
			switch {
			case num <= 1:
				a := newAgent(x, y, rng.IntN(maxResistance), ZCOM)
				grid[x][y].Store(a)
				game.agents = append(game.agents, a)
				game.zcom.Add(1)
			case num <= 2:
				a := newAgent(x, y, rng.IntN(maxResistance), INFECTED)
				grid[x][y].Store(a)
				game.agents = append(game.agents, a)
				game.infected.Add(1)
			default:
				a := newAgent(x, y, rng.IntN(maxResistance), HEALTHY)
				grid[x][y].Store(a)
				game.agents = append(game.agents, a)
				game.healthy.Add(1)
			}
		}
	}
	return grid
}

func isInBounds(x, y int) bool {
	return world.Land[y][x] // no need for bounds checks anymore as grid is padded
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
		if isInBounds(offX, offY) {
			target := grid[offX][offY].Load()
			if target != nil {
				state := target.getState()
				if state == HEALTHY || state == ZCOM {
					return
				}
			}
		}
	}

	checkRange := 0
	if agent.getState() == INFECTED {
		checkRange = infectedMaxRange
	} else {
		checkRange = zcomMaxRange
	}
	for i := 1; i <= checkRange-1; i++ {
		if checkAndMoveAgent(grid, agent, i, 1, ZCOM, HEALTHY) {
			return
		}
	}
	randomlyMoveAgent(grid, agent)
}

func runAwayFromContagiousAgent(grid Grid, agent *Agent) {
	for i := range healthyMaxRange {
		if checkAndMoveAgent(grid, agent, i, -1, ZOMBIE, CONTAGIOUS) {
			return
		}
	}
	randomlyMoveAgent(grid, agent)
}

func tryMove(newX, newY int, grid Grid, agent *Agent) bool {
	if grid[newX][newY].CompareAndSwap(nil, agent) {
		grid[agent.x][agent.y].Store(nil)
		agent.x, agent.y = newX, newY
		return true
	}
	return false
}

func checkAndMoveAgent(grid Grid, agent *Agent, i, dir int, checkStates ...State) bool {
	for _, offset := range OffsetRings[i] {
		offX := offset[0] + agent.x
		offY := offset[1] + agent.y

		if isInBounds(offX, offY) {
			target := grid[offX][offY].Load()

			if target != nil {
				targetState := target.getState()
				for _, state := range checkStates {
					if state == targetState {
						newX := getDirection(agent.x, offX)*dir + agent.x
						newY := getDirection(agent.y, offY)*dir + agent.y

						if isInBounds(newX, newY) && tryMove(newX, newY, grid, agent) {
							return true
						}
					}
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

		if !isInBounds(oRow, oCol) {
			continue
		}
		target := grid[oRow][oCol].Load()
		if target == nil || target.getState() != HEALTHY {
			continue
		}

		if rand.IntN(100) < infectionChance && target.state.CompareAndSwap(int32(HEALTHY), int32(INFECTED)) {
			game.infected.Add(1)
			game.healthy.Add(-1)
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

func tryKillingZombies(game *Game, agent *Agent) {
	for _, offset := range OffsetRings[0] {
		offX := offset[0] + agent.x
		offY := offset[1] + agent.y
		if !isInBounds(offX, offY) {
			continue
		}
		target := game.grid[offX][offY].Load()
		if target != nil {
			targetState := target.getState()
			if targetState == CONTAGIOUS || targetState == ZOMBIE {
				if rand.IntN(100) < killChance {
					reduceCounter(target, game)
					die(target, game)
					return
				}
			}
		}
	}
}

func moveZCOMAgent(grid Grid, agent *Agent) {
	// For now, just moves to healthy agents. Later can have more complex logic
	// e.g. trying to cluster together with other ZCOM
	seekHealthyAgent(grid, agent)
}

func bitePeople(game *Game, agent *Agent) {
	for _, offset := range OffsetRings[0] {
		offX := offset[0] + agent.x
		offY := offset[1] + agent.y

		if !isInBounds(offX, offY) {
			continue
		}
		target := game.grid[offX][offY].Load()
		if target != nil {
			if target.getState() != ZOMBIE { // removed DEAD check as they're being removed anyway
				if rand.IntN(100) < killChance {
					reduceCounter(target, game)
					die(target, game)
					game.deaths.Add(1)
					return
				}
				if rand.IntN(100) < infectionChance {
					reduceCounter(target, game)
					zombify(target)
					game.zombies.Add(1)
					return
				}
			}
		}
	}
}

func zombify(agent *Agent) {
	agent.state.Store(int32(ZOMBIE))
}

func die(agent *Agent, game *Game) {
	agent.state.Store(int32(DEAD))
	game.grid[agent.x][agent.y].Store(nil)
}

func reduceCounter(agent *Agent, game *Game) {
	switch State(agent.state.Load()) {
	case HEALTHY:
		game.healthy.Add(-1)
	case INFECTED:
		game.infected.Add(-1)
	case CONTAGIOUS:
		game.contagious.Add(-1)
	case ZOMBIE:
		game.zombies.Add(-1)
	case IMMUNE:
		game.cured.Add(-1)
	case ZCOM:
		game.zcom.Add(-1)
	default:
		// NOOP
	}
}

func Worker(game *Game, counter *atomic.Int32, total int32) {
	defer game.wg.Done()
	for {
		i := counter.Add(1)
		if i >= total {
			return
		}
		agent := game.agents[i]

		switch State(agent.state.Load()) {
		case HEALTHY:
			runAwayFromContagiousAgent(game.grid, agent)
		case INFECTED:
			moveAgent(game.grid, agent)
			progressInfection(agent, game)
		case CONTAGIOUS:
			spreadInfection(game.grid, agent, game)
			if !cureInfection(agent, game) {
				if agent.iterationsInfected >= timeToDeath {
					zombify(agent)
					game.zombies.Add(1)
					game.contagious.Add(-1)
				} else {
					agent.iterationsInfected++
					seekHealthyAgent(game.grid, agent)
				}
			}
		case ZOMBIE:
			spreadInfection(game.grid, agent, game)
			bitePeople(game, agent)
			if agent.iterationsInfected >= timeToDeath*3 {
				die(agent, game)
				game.deaths.Add(1)
				game.zombies.Add(-1)
			} else {
				seekHealthyAgent(game.grid, agent)
				agent.iterationsInfected++
			}
		case ZCOM:
			tryKillingZombies(game, agent)
			moveZCOMAgent(game.grid, agent)
		case IMMUNE:
			runAwayFromContagiousAgent(game.grid, agent)
		default:
			// Others don't matter
		}
	}
}

func GameIter(game *Game) {
	shuffleRings()

	counter := &atomic.Int32{}
	counter.Store(-1)
	total := int32(len(game.agents))
	game.wg.Add(game.workers)

	for range game.workers {
		go Worker(game, counter, total)
	}

	game.wg.Wait()
	game.iterations++
	if game.infected.Load() == 0 && game.contagious.Load() == 0 && game.zombies.Load() == 0 {
		game.eradicated = true
	}
}
