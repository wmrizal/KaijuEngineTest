package engine

import (
	"fmt"
	"image/color"
	"kaijuengine/game"
	"kaijuengine/input"
	"kaijuengine/rendering"
	"kaijuengine/sound"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	tileWidth  = 64.0
	tileHeight = 32.0
	floorSize  = 12 // wooden floor is floorSize x floorSize tiles
	grassSize  = 60 // grass field is grassSize x grassSize tiles

	// Doors span doorFrom..doorTo along the map edge they sit on.
	doorFrom = 5.0
	doorTo   = 7.0
)

// mapID identifies a playable map.
type mapID int

const (
	mapWood  mapID = iota // starting map, door on the x=floorSize edge
	mapGrass              // grass map, door on the x=0 edge leading back to the wooden map
)

// Engine represents the core game engine
type Engine struct {
	title           string
	width           int
	height          int
	running         bool
	started         bool
	ended           bool
	deltaTime       float64
	targetFPS       int
	renderer        *rendering.Renderer
	inputMgr        *input.Manager
	gameState       *game.GameState
	player          *game.Entity
	movementSound   *sound.Movement
	backgroundMusic *sound.Background
	iso             *rendering.Isometric
	walkPhase       float64
	facing          rendering.Facing
	currentMap      mapID
}

// NewEngine creates a new game engine instance
func NewEngine(title string, width, height int) *Engine {
	e := &Engine{
		title:         title,
		width:         width,
		height:        height,
		running:       false,
		targetFPS:     60,
		renderer:      rendering.NewRenderer(title, width, height),
		inputMgr:      input.NewManager(),
		gameState:     game.NewGameState(),
		movementSound: sound.NewMovement(),
	}
	e.iso = rendering.NewIsometric(tileWidth, tileHeight, float64(width)/2, 110)
	e.player = &game.Entity{
		ID:     1,
		X:      floorSize / 2,
		Y:      floorSize / 2,
		Width:  1,
		Height: 1,
		Active: true,
	}
	e.gameState.AddEntity(e.player)
	e.renderer.SetUpdateFunc(e.update)
	e.renderer.SetDrawFunc(e.draw)
	return e
}

// Run starts the game loop using Ebiten
func (e *Engine) Run() error {
	fmt.Printf("Starting %s (%dx%d) at %d FPS\n", e.title, e.width, e.height, e.targetFPS)

	backgroundMusic, err := sound.NewBackground()
	if err != nil {
		return err
	}
	e.backgroundMusic = backgroundMusic
	e.backgroundMusic.Play()

	e.running = true
	defer func() {
		e.running = false
	}()

	// Run the renderer (which uses Ebiten for the game loop)
	return e.renderer.Run()
}

func (e *Engine) update(deltaTime float64) error {
	e.inputMgr.Update()
	if e.inputMgr.GetQuit() {
		return ebiten.Termination
	}

	if !e.started {
		if e.inputMgr.GetAnyInput() {
			e.started = true
		}
		return nil
	}

	if e.ended {
		return nil
	}

	if e.inputMgr.GetEndRequested() {
		e.ended = true
		return nil
	}

	const movementSpeed = 4.0 // tiles per second

	// Screen-relative input mapped onto isometric world axes.
	ix, iy := e.inputMgr.GetHorizontalAxis(), e.inputMgr.GetVerticalAxis()
	wx, wy := ix+iy, iy-ix
	if length := math.Hypot(wx, wy); length > 0 {
		wx, wy = wx/length, wy/length
	}
	e.player.VelX = wx * movementSpeed
	e.player.VelY = wy * movementSpeed
	e.Update(deltaTime)

	limit := float64(floorSize)
	if e.currentMap == mapGrass {
		limit = grassSize
	}
	e.player.X = math.Max(0.3, math.Min(limit-0.3, e.player.X))
	e.player.Y = math.Max(0.3, math.Min(limit-0.3, e.player.Y))
	e.checkDoors()

	if f, ok := rendering.FacingFromInput(ix, iy); ok {
		e.facing = f
	}
	if ix != 0 || iy != 0 {
		e.walkPhase += deltaTime * 12
	} else {
		e.walkPhase = 0
	}

	surface := sound.SurfaceWood
	if e.currentMap == mapGrass {
		surface = sound.SurfaceGrass
	}
	if err := e.movementSound.Update(ix != 0 || iy != 0, surface); err != nil {
		return err
	}

	return nil
}

// checkDoors moves the player to the connected map when they walk into a door.
func (e *Engine) checkDoors() {
	if e.player.Y < doorFrom || e.player.Y > doorTo {
		return
	}
	switch {
	case e.currentMap == mapWood && e.player.X >= floorSize-0.5:
		e.currentMap = mapGrass
		e.player.X = 1.0
	case e.currentMap == mapGrass && e.player.X <= 0.5:
		e.currentMap = mapWood
		e.player.X = floorSize - 1.0
	}
}

// Update updates game logic
func (e *Engine) Update(deltaTime float64) {
	e.gameState.Update(deltaTime)
}

func (e *Engine) draw(screen *ebiten.Image, frameNum int) {
	screen.Fill(color.RGBA{10, 10, 20, 255})

	if !e.started {
		e.drawStartScreen(screen)
		return
	}

	if e.ended {
		e.drawEndScreen(screen)
		return
	}

	e.updateCamera()
	if e.currentMap == mapGrass {
		e.iso.DrawGrassFloor(screen, grassSize)
		e.iso.DrawDoor(screen, true, 0, doorFrom, doorTo)
	} else {
		e.iso.DrawWoodenFloor(screen, floorSize)
	}
	px, py := e.iso.ToScreen(e.player.X, e.player.Y)
	phase := -1.0
	if e.walkPhase > 0 {
		phase = e.walkPhase
	}
	e.iso.DrawHumanoid(screen, px, py, phase, e.facing)
	if e.currentMap == mapWood {
		e.iso.DrawDoor(screen, true, floorSize, doorFrom, doorTo)
	}

	e.renderer.DrawText(screen, fmt.Sprintf("FPS: %.0f", ebiten.ActualFPS()), 10, 10)
	e.renderer.DrawText(screen, "WASD: move    SPACE: end    ESC: exit", 20, e.height-30)
}

// updateCamera centers the view on the player in the open grass field; the wooden room stays fixed.
func (e *Engine) updateCamera() {
	if e.currentMap != mapGrass {
		e.iso.OriginX, e.iso.OriginY = float64(e.width)/2, 110
		return
	}
	e.iso.OriginX, e.iso.OriginY = 0, 0
	px, py := e.iso.ToScreen(e.player.X, e.player.Y)
	e.iso.OriginX = float64(e.width)/2 - px
	e.iso.OriginY = float64(e.height)/2 + 20 - py
}

// drawStartScreen renders the title screen shown until the player provides input.
func (e *Engine) drawStartScreen(screen *ebiten.Image) {
	title := e.title
	titleX := e.width/2 - len(title)*3
	e.renderer.DrawText(screen, title, titleX, e.height/2-20)

	prompt := "Press any key to start"
	promptX := e.width/2 - len(prompt)*3
	e.renderer.DrawText(screen, prompt, promptX, e.height/2)
}

// drawEndScreen renders the game-over screen shown after the player ends the game.
func (e *Engine) drawEndScreen(screen *ebiten.Image) {
	title := "Game Over"
	titleX := e.width/2 - len(title)*3
	e.renderer.DrawText(screen, title, titleX, e.height/2-20)

	prompt := "Thanks for playing!"
	promptX := e.width/2 - len(prompt)*3
	e.renderer.DrawText(screen, prompt, promptX, e.height/2)
}

// Render renders a frame
func (e *Engine) Render() {
	e.renderer.Clear()
	e.renderer.Present()
}

// GetGameState returns the game state
func (e *Engine) GetGameState() *game.GameState {
	return e.gameState
}
