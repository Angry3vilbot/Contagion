package main

import (
	"fmt"
	"image/color"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  int = 1920
	screenHeight int = 1080
)

var healthyCol = color.RGBA{G: 255, A: 255}
var infectedCol = color.RGBA{R: 180, A: 255}
var contagiousCol = color.RGBA{R: 255, A: 255}
var curedCol = color.RGBA{B: 255, A: 255}
var deadCol = color.RGBA{A: 255}
var colours = [5]color.RGBA{healthyCol, infectedCol, contagiousCol, curedCol, deadCol}

type Game struct {
	world      *World
	worldMap   *ebiten.Image
	grid       [gridX][gridY]*Agent
	agents     []*Agent
	deaths     int
	eradicated bool
}

type Camera struct {
	x    float64
	y    float64
	zoom float64
}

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

var camera = &Camera{}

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

	camera.zoom = math.Max(0.02, math.Min(3.0, camera.zoom))

	GameIter(g)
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
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return outsideWidth, outsideHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Contagion")
	game := &Game{}

	mapImg, world, err := NewWorld("./src/maskUk.png", "./src/mapUk.png")
	if err != nil {
		log.Fatal(err)
	}
	game.world = world
	game.worldMap = ebiten.NewImageFromImage(mapImg)
	camera = &Camera{
		x:    float64(game.worldMap.Bounds().Dx()) / 2,
		y:    float64(game.worldMap.Bounds().Dy()) / 2,
		zoom: 0.15,
	}

	InitGrid(&game.grid, &game.agents, game.world)
	InitOffsets()
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
