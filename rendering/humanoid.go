package rendering

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Facing is the screen direction a humanoid is looking toward.
type Facing int

const (
	FacingDown Facing = iota // toward the camera
	FacingUp                 // away from the camera
	FacingLeft
	FacingRight
	FacingDownLeft
	FacingDownRight
	FacingUpLeft
	FacingUpRight
)

// FacingFromInput converts screen-relative input (x right, y down) to the nearest of 8 facings.
// ok is false when there is no input.
func FacingFromInput(ix, iy float64) (f Facing, ok bool) {
	if ix == 0 && iy == 0 {
		return FacingDown, false
	}
	// Sector 0 is right, increasing clockwise on screen (y down).
	sector := (int(math.Round(math.Atan2(iy, ix)/(math.Pi/4))) + 8) % 8
	return [8]Facing{
		FacingRight, FacingDownRight, FacingDown, FacingDownLeft,
		FacingLeft, FacingUpLeft, FacingUp, FacingUpRight,
	}[sector], true
}

// DrawHumanoid draws a simple humanoid figure standing at screen point (x, y) (its feet),
// looking in the given direction. walkPhase animates the limbs; pass a negative value when standing still.
func (iso *Isometric) DrawHumanoid(screen *ebiten.Image, x, y, walkPhase float64, facing Facing) {
	skin := color.RGBA{238, 190, 150, 255}
	shirt := color.RGBA{60, 110, 200, 255}
	pants := color.RGBA{50, 55, 80, 255}
	hair := color.RGBA{60, 38, 24, 255}
	boots := color.RGBA{35, 28, 25, 255}
	eye := color.RGBA{25, 20, 20, 255}

	swing, bob := 0.0, 0.0
	if walkPhase >= 0 {
		swing = math.Sin(walkPhase) * 6
		bob = math.Abs(math.Cos(walkPhase)) * 2
	}

	// Ground shadow.
	fillPoly(screen, color.RGBA{0, 0, 0, 70},
		[2]float64{x - 14, y}, [2]float64{x, y - 6}, [2]float64{x + 14, y}, [2]float64{x, y + 6})

	rect := func(rx, ry, w, h float64, c color.Color) {
		vector.DrawFilledRect(screen, float32(rx), float32(ry), float32(w), float32(h), c, true)
	}
	head := func() {
		vector.DrawFilledCircle(screen, float32(x), float32(y-41-bob), 7, skin, true)
	}

	switch facing {
	case FacingLeft, FacingRight:
		dir := 1.0 // +1 looks right, -1 looks left
		if facing == FacingLeft {
			dir = -1
		}
		// Legs step forward/back along the facing axis.
		rect(x-3+swing*dir, y-16-bob, 6, 14, pants)
		rect(x-3-swing*dir, y-16-bob, 6, 14, pants)
		rect(x-3+swing*dir+dir*1.5, y-3-bob, 7, 3, boots)
		rect(x-3-swing*dir+dir*1.5, y-3-bob, 7, 3, boots)
		// Torso is narrow in profile; the near arm swings opposite the front leg.
		rect(x-4, y-34-bob, 8, 19, shirt)
		rect(x-2-swing*dir*0.8, y-32-bob, 4, 13, skin)
		head()
		// Hair covers the back of the head; a single eye shows on the facing side.
		rect(x-7, y-49-bob, 14, 5, hair)
		rect(x-dir*7-2+1, y-45-bob, 4, 8, hair)
		rect(x+dir*3-1, y-43-bob, 2, 2, eye)
	case FacingDownLeft, FacingDownRight, FacingUpLeft, FacingUpRight:
		dir := 1.0 // +1 turned toward the right of the screen
		if facing == FacingDownLeft || facing == FacingUpLeft {
			dir = -1
		}
		away := facing == FacingUpLeft || facing == FacingUpRight
		// Three-quarter view: narrower body, legs and arms partly overlapping.
		rect(x-5+swing*0.3*dir, y-16-bob, 5, 14, pants)
		rect(x+0-swing*0.3*dir, y-16-bob, 5, 14, pants)
		rect(x-6+swing*0.3*dir, y-3-bob, 6, 3, boots)
		rect(x+0-swing*0.3*dir, y-3-bob, 6, 3, boots)
		rect(x-9, y-32-bob-swing*0.4*dir, 4, 13, skin)
		rect(x+5, y-32-bob+swing*0.4*dir, 4, 13, skin)
		rect(x-5, y-34-bob, 10, 19, shirt)
		head()
		if away {
			vector.DrawFilledCircle(screen, float32(x), float32(y-42-bob), 7, hair, true)
			// A sliver of cheek on the side being turned toward.
			rect(x+dir*5-1, y-43-bob, 2, 4, skin)
		} else {
			rect(x-7, y-49-bob, 14, 5, hair)
			rect(x+dir*5-1, y-43-bob, 2, 2, eye)
			rect(x+dir*1-1, y-43-bob, 2, 2, eye)
		}
	case FacingUp:
		rect(x-6, y-16-bob-swing*0.3, 5, 14+swing*0.3, pants)
		rect(x+1, y-16-bob+swing*0.3, 5, 14-swing*0.3, pants)
		rect(x-7, y-3-bob-swing*0.3, 6, 3, boots)
		rect(x+1, y-3-bob+swing*0.3, 6, 3, boots)
		rect(x-11, y-32-bob+swing*0.4, 4, 13, skin)
		rect(x+7, y-32-bob-swing*0.4, 4, 13, skin)
		rect(x-7, y-34-bob, 14, 19, shirt)
		head()
		// Back of the head is all hair.
		vector.DrawFilledCircle(screen, float32(x), float32(y-42-bob), 7, hair, true)
	default: // FacingDown
		rect(x-6, y-16-bob+swing*0.3, 5, 14-swing*0.3, pants)
		rect(x+1, y-16-bob-swing*0.3, 5, 14+swing*0.3, pants)
		rect(x-7, y-3-bob+swing*0.3, 6, 3, boots)
		rect(x+1, y-3-bob-swing*0.3, 6, 3, boots)
		rect(x-11, y-32-bob-swing*0.4, 4, 13, skin)
		rect(x+7, y-32-bob+swing*0.4, 4, 13, skin)
		rect(x-7, y-34-bob, 14, 19, shirt)
		head()
		rect(x-7, y-49-bob, 14, 5, hair)
		rect(x-4, y-42-bob, 2, 2, eye)
		rect(x+2, y-42-bob, 2, 2, eye)
	}
}
