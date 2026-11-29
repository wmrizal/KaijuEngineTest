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

	grassChunks map[[2]int]*grassChunk
	grassSize   int
}

// grassChunk is a cached texture of a chunkTiles x chunkTiles block of grass.
type grassChunk struct {
	img        *ebiten.Image
	offX, offY float64 // chunk-local origin used when it was rendered
}

const (
	chunkTiles = 8
	chunkPad   = 10.0
)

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
	grain := color.RGBA{118, 80, 46, 255}
	iso.drawFloor(screen, size, woods, color.RGBA{60, 40, 22, 255}, func(fx, fy float64, _, _ int) {
		// Plank seams run along one axis, with a few grain lines per tile.
		for i := 0; i < 3; i++ {
			t := float64(i) / 3
			ax, ay := iso.ToScreen(fx, fy+t)
			bx, by := iso.ToScreen(fx+1, fy+t)
			c := seam
			if i > 0 {
				c = grain
			}
			vector.StrokeLine(screen, float32(ax), float32(ay), float32(bx), float32(by), 1, c, true)
		}
	})
}

// DrawGrassFloor draws a size x size grass floor. The floor is split into chunks that are rendered
// lazily and cached; only chunks intersecting the screen are drawn.
func (iso *Isometric) DrawGrassFloor(screen *ebiten.Image, size int) {
	if iso.grassChunks == nil || iso.grassSize != size {
		iso.grassChunks = map[[2]int]*grassChunk{}
		iso.grassSize = size
	}
	sb := screen.Bounds()
	sw, sh := float64(sb.Dx()), float64(sb.Dy())
	n := (size + chunkTiles - 1) / chunkTiles
	cw := chunkTiles*iso.TileW + 2*chunkPad
	ch := chunkTiles*iso.TileH + 2*chunkPad
	for sum := 0; sum <= 2*(n-1); sum++ {
		for cx := 0; cx < n; cx++ {
			cy := sum - cx
			if cy < 0 || cy >= n {
				continue
			}
			x0, y0 := cx*chunkTiles, cy*chunkTiles
			// Screen-space top-left of this chunk's image.
			ox := iso.OriginX + float64(x0-y0-chunkTiles)*iso.TileW/2 - chunkPad
			oy := iso.OriginY + float64(x0+y0)*iso.TileH/2 - chunkPad
			if ox > sw || oy > sh || ox+cw < 0 || oy+ch < 0 {
				continue
			}
			key := [2]int{cx, cy}
			c := iso.grassChunks[key]
			if c == nil {
				c = iso.renderGrassChunk(x0, y0, size)
				iso.grassChunks[key] = c
			}
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(ox, oy)
			screen.DrawImage(c.img, op)
		}
	}
	iso.strokeBoardEdge(screen, size, color.RGBA{40, 82, 34, 255})
}

func (iso *Isometric) renderGrassChunk(x0, y0, size int) *grassChunk {
	w := int(chunkTiles*iso.TileW + 2*chunkPad)
	h := int(chunkTiles*iso.TileH + 2*chunkPad)
	img := ebiten.NewImage(w, h)
	offX := float64(chunkTiles)*iso.TileW/2 + chunkPad - float64(x0-y0)*iso.TileW/2
	offY := chunkPad - float64(x0+y0)*iso.TileH/2
	local := NewIsometric(iso.TileW, iso.TileH, offX, offY)
	local.renderGrass(img, x0, y0, min(x0+chunkTiles, size), min(y0+chunkTiles, size))
	return &grassChunk{img: img, offX: offX, offY: offY}
}
func (iso *Isometric) renderGrass(screen *ebiten.Image, x0, y0, x1, y1 int) {
	greens := []color.RGBA{
		{88, 158, 70, 255},
		{80, 148, 64, 255},
		{96, 168, 76, 255},
		{74, 140, 60, 255},
	}
	blades := []color.RGBA{
		{54, 112, 44, 255},
		{70, 134, 54, 255},
		{120, 188, 84, 255},
		{138, 204, 96, 255},
		{104, 172, 72, 255},
	}
	iso.drawTiles(screen, x0, y0, x1, y1, greens, func(fx, fy float64, x, y int) {
		// Deterministic per-tile pseudo-random so the texture is stable.
		seed := uint32(x*73856093) ^ uint32(y*19349663) ^ 0x9e3779b9
		rnd := func() float64 {
			seed = seed*1664525 + 1013904223
			return float64(seed>>8) / float64(1<<24)
		}
		// Soft darker/lighter patches.
		for i := 0; i < 3; i++ {
			cx, cy := iso.ToScreen(fx+0.15+rnd()*0.7, fy+0.15+rnd()*0.7)
			c := color.RGBA{60, 120, 50, 60}
			if i == 0 {
				c = color.RGBA{130, 195, 90, 50}
			}
			vector.DrawFilledCircle(screen, float32(cx), float32(cy), float32(3+rnd()*4), c, true)
		}
		// Blades of grass.
		for i := 0; i < 22; i++ {
			bx, by := iso.ToScreen(fx+0.06+rnd()*0.88, fy+0.06+rnd()*0.88)
			hgt := 3 + rnd()*4
			lean := (rnd() - 0.5) * 3
			c := blades[int(rnd()*float64(len(blades)))%len(blades)]
			vector.StrokeLine(screen, float32(bx), float32(by), float32(bx+lean), float32(by-hgt), 1, c, true)
		}
		// Occasional tiny flowers.
		if rnd() < 0.12 {
			fx2, fy2 := iso.ToScreen(fx+0.2+rnd()*0.6, fy+0.2+rnd()*0.6)
			vector.DrawFilledCircle(screen, float32(fx2), float32(fy2-2), 1.5, color.RGBA{250, 240, 120, 255}, true)
		}
	})
}

// DrawDoor draws a door standing on the map edge. axisX selects the edge at x=pos (running along y);
// otherwise the edge is at y=pos (running along x). from..to is the door span along the edge.
func (iso *Isometric) DrawDoor(screen *ebiten.Image, axisX bool, pos, from, to float64) {
	pt := func(t float64) (float64, float64) {
		if axisX {
			return iso.ToScreen(pos, t)
		}
		return iso.ToScreen(t, pos)
	}
	ax, ay := pt(from)
	bx, by := pt(to)
	const h = 56.0
	frame := color.RGBA{70, 45, 25, 255}
	fillPoly(screen, frame, [2]float64{ax - 4, ay}, [2]float64{ax - 4, ay - h - 4}, [2]float64{bx + 4, by - h - 4}, [2]float64{bx + 4, by})
	fillPoly(screen, color.RGBA{110, 70, 35, 255}, [2]float64{ax, ay}, [2]float64{ax, ay - h}, [2]float64{bx, by - h}, [2]float64{bx, by})
	mx, my := (ax+bx)/2, (ay+by)/2
	vector.DrawFilledCircle(screen, float32(mx+8), float32(my-h/2), 2.5, color.RGBA{230, 200, 80, 255}, true)
}

// drawFloor fills each tile with a palette color, then lets decorate add per-tile detail.
func (iso *Isometric) drawFloor(screen *ebiten.Image, size int, palette []color.RGBA, edge color.RGBA, decorate func(fx, fy float64, x, y int)) {
	iso.drawTiles(screen, 0, 0, size, size, palette, decorate)
	iso.strokeBoardEdge(screen, size, edge)
}

// drawTiles paints tiles in [x0,x1) x [y0,y1) back to front.
func (iso *Isometric) drawTiles(screen *ebiten.Image, x0, y0, x1, y1 int, palette []color.RGBA, decorate func(fx, fy float64, x, y int)) {
	for sum := x0 + y0; sum <= x1+y1-2; sum++ {
		for x := x0; x < x1; x++ {
			y := sum - x
			if y < y0 || y >= y1 {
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
			fillPoly(screen, palette[(x*7+y*3)%len(palette)], top, right, bottom, left)
			decorate(fx, fy, x, y)
		}
	}
}

func (iso *Isometric) strokeBoardEdge(screen *ebiten.Image, size int, edge color.RGBA) {
	ox, oy := iso.ToScreen(0, 0)
	rx, ry := iso.ToScreen(float64(size), 0)
	bx, by := iso.ToScreen(float64(size), float64(size))
	lx, ly := iso.ToScreen(0, float64(size))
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
