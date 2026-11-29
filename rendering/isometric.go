package rendering

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Isometric projects world tile coordinates onto the screen using a 2:1 diamond layout.
type Isometric struct {
	TileW, TileH float64
	OriginX      float64
	OriginY      float64
}

// NewIsometric creates a projection with the given tile size and screen origin (world 0,0).
func NewIsometric(tileW, tileH, originX, originY float64) *Isometric {
	return &Isometric{TileW: tileW, TileH: tileH, OriginX: originX, OriginY: originY}
}

// ToScreen converts world tile coordinates to screen pixels.
func (iso *Isometric) ToScreen(wx, wy float64) (float64, float64) {
	return iso.OriginX + (wx-wy)*iso.TileW/2, iso.OriginY + (wx+wy)*iso.TileH/2
}

func fillPoly(screen *ebiten.Image, col color.Color, pts ...[2]float64) {
	var p vector.Path
	p.MoveTo(float32(pts[0][0]), float32(pts[0][1]))
	for _, pt := range pts[1:] {
		p.LineTo(float32(pt[0]), float32(pt[1]))
	}
	p.Close()
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(col)
	vector.FillPath(screen, &p, nil, op)
}

// DrawWoodenFloor draws a size x size floor of wooden planks.
func (iso *Isometric) DrawWoodenFloor(screen *ebiten.Image, size int) {
	woods := []color.RGBA{
		{150, 105, 62, 255},
		{140, 96, 55, 255},
		{160, 114, 70, 255},
		{133, 90, 52, 255},
	}
	seam := color.RGBA{82, 55, 30, 255}
	for sum := 0; sum <= 2*(size-1); sum++ {
		for x := 0; x < size; x++ {
			y := sum - x
			if y < 0 || y >= size {
				continue
			}
			fx, fy := float64(x), float64(y)
			top := [2]float64{}
			top[0], top[1] = iso.ToScreen(fx, fy)
			right := [2]float64{}
			right[0], right[1] = iso.ToScreen(fx+1, fy)
			bottom := [2]float64{}
			bottom[0], bottom[1] = iso.ToScreen(fx+1, fy+1)
			left := [2]float64{}
			left[0], left[1] = iso.ToScreen(fx, fy+1)
			fillPoly(screen, woods[(x*7+y*3)%len(woods)], top, right, bottom, left)

			// Plank seams run along one axis, with a few grain lines per tile.
			for i := 0; i < 3; i++ {
				t := float64(i) / 3
				ax, ay := iso.ToScreen(fx, fy+t)
				bx, by := iso.ToScreen(fx+1, fy+t)
				c := seam
				if i > 0 {
					c = color.RGBA{118, 80, 46, 255}
				}
				vector.StrokeLine(screen, float32(ax), float32(ay), float32(bx), float32(by), 1, c, true)
			}
		}
	}
	// Board edge.
	ox, oy := iso.ToScreen(0, 0)
	rx, ry := iso.ToScreen(float64(size), 0)
	bx, by := iso.ToScreen(float64(size), float64(size))
	lx, ly := iso.ToScreen(0, float64(size))
	edge := color.RGBA{60, 40, 22, 255}
	for _, l := range [][4]float64{{ox, oy, rx, ry}, {rx, ry, bx, by}, {bx, by, lx, ly}, {lx, ly, ox, oy}} {
		vector.StrokeLine(screen, float32(l[0]), float32(l[1]), float32(l[2]), float32(l[3]), 2, edge, true)
	}
}

// DrawHumanoid draws a simple humanoid figure standing at screen point (x, y) (its feet).
// walkPhase animates the limbs; pass a negative value when standing still.
func (iso *Isometric) DrawHumanoid(screen *ebiten.Image, x, y, walkPhase float64) {
	skin := color.RGBA{238, 190, 150, 255}
	shirt := color.RGBA{60, 110, 200, 255}
	pants := color.RGBA{50, 55, 80, 255}
	hair := color.RGBA{60, 38, 24, 255}
	boots := color.RGBA{35, 28, 25, 255}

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

	// Legs and boots.
	rect(x-6, y-16-bob+swing*0.3, 5, 14-swing*0.3, pants)
	rect(x+1, y-16-bob-swing*0.3, 5, 14+swing*0.3, pants)
	rect(x-7, y-3-bob+swing*0.3, 6, 3, boots)
	rect(x+1, y-3-bob-swing*0.3, 6, 3, boots)

	// Arms swing opposite to the legs.
	rect(x-11, y-32-bob-swing*0.4, 4, 13, skin)
	rect(x+7, y-32-bob+swing*0.4, 4, 13, skin)

	// Torso, head and hair.
	rect(x-7, y-34-bob, 14, 19, shirt)
	vector.DrawFilledCircle(screen, float32(x), float32(y-41-bob), 7, skin, true)
	rect(x-7, y-49-bob, 14, 5, hair)
}
