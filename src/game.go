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
	iterations int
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

	radius := 1.0 * camera.zoom

	// Skip agents outside the visible screen.
	if screenX+radius < 0 ||
		screenX-radius > float64(screenWidth) ||
		screenY+radius < 0 ||
		screenY-radius > float64(screenHeight) {
		return
	}

	agentCol := colours[agent.state]

	vector.FillCircle(screen, float32(screenX), float32(screenY), float32(radius), agentCol, false)
}

func (g *Game) Update() error {
	screenWidth, screenHeight = ebiten.ScreenSize()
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

	camera.zoom = math.Max(0.7, math.Min(13.0, camera.zoom))

	if !g.eradicated {
		GameIter(g)
	}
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

	if g.eradicated {
		str := fmt.Sprintf("The infection has been eradicated!")
		ebitenutil.DebugPrintAt(screen, str, screenWidth/2-100, screenHeight/2)
	}

	stats := fmt.Sprintf(
		"\n\nHealthy: %d\nInfected: %d\nContagious: %d\nCured: %d\nDeaths: %d\nTotal: %d\nIterations: %d",
		g.healthy,
		g.infected,
		g.contagious,
		g.cured,
		g.deaths,
		len(g.agents),
		g.iterations,
	)

	ebitenutil.DebugPrint(screen, stats)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return outsideWidth, outsideHeight
}
