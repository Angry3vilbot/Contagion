package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Game struct {
	world    *World
	worldMap *ebiten.Image
	grid     Grid
	agents   []*Agent
	// Agent Counters
	counts     []atomic.Int32
	iterations int
	// Simulation Status
	started    bool
	eradicated bool
	isNecroa   bool
	// Multithreading
	workers int
	wg      sync.WaitGroup
}

type Camera struct {
	x    float64
	y    float64
	zoom float64
}

type MapOption struct {
	preview     *ebiten.Image
	bounds      image.Rectangle
	mapName     string
	maskName    string
	densityName string
}

// NewMapOption Filenames must end with _map.png, _prev.png, etc.
func NewMapOption(name string) *MapOption {
	prev := ImportImage("./img/" + name + "_prev.png")
	return &MapOption{
		preview:     ebiten.NewImageFromImage(prev),
		bounds:      image.Rectangle{},
		mapName:     name + "_map.png",
		maskName:    name + "_mask.png",
		densityName: name + "_density_mask.png",
	}
}

type Menu struct {
	options []MapOption
}

var healthyCol = color.RGBA{G: 255, A: 255}
var infectedCol = color.RGBA{R: 255, G: 165, A: 255}
var contagiousCol = color.RGBA{R: 255, A: 255}
var curedCol = color.RGBA{B: 255, A: 255}
var zombieCol = color.RGBA{R: 182, G: 6, B: 186, A: 255}
var zcomCol = color.RGBA{B: 255, G: 255, A: 255}
var deadCol = color.RGBA{A: 255}
var colours = [7]color.RGBA{healthyCol, infectedCol, contagiousCol, curedCol, zombieCol, zcomCol, deadCol}

var camera = &Camera{}
var SelectionMenu = &Menu{}
var NecroaToggleOn = ebiten.NewImageFromImage(ImportImage("./img/Necroa_Virus_128_ON.png"))
var NecroaToggleOff = ebiten.NewImageFromImage(ImportImage("./img/Necroa_Virus_128.png"))
var NecroaToggle = false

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
	screenX := (float64(agent.x-world.Padding)-camera.x)*camera.zoom + float64(screenWidth)/2
	screenY := (float64(agent.y-world.Padding)-camera.y)*camera.zoom + float64(screenHeight)/2

	radius := 1.0 * camera.zoom

	// Skip agents outside the visible screen.
	if screenX+radius < 0 ||
		screenX-radius > float64(screenWidth) ||
		screenY+radius < 0 ||
		screenY-radius > float64(screenHeight) {
		return
	}

	agentCol := colours[agent.state.Load()]

	vector.FillCircle(screen, float32(screenX), float32(screenY), float32(radius), agentCol, false)
}

func StartGame(g *Game, option MapOption, maxGoRoutines int, seeded bool) {
	mapImg, world := NewWorld(
		"./img/"+option.maskName,
		"./img/"+option.mapName,
		"./img/"+option.densityName,
	)
	g.world = world
	g.worldMap = ebiten.NewImageFromImage(mapImg)

	camera = &Camera{
		x:    float64(g.worldMap.Bounds().Dx()) / 2,
		y:    float64(g.worldMap.Bounds().Dy()) / 2,
		zoom: 0.8,
	}

	g.grid = InitGrid(g, seeded)
	InitOffsets()
	g.workers = maxGoRoutines
	g.started = true
}

func UpdateMenu(g *Game) {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		mouseX, mouseY := ebiten.CursorPosition()
		// Check for collision between the cursor and an option's bounds
		for _, option := range SelectionMenu.options {
			if (image.Point{X: mouseX, Y: mouseY}).In(option.bounds) {
				// Default workers is CPU thread count - 1, leaving 1 thread for rendering
				StartGame(g, option, max(1, runtime.NumCPU()-1), false)
				return
			}
		}
		// Check for collision between the cursor and the necroa virus mode toggle
		x0 := screenWidth/2 - 64
		y0 := screenHeight - screenHeight/8
		x1 := screenWidth/2 + 64
		y1 := screenHeight - screenHeight/8 + 72
		if (image.Point{X: mouseX, Y: mouseY}).In(image.Rect(x0, y0, x1, y1)) {
			// Toggle the necroa virus mode
			g.isNecroa = !g.isNecroa
			// Toggle the state of the image
			NecroaToggle = !NecroaToggle
		}
	}
}

func UpdateGame(g *Game) {
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		mx, my := ebiten.CursorPosition()
		if (image.Point{X: mx, Y: my}).In(backButtonRect()) {
			g.ReturnToMenu()
			return
		}
	}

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

	camera.Clamp(g)

	if !g.eradicated {
		GameIter(g)
	}
}

func DrawMenu(screen *ebiten.Image) {
	// DebugPrint's font is 6x16 pixels
	textW := 6 * 12
	ebitenutil.DebugPrintAt(screen, "Select a Map", screenWidth/2-textW/2,
		screenHeight/2-screenHeight/5)

	// Dimensions of each option
	optionWidth := screenWidth * 35 / 100
	optionHeight := screenHeight / 2
	// Gap between the options
	gap := screenWidth * 5 / 100
	// Width of the imaginary rectangle holding all the options side by side
	totalWidth := len(SelectionMenu.options)*optionWidth +
		(len(SelectionMenu.options)-1)*gap
	// The starting X and Y coordinates of the first option
	startX := (screenWidth - totalWidth) / 2
	startY := (screenHeight - optionHeight) / 2

	for i, option := range SelectionMenu.options {
		// Move the X coordinate by option width * gap for every option after the first
		x := startX + i*(optionWidth+gap)
		// Store the bounds in the struct
		SelectionMenu.options[i].bounds = image.Rect(
			x,
			startY,
			x+optionWidth,
			startY+optionHeight,
		)

		// Fit the image inside the bounds
		imgW := float64(option.preview.Bounds().Dx())
		imgH := float64(option.preview.Bounds().Dy())

		scale := math.Min(
			float64(option.bounds.Dx())/imgW,
			float64(option.bounds.Dy())/imgH,
		)

		imgX := float64(option.bounds.Min.X) + (float64(option.bounds.Dx())-imgW*scale)/2
		imgY := float64(option.bounds.Min.Y) + (float64(option.bounds.Dy())-imgH*scale)/2

		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(imgX, imgY)

		screen.DrawImage(option.preview, op)
	}
	// Draw the Necroa Virus Mode toggle
	op := &ebiten.DrawImageOptions{}
	posX := float64(screenWidth)/2 - 64
	posY := float64(screenHeight) - float64(screenHeight)/8
	op.GeoM.Translate(posX, posY)
	if NecroaToggle {
		screen.DrawImage(NecroaToggleOn, op)
	} else {
		screen.DrawImage(NecroaToggleOff, op)
	}
}

func DrawGame(g *Game, screen *ebiten.Image) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM = camera.GetMatrix()

	screen.DrawImage(g.worldMap, op)
	for _, agent := range g.agents {
		DrawAgent(agent, screen)
	}

	r := backButtonRect()
	vector.FillRect(screen,
		float32(r.Min.X), float32(r.Min.Y),
		float32(r.Dx()), float32(r.Dy()),
		color.RGBA{R: 40, G: 40, B: 40, A: 220}, false)
	vector.StrokeRect(screen,
		float32(r.Min.X), float32(r.Min.Y),
		float32(r.Dx()), float32(r.Dy()),
		1, color.White, false)
	ebitenutil.DebugPrintAt(screen, "< Menu", r.Min.X+14, r.Min.Y+4)

	perf := fmt.Sprintf("TPS: %0.2f\nFPS: %0.2f", ebiten.ActualTPS(), ebiten.ActualFPS())
	ebitenutil.DebugPrint(screen, perf)

	if g.eradicated {
		str := "The infection has been eradicated!"
		ebitenutil.DebugPrintAt(screen, str, screenWidth/2-100, screenHeight/2)
	}

	if g.isNecroa {
		stats := fmt.Sprintf(
			"\n\nHealthy: %d\nInfected: %d\nContagious: %d\nCured: %d\nZombie: %d\nZCOM: %d\nDeaths: %d\nTotal: %d\nIterations: %d",
			g.counts[HEALTHY].Load(),
			g.counts[INFECTED].Load(),
			g.counts[CONTAGIOUS].Load(),
			g.counts[IMMUNE].Load(),
			g.counts[ZOMBIE].Load(),
			g.counts[ZCOM].Load(),
			g.counts[DEAD].Load(),
			len(g.agents),
			g.iterations,
		)
		ebitenutil.DebugPrint(screen, stats)
		return
	}
	stats := fmt.Sprintf(
		"\n\nHealthy: %d\nInfected: %d\nContagious: %d\nCured: %d\nDeaths: %d\nTotal: %d\nIterations: %d",
		g.counts[HEALTHY].Load(),
		g.counts[INFECTED].Load(),
		g.counts[CONTAGIOUS].Load(),
		g.counts[IMMUNE].Load(),
		g.counts[DEAD].Load(),
		len(g.agents),
		g.iterations,
	)
	ebitenutil.DebugPrint(screen, stats)
}

func (g *Game) Update() error {
	screenWidth, screenHeight = ebiten.ScreenSize()

	if g.started {
		UpdateGame(g)
	} else {
		UpdateMenu(g)
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	if g.started {
		DrawGame(g, screen)
	} else {
		DrawMenu(screen)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return outsideWidth, outsideHeight
}

func backButtonRect() image.Rectangle {
	const (
		backBtnW   = 80
		backBtnH   = 24
		backBtnPad = 10
	)
	x0 := screenWidth - backBtnW - backBtnPad
	y0 := backBtnPad
	return image.Rect(x0, y0, x0+backBtnW, y0+backBtnH)
}

func (g *Game) ReturnToMenu() {
	g.started = false
	g.eradicated = false
	g.iterations = 0
	g.world = nil
	g.worldMap = nil
	g.agents = nil

	for i := range g.counts {
		g.counts[i].Store(0)
	}
}

func (camera *Camera) Clamp(g *Game) {
	b := g.worldMap.Bounds()
	mapW, mapH := float64(b.Dx()), float64(b.Dy())

	camera.zoom = math.Max(math.Min(float64(screenWidth)/mapW, float64(screenHeight)/mapH), math.Min(13.0, camera.zoom))

	halfViewW := float64(screenWidth) / (2 * camera.zoom)
	halfViewH := float64(screenHeight) / (2 * camera.zoom)

	if mapW <= halfViewW*2 {
		camera.x = mapW / 2
	} else {
		camera.x = math.Max(halfViewW, math.Min(mapW-halfViewW, camera.x))
	}

	if mapH <= halfViewH*2 {
		camera.y = mapH / 2
	} else {
		camera.y = math.Max(halfViewH, math.Min(mapH-halfViewH, camera.y))
	}
}
