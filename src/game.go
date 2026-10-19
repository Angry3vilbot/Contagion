package main

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Game struct {
	world      *World
	worldMap   *ebiten.Image
	grid       Grid
	agents     []*Agent
	healthy    int
	infected   int
	contagious int
	cured      int
	deaths     int
	eradicated bool
}

type Camera struct {
	x    float64
	y    float64
	zoom float64
}

var healthyCol = color.RGBA{G: 255, A: 255}
var infectedCol = color.RGBA{R: 180, A: 255}
var contagiousCol = color.RGBA{R: 255, A: 255}
var curedCol = color.RGBA{B: 255, A: 255}
var deadCol = color.RGBA{A: 255}
var colours = [5]color.RGBA{healthyCol, infectedCol, contagiousCol, curedCol, deadCol}

var camera = &Camera{}

var iterate = true // slowdown

func (camera *Camera) GetMatrix() ebiten.GeoM {
	matrix := ebiten.GeoM{}

	// Move the camera's world center to the origin.
	matrix.Translate(-camera.x, -camera.y)
	// Apply zoom.
	matrix.Scale(camera.zoom, camera.zoom)
	// Move the origin to the center of the screen.
	matrix.Translate(float64(screenWidth/2), float64(screenHeight/2))

	return matrix
}

func DrawAgent(agent *Agent, screen *ebiten.Image) {
	screenX := (float64(agent.x)-camera.x)*camera.zoom + float64(screenWidth)/2
	screenY := (float64(agent.y)-camera.y)*camera.zoom + float64(screenHeight)/2

	radius := float32(1.0 * camera.zoom)

	agentCol := colours[agent.state-1]

	vector.FillCircle(screen, float32(screenX), float32(screenY), radius, agentCol, false)
}

func (g *Game) Update() error {
	moveSpeed := 8.0 / camera.zoom

	if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
		camera.x -= moveSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
		camera.x += moveSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
		camera.y -= moveSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
		camera.y += moveSpeed
	}

	if ebiten.IsKeyPressed(ebiten.KeyEqual) {
		camera.zoom *= 1.02
	}
	if ebiten.IsKeyPressed(ebiten.KeyMinus) {
		camera.zoom /= 1.02
	}

	camera.zoom = math.Max(0.7, math.Min(3.0, camera.zoom))

	//iterate = !iterate
	if iterate {
		GameIter(g)
	}
	//GameIter(g)
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM = camera.GetMatrix()

	screen.DrawImage(g.worldMap, op)
	for _, agent := range g.agents {
		DrawAgent(agent, screen)
	}

	perf := fmt.Sprintf("TPS: %0.2f\nFPS: %0.2f", ebiten.ActualTPS(), ebiten.ActualFPS())
	ebitenutil.DebugPrint(screen, perf)

	stats := fmt.Sprintf(
		"\n\nHealthy: %d\nInfected: %d\nContagious: %d\nCured: %d\nDeaths: %d",
		g.healthy,
		g.infected,
		g.contagious,
		g.cured,
		g.deaths,
	)

	ebitenutil.DebugPrint(screen, stats)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return outsideWidth, outsideHeight
}
