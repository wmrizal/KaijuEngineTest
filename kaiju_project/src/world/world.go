// Package world holds the engine-independent game rules: movement, map
// bounds, doors and facing. It deliberately imports nothing from Kaiju so it
// can be unit tested without CGO/Vulkan.
package world

import (
	"math"
	"math/rand"
)

const (
	FloorSize         = 12 // wooden floor is FloorSize x FloorSize tiles
	GrassSize         = 60 // grass field is GrassSize x GrassSize tiles
	DoorFrom          = 5.0
	DoorTo            = 7.0
	MovementSpeed     = 4.0 // tiles per second
	RunSpeed          = 7.0 // tiles per second
	MaxStamina        = 100.0
	StaminaDrain      = 30.0 // per second while running
	StaminaRecover    = 8.0  // per second while not running
	StaminaMinToRun   = 15.0 // required to restart running after exhaustion
	NPCSpeed          = 1.0  // tiles per second
	NPCPushSpeed      = 0.75
	NPCWaitMin        = 2.0 // minimum seconds to wait after reaching the player
	NPCWaitMax        = 5.0 // maximum seconds to wait after reaching the player
	CharacterDistance = 0.7
	JumpSpeed         = 6.0  // initial upward speed, tiles per second
	Gravity           = 18.0 // tiles per second squared
	edgeMargin        = 0.3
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

// Human contains the shared movement and animation state for humanoid characters.
type Human struct {
	X, Y      float64
	Yaw       float64 // Y-rotation in degrees of the last movement direction
	WalkPhase float64
	Moving    bool
}

func (h *Human) updateWalkAnimation(moving bool, dt, speed float64) {
	h.Moving = moving
	if moving {
		h.WalkPhase += dt * 12 * speed / MovementSpeed
	} else {
		h.WalkPhase = 0
	}
}

// Player is the walking character.
type Player struct {
	Human
	Map       MapID
	Facing    Facing
	Running   bool
	Stamina   float64
	exhausted bool
	Height    float64 // vertical offset above the ground
	VelY      float64
}

// Grounded reports whether the player is standing on the ground.
func (p *Player) Grounded() bool { return p.Height <= 0 && p.VelY <= 0 }

// Jump launches the player upward if standing on the ground.
func (p *Player) Jump() {
	if p.Grounded() {
		p.VelY = JumpSpeed
	}
}

// updateJump integrates vertical motion under gravity.
func (p *Player) updateJump(dt float64) {
	if p.Grounded() {
		p.Height, p.VelY = 0, 0
		return
	}
	p.VelY -= Gravity * dt
	p.Height += p.VelY * dt
	if p.Height <= 0 {
		p.Height, p.VelY = 0, 0
	}
}

func NewPlayer() Player {
	return Player{
		Human:   Human{X: FloorSize / 2, Y: FloorSize / 2, Yaw: FacingDown.Yaw()},
		Stamina: MaxStamina,
	}
}

// updateStamina drains stamina while running and slowly recovers it otherwise.
// After running out, running is locked until StaminaMinToRun is recovered.
func (p *Player) updateStamina(wantRun, moving bool, dt float64) {
	if p.exhausted && p.Stamina >= StaminaMinToRun {
		p.exhausted = false
	}
	p.Running = wantRun && moving && !p.exhausted && p.Stamina > 0
	if p.Running {
		p.Stamina -= StaminaDrain * dt
		if p.Stamina <= 0 {
			p.Stamina, p.exhausted = 0, true
		}
	} else {
		p.Stamina = math.Min(MaxStamina, p.Stamina+StaminaRecover*dt)
	}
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
	return p.StepWithNPC(ix, iy, dt, nil)
}

// StepWithNPC advances the player and allows slowly pushing the wooden-map NPC.
func (p *Player) StepWithNPC(ix, iy, dt float64, npc *NPC) (mapChanged bool) {
	return p.StepRun(ix, iy, dt, false, npc)
}

// StepRun is StepWithNPC with optional running, which consumes stamina.
func (p *Player) StepRun(ix, iy, dt float64, run bool, npc *NPC) (mapChanged bool) {
	wx, wy := ScreenToWorld(ix, iy)
	if f, ok := FacingFromInput(ix, iy); ok {
		p.Facing = f
	}
	return p.StepRunWorld(wx, wy, dt, run, npc)
}

// StepRunWorld is StepRun with a movement direction given directly on the
// world ground plane (x, z), so a rotating camera can drive the player.
func (p *Player) StepRunWorld(wx, wy, dt float64, run bool, npc *NPC) (mapChanged bool) {
	moving := wx != 0 || wy != 0
	if l := math.Hypot(wx, wy); l > 0 {
		wx, wy = wx/l, wy/l
	}
	p.updateStamina(run, moving, dt)
	p.updateJump(dt)
	speed := MovementSpeed
	if p.Running {
		speed = RunSpeed
	}
	limit := p.Limit()
	dx := math.Max(edgeMargin, math.Min(limit-edgeMargin, p.X+wx*speed*dt)) - p.X
	dy := math.Max(edgeMargin, math.Min(limit-edgeMargin, p.Y+wy*speed*dt)) - p.Y
	if npc != nil && p.Map == MapWood {
		t := npcCollisionFraction(p.X, p.Y, dx, dy, npc.X, npc.Y)
		if t < 1 {
			distance := math.Hypot(dx, dy)
			pushTime := math.Max(0, dt-distance*t/speed)
			pushDistance := math.Min(distance*(1-t), NPCPushSpeed*pushTime)
			pushX, pushY := dx/distance*pushDistance, dy/distance*pushDistance
			playerX, playerY := p.X+dx*t, p.Y+dy*t
			pushX = math.Max(edgeMargin-math.Min(playerX, npc.X), math.Min(FloorSize-edgeMargin-math.Max(playerX, npc.X), pushX))
			pushY = math.Max(edgeMargin-math.Min(playerY, npc.Y), math.Min(FloorSize-edgeMargin-math.Max(playerY, npc.Y), pushY))
			npc.X += pushX
			npc.Y += pushY
			dx, dy = dx*t+pushX, dy*t+pushY
		}
	}
	p.X += dx
	p.Y += dy

	mapChanged = p.checkDoors()
	if mapChanged && p.Map == MapWood && npc != nil &&
		math.Hypot(p.X-npc.X, p.Y-npc.Y) < CharacterDistance {
		*npc = NewNPC()
	}

	if moving {
		p.Yaw = math.Atan2(wx, wy) * 180 / math.Pi
	}
	p.updateWalkAnimation(moving, dt, speed)
	return mapChanged
}

// NPC remains on the wooden map and follows the player without overlapping.
type NPC struct {
	Human
	waitTimer float64
}

func NewNPC() NPC {
	return NPC{Human: Human{X: 3, Y: 3}}
}

func (n *NPC) Step(p Player, dt float64) {
	if p.Map != MapWood || dt <= 0 {
		return
	}
	if n.waitTimer > 0 {
		if dt < n.waitTimer {
			n.waitTimer -= dt
			n.updateWalkAnimation(false, dt, NPCSpeed)
			return
		}
		dt -= n.waitTimer
		n.waitTimer = 0
	}
	dx, dy := p.X-n.X, p.Y-n.Y
	distance := math.Hypot(dx, dy)
	if distance <= CharacterDistance {
		n.waitTimer = NPCWaitMin + rand.Float64()*(NPCWaitMax-NPCWaitMin)
		n.updateWalkAnimation(false, dt, NPCSpeed)
		return
	}
	n.Yaw = math.Atan2(dx, dy) * 180 / math.Pi
	distanceToStop := math.Max(0, distance-CharacterDistance)
	move := math.Min(NPCSpeed*dt, distanceToStop)
	n.X += dx / distance * move
	n.Y += dy / distance * move
	n.updateWalkAnimation(move > 0, dt, NPCSpeed)
	if move >= distanceToStop {
		n.waitTimer = NPCWaitMin + rand.Float64()*(NPCWaitMax-NPCWaitMin)
	}
}

// npcCollisionFraction sweeps the player against the NPC to prevent tunneling.
func npcCollisionFraction(x, y, dx, dy, nx, ny float64) float64 {
	ox, oy := x-nx, y-ny
	a := dx*dx + dy*dy
	b := ox*dx + oy*dy
	c := ox*ox + oy*oy - CharacterDistance*CharacterDistance
	if a == 0 || b >= 0 {
		return 1
	}
	discriminant := b*b - a*c
	if discriminant < 0 {
		return 1
	}
	t := (-b - math.Sqrt(discriminant)) / a
	if t > 1 {
		return 1
	}
	return math.Max(0, t)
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
