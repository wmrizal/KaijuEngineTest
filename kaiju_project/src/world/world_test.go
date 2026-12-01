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
	p := Player{Human: Human{X: FloorSize - 0.4, Y: 6}, Map: MapWood}
	if !p.Step(0, 0, 0.016) || p.Map != MapGrass || p.X != 1.0 {
		t.Fatalf("expected transition to grass, got %+v", p)
	}
	p.X = 0.4
	if !p.Step(0, 0, 0.016) || p.Map != MapWood || p.X != FloorSize-1.0 {
		t.Fatalf("expected transition to wood, got %+v", p)
	}
}

func TestNoTransitionOutsideDoorSpan(t *testing.T) {
	p := Player{Human: Human{X: FloorSize - 0.4, Y: 2}, Map: MapWood}
	if p.Step(0, 0, 0.016) || p.Map != MapWood {
		t.Fatalf("unexpected transition: %+v", p)
	}
}

func TestClampsToMap(t *testing.T) {
	p := Player{Human: Human{X: 1, Y: 1}, Map: MapWood}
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

func TestNPCFollowsPlayerAndStopsAtCollisionDistance(t *testing.T) {
	npc := NPC{Human: Human{X: 3, Y: 3}}
	p := Player{Human: Human{X: 7, Y: 3}, Map: MapWood}
	npc.Step(p, 1)
	if math.Abs(npc.X-4) > 1e-9 || npc.Y != 3 {
		t.Fatalf("NPC should move one tile toward player: %+v", npc)
	}
	npc.Step(p, 100)
	if distance := math.Hypot(p.X-npc.X, p.Y-npc.Y); math.Abs(distance-CharacterDistance) > 1e-9 {
		t.Fatalf("NPC should stop at collision distance, got %v", distance)
	}
	if npc.waitTimer < NPCWaitMin || npc.waitTimer > NPCWaitMax {
		t.Fatalf("NPC wait timer should be between %v and %v seconds, got %v", NPCWaitMin, NPCWaitMax, npc.waitTimer)
	}
	p.X, p.Y = 4, 5
	beforeX, beforeY, beforeWait := npc.X, npc.Y, npc.waitTimer
	npc.Step(p, 1)
	if npc.X != beforeX || npc.Y != beforeY || npc.waitTimer >= beforeWait {
		t.Fatalf("NPC should remain still while its wait timer counts down: %+v", npc)
	}
	npc.Step(p, npc.waitTimer)
	npc.Step(p, 0.1)
	if math.Hypot(p.X-npc.X, p.Y-npc.Y) >= math.Hypot(p.X-beforeX, p.Y-beforeY) {
		t.Fatalf("NPC did not follow player's new position: %+v", npc)
	}
}

func TestNPCDoesNotFollowPlayerToGrass(t *testing.T) {
	npc := NewNPC()
	before := npc
	npc.Step(Player{Human: Human{X: 10, Y: 10}, Map: MapGrass}, 10)
	if npc != before {
		t.Fatalf("NPC moved while player was on grass: %+v", npc)
	}
}

func TestNPCWalkAnimationStateTracksMovement(t *testing.T) {
	npc := NewNPC()
	p := Player{Human: Human{X: 7, Y: 3}, Map: MapWood}
	npc.Step(p, 0.1)
	if !npc.Moving || npc.WalkPhase <= 0 {
		t.Fatalf("NPC should advance its walk animation while moving: %+v", npc)
	}

	p.X = npc.X + CharacterDistance
	p.Y = npc.Y
	npc.Step(p, 0.1)
	if npc.Moving || npc.WalkPhase != 0 {
		t.Fatalf("NPC should reset its walk animation when stopped: %+v", npc)
	}
}

func TestPlayerCannotPassThroughNPC(t *testing.T) {
	npc := NPC{Human: Human{X: 5, Y: 3}}
	p := Player{Human: Human{X: 2, Y: 3}, Map: MapWood}
	p.StepWithNPC(1, 1, 2, &npc)
	if math.Abs(p.X-(npc.X-CharacterDistance)) > 1e-9 || p.Y != npc.Y {
		t.Fatalf("player passed through NPC: %+v", p)
	}
	expectedNPCX := 5 + NPCPushSpeed*(2-(5-CharacterDistance-2)/MovementSpeed)
	if math.Abs(npc.X-expectedNPCX) > 1e-9 {
		t.Fatalf("NPC should be pushed only after contact: got %v, want %v", npc.X, expectedNPCX)
	}
	npc.Step(p, 0.1)
	if math.Hypot(p.X-npc.X, p.Y-npc.Y) < CharacterDistance-1e-9 {
		t.Fatalf("NPC overlapped player after being pushed: %+v, %+v", p, npc)
	}
	before := npc
	p.StepWithNPC(-1, -1, 0.25, &npc)
	if p.X >= npc.X-CharacterDistance {
		t.Fatalf("player could not move away from NPC: %+v", p)
	}
	if npc != before {
		t.Fatalf("moving away should not push NPC: %+v", npc)
	}
}

func TestDiagonalPushMaintainsSeparation(t *testing.T) {
	npc := NPC{Human: Human{X: 5, Y: 5}}
	p := Player{Human: Human{X: 5 - CharacterDistance, Y: 5}, Map: MapWood}
	p.StepWithNPC(0, 1, 0.5, &npc)
	if math.Abs(math.Hypot(p.X-npc.X, p.Y-npc.Y)-CharacterDistance) > 1e-9 ||
		math.Abs(math.Hypot(npc.X-5, npc.Y-5)-NPCPushSpeed*0.5) > 1e-9 {
		t.Fatalf("diagonal push should preserve distance and speed: player %+v, NPC %+v", p, npc)
	}
}

func TestPlayerPushesNPCSlowlyAndStopsAtMapEdge(t *testing.T) {
	npc := NPC{Human: Human{X: 5, Y: 3}}
	p := Player{Human: Human{X: 5 - CharacterDistance, Y: 3}, Map: MapWood}
	p.StepWithNPC(1, 1, 0.5, &npc)
	if math.Abs(npc.X-(5+NPCPushSpeed*0.5)) > 1e-9 ||
		math.Abs(p.X-(npc.X-CharacterDistance)) > 1e-9 {
		t.Fatalf("expected slow push while maintaining separation: player %+v, NPC %+v", p, npc)
	}
	npc.X = FloorSize - edgeMargin
	p.X = npc.X - CharacterDistance
	p.StepWithNPC(1, 1, 1, &npc)
	if math.Abs(npc.X-(FloorSize-edgeMargin)) > 1e-9 ||
		math.Abs(p.X-(npc.X-CharacterDistance)) > 1e-9 {
		t.Fatalf("push should stop at map edge: player %+v, NPC %+v", p, npc)
	}
}

func TestNPCDoesNotBlockPlayerOnGrass(t *testing.T) {
	npc := NPC{Human: Human{X: 5, Y: 3}}
	p := Player{Human: Human{X: 2, Y: 3}, Map: MapGrass}
	p.StepWithNPC(1, 1, 2, &npc)
	if p.X != 10 {
		t.Fatalf("NPC blocked player on another map: %+v", p)
	}
}

func TestReturningToWoodDoesNotOverlapNPC(t *testing.T) {
	npc := NPC{Human: Human{X: FloorSize - 1, Y: 6}}
	p := Player{Human: Human{X: 0.4, Y: 6}, Map: MapGrass}
	if !p.StepWithNPC(0, 0, 0.016, &npc) || p.Map != MapWood {
		t.Fatalf("expected transition to wood: %+v", p)
	}
	if math.Hypot(p.X-npc.X, p.Y-npc.Y) < CharacterDistance {
		t.Fatalf("player arrived overlapping NPC: player %+v, NPC %+v", p, npc)
	}
}
