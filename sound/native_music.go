package sound

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

const nativeTuneDuration = 8

var nativeLeadNotes = [...]float64{261.63, 329.63, 392.00, 493.88, 523.25, 493.88, 392.00, 329.63}
var nativeBassNotes = [...]float64{130.81, 196.00, 130.81, 110.00}

// NewNativeBackground prepares an equivalent tune synthesized directly in Go.
func NewNativeBackground() (*Background, error) {
	return newPCMBackground(createNativeTune())
}

func newPCMBackground(data []byte) (*Background, error) {
	player, err := sharedAudioContext().NewPlayer(audio.NewInfiniteLoop(bytes.NewReader(data), int64(len(data))))
	if err != nil {
		return nil, fmt.Errorf("create native background music player: %w", err)
	}
	player.SetVolume(0.6)
	return &Background{player: player}, nil
}

func createNativeTune() []byte {
	sampleCount := sampleRate * nativeTuneDuration
	data := make([]byte, sampleCount*4)

	for i := 0; i < sampleCount; i++ {
		time := float64(i) / sampleRate
		leadIndex := int(time*8) % len(nativeLeadNotes)
		bassIndex := int(time*4) % len(nativeBassNotes)
		sectionProgress := math.Mod(time*8, 1)
		leadEnvelope := math.Min(1, sectionProgress*20) * math.Min(1, (1-sectionProgress)*20)

		lead := triangleWave(nativeLeadNotes[leadIndex], time) * leadEnvelope * 0.18
		bass := sineWave(nativeBassNotes[bassIndex], time) * 0.12
		highProgress := math.Mod(time*4, 1)
		highEnvelope := math.Min(1, highProgress*24) * math.Min(1, (1-highProgress)*24)
		high := sineWave(nativeLeadNotes[(leadIndex+4)%len(nativeLeadNotes)], time) * highEnvelope * 0.06
		sample := int16(math.MaxInt16 * math.Max(-1, math.Min(1, lead+bass+high)))

		offset := i * 4
		binary.LittleEndian.PutUint16(data[offset:offset+2], uint16(sample))
		binary.LittleEndian.PutUint16(data[offset+2:offset+4], uint16(sample))
	}

	return data
}

func sineWave(frequency, time float64) float64 {
	return math.Sin(2 * math.Pi * frequency * time)
}

func triangleWave(frequency, time float64) float64 {
	phase := math.Mod(frequency*time, 1)
	return 1 - 4*math.Abs(phase-0.5)
}
