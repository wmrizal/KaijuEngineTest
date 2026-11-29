package sound

import (
	"bytes"
	_ "embed"
	"fmt"
	"sync"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

//go:embed assets/kaiju-strudel-loop.wav
var strudelLoop []byte

var (
	audioContextOnce sync.Once
	audioContext     *audio.Context
)

func sharedAudioContext() *audio.Context {
	audioContextOnce.Do(func() {
		audioContext = audio.NewContext(sampleRate)
	})
	return audioContext
}

// Background controls the looping background music.
type Background struct {
	player *audio.Player
}

// NewBackground decodes the imported Strudel tune and prepares it for looping.
func NewBackground() (*Background, error) {
	decoded, err := wav.DecodeWithSampleRate(sampleRate, bytes.NewReader(strudelLoop))
	if err != nil {
		return nil, fmt.Errorf("decode background music: %w", err)
	}

	loop := audio.NewInfiniteLoop(decoded, decoded.Length())
	player, err := sharedAudioContext().NewPlayer(loop)
	if err != nil {
		return nil, fmt.Errorf("create background music player: %w", err)
	}
	player.SetVolume(0.6)

	return &Background{player: player}, nil
}

// Play starts the background music.
func (b *Background) Play() {
	b.player.Play()
}
