package sound

import (
	"encoding/binary"
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

const (
	sampleRate    = 44100
	toneDuration  = 0.18
	toneAmplitude = 0.12
)

// Movement plays a repeating tone while an entity moves.
type Movement struct {
	left   *audio.Player
	right  *audio.Player
	active *audio.Player
}

// NewMovement creates the left and right movement sounds.
func NewMovement() *Movement {
	context := audio.NewContext(sampleRate)
	return &Movement{
		left:  context.NewPlayerFromBytes(createTone(330)),
		right: context.NewPlayerFromBytes(createTone(440)),
	}
}

// Update starts, stops, or changes the movement sound for the current direction.
func (m *Movement) Update(direction float64) error {
	var next *audio.Player
	switch {
	case direction < 0:
		next = m.left
	case direction > 0:
		next = m.right
	}

	if next != m.active {
		if m.active != nil {
			m.active.Pause()
		}
		m.active = next
		if m.active != nil {
			if err := m.active.Rewind(); err != nil {
				return fmt.Errorf("rewind movement sound: %w", err)
			}
		}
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

func createTone(frequency float64) []byte {
	sampleCount := int(sampleRate * toneDuration)
	data := make([]byte, sampleCount*4)

	for i := 0; i < sampleCount; i++ {
		progress := float64(i) / float64(sampleCount)
		envelope := math.Sin(math.Pi * progress)
		sample := int16(math.MaxInt16 * toneAmplitude * envelope *
			math.Sin(2*math.Pi*frequency*float64(i)/sampleRate))
		offset := i * 4
		binary.LittleEndian.PutUint16(data[offset:offset+2], uint16(sample))
		binary.LittleEndian.PutUint16(data[offset+2:offset+4], uint16(sample))
	}

	return data
}
