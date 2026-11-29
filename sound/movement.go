package sound

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

// Surface is the type of ground the entity walks on.
type Surface int

const (
	SurfaceWood Surface = iota
	SurfaceGrass
)

// Movement plays a repeating footstep sound while an entity moves.
type Movement struct {
	players map[Surface]*audio.Player
	active  *audio.Player
}

// NewMovement creates the footstep sounds for each surface.
func NewMovement() *Movement {
	context := sharedAudioContext()
	return &Movement{players: map[Surface]*audio.Player{
		SurfaceWood:  context.NewPlayerFromBytes(createWoodKnock()),
		SurfaceGrass: context.NewPlayerFromBytes(createGrassRustle()),
	}}
}

// Update starts, stops, or changes the footstep sound for the current surface.
func (m *Movement) Update(moving bool, surface Surface) error {
	var next *audio.Player
	if moving {
		next = m.players[surface]
	}

	if next != m.active {
		if m.active != nil {
			m.active.Pause()
		}
		m.active = next
	}
	if m.active == nil {
		return nil
	}

	if !m.active.IsPlaying() {
		if err := m.active.Rewind(); err != nil {
			return fmt.Errorf("restart movement sound: %w", err)
		}
		m.active.Play()
	}
	return nil
}
