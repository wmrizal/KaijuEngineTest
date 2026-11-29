package world

import (
	"math"
	"testing"
)

func TestScreenRightMovesAlongIsometricAxes(t *testing.T) {
	p := NewPlayer()
	x0, y0 := p.X, p.Y
	p.Step(1, 0, 0.1)
	// Screen right is +x/-y in world space, so (x - y) must grow.
	if (p.X-p.Y)-(x0-y0) <= 0 {
		t.Fatalf("screen-right did not move right: %v,%v", p.X, p.Y)
	}
}

func TestWoodDoorLeadsToGrassAndBack(t *testing.T) {
	p := Player{X: FloorSize - 0.4, Y: 6, Map: MapWood}
	if !p.Step(0, 0, 0.016) || p.Map != MapGrass || p.X != 1.0 {
		t.Fatalf("expected transition to grass, got %+v", p)
	}
	p.X = 0.4
	if !p.Step(0, 0, 0.016) || p.Map != MapWood || p.X != FloorSize-1.0 {
		t.Fatalf("expected transition to wood, got %+v", p)
	}
}

func TestNoTransitionOutsideDoorSpan(t *testing.T) {
	p := Player{X: FloorSize - 0.4, Y: 2, Map: MapWood}
	if p.Step(0, 0, 0.016) || p.Map != MapWood {
		t.Fatalf("unexpected transition: %+v", p)
	}
}

func TestClampsToMap(t *testing.T) {
	p := Player{X: 1, Y: 1, Map: MapWood}
	p.Step(-1, 0, 10)
	if p.X < 0.3 || p.Y < 0.3 {
		t.Fatalf("left the map: %+v", p)
	}
}

func TestFacingYawPointsAlongWorldDirection(t *testing.T) {
	for f, d := range screenDir {
		wx, wy := ScreenToWorld(d[0], d[1])
		yaw := f.Yaw() * math.Pi / 180
		if math.Abs(math.Sin(yaw)-wx) > 1e-9 || math.Abs(math.Cos(yaw)-wy) > 1e-9 {
			t.Errorf("facing %d yaw %v does not match (%v,%v)", f, f.Yaw(), wx, wy)
		}
	}
	if f, ok := FacingFromInput(0, 0); ok || f != FacingDown {
		t.Error("no input should report !ok")
	}
}
