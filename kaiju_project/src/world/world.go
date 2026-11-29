// Package world holds the engine-independent game rules: movement, map
// bounds, doors and facing. It deliberately imports nothing from Kaiju so it
// can be unit tested without CGO/Vulkan.
package world

import "math"

const (
	FloorSize     = 12 // wooden floor is FloorSize x FloorSize tiles
	GrassSize     = 60 // grass field is GrassSize x GrassSize tiles
	DoorFrom      = 5.0
	DoorTo        = 7.0
	MovementSpeed = 4.0 // tiles per second
	edgeMargin    = 0.3
)

// MapID identifies a playable map.
type MapID int

const (
	MapWood  MapID = iota // starting map, door on the x=FloorSize edge
	MapGrass              // grass map, door on the x=0 edge back to wood
)

// Facing is the screen direction the player is looking toward.
type Facing int

const (
	FacingDown Facing = iota
	FacingUp
	FacingLeft
	FacingRight
	FacingDownLeft
	FacingDownRight
	FacingUpLeft
	FacingUpRight
)

var screenDir = map[Facing][2]float64{
	FacingRight: {1, 0}, FacingDownRight: {1, 1}, FacingDown: {0, 1}, FacingDownLeft: {-1, 1},
	FacingLeft: {-1, 0}, FacingUpLeft: {-1, -1}, FacingUp: {0, -1}, FacingUpRight: {1, -1},
}

// FacingFromInput converts screen-relative input (x right, y down) to the
// nearest of 8 facings. ok is false when there is no input.
func FacingFromInput(ix, iy float64) (f Facing, ok bool) {
	if ix == 0 && iy == 0 {
		return FacingDown, false
	}
	sector := (int(math.Round(math.Atan2(iy, ix)/(math.Pi/4))) + 8) % 8
	return [8]Facing{
		FacingRight, FacingDownRight, FacingDown, FacingDownLeft,
		FacingLeft, FacingUpLeft, FacingUp, FacingUpRight,
	}[sector], true
}

// Yaw returns the Kaiju Y-rotation in degrees that turns a model facing +Z
// toward this facing on the isometric ground plane.
func (f Facing) Yaw() float64 {
	d := screenDir[f]
	wx, wy := ScreenToWorld(d[0], d[1])
	return math.Atan2(wx, wy) * 180 / math.Pi
}

// ScreenToWorld maps screen-relative input onto isometric world axes and
// normalises it.
func ScreenToWorld(ix, iy float64) (wx, wy float64) {
	wx, wy = ix+iy, iy-ix
	if l := math.Hypot(wx, wy); l > 0 {
		wx, wy = wx/l, wy/l
	}
	return
}

// Player is the walking character.
type Player struct {
	X, Y      float64
	Map       MapID
	Facing    Facing
	WalkPhase float64
	Moving    bool
}

func NewPlayer() Player {
	return Player{X: FloorSize / 2, Y: FloorSize / 2}
}

// Limit is the playable extent of the current map.
func (p *Player) Limit() float64 {
	if p.Map == MapGrass {
		return GrassSize
	}
	return FloorSize
}

// Step advances the player by dt seconds with the given screen-relative input.
// It reports whether the player passed through a door into another map.
func (p *Player) Step(ix, iy, dt float64) (mapChanged bool) {
	wx, wy := ScreenToWorld(ix, iy)
	p.X += wx * MovementSpeed * dt
	p.Y += wy * MovementSpeed * dt

	limit := p.Limit()
	p.X = math.Max(edgeMargin, math.Min(limit-edgeMargin, p.X))
	p.Y = math.Max(edgeMargin, math.Min(limit-edgeMargin, p.Y))
	mapChanged = p.checkDoors()

	if f, ok := FacingFromInput(ix, iy); ok {
		p.Facing = f
	}
	p.Moving = ix != 0 || iy != 0
	if p.Moving {
		p.WalkPhase += dt * 12
	} else {
		p.WalkPhase = 0
	}
	return mapChanged
}

func (p *Player) checkDoors() bool {
	if p.Y < DoorFrom || p.Y > DoorTo {
		return false
	}
	switch {
	case p.Map == MapWood && p.X >= FloorSize-0.5:
		p.Map, p.X = MapGrass, 1.0
		return true
	case p.Map == MapGrass && p.X <= 0.5:
		p.Map, p.X = MapWood, FloorSize-1.0
		return true
	}
	return false
}
