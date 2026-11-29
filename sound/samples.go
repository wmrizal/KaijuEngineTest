package sound

import (
	"encoding/binary"
	"math"
)

const (
	sampleRate   = 44100
	toneDuration = 0.18 // length of a single footstep sound
	stepInterval = 0.4  // time between footsteps; the rest of each buffer is silence
)

// writeSample writes v (clamped to -1..1) as a 16-bit stereo sample at index i.
func writeSample(data []byte, i int, v float64) {
	s := int16(math.MaxInt16 * math.Max(-1, math.Min(1, v)))
	binary.LittleEndian.PutUint16(data[i*4:], uint16(s))
	binary.LittleEndian.PutUint16(data[i*4+2:], uint16(s))
}
