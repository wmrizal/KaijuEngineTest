package sound

import (
	"bytes"
	"testing"

	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

func TestStrudelLoopIsPlayable(t *testing.T) {
	decoded, err := wav.DecodeWithSampleRate(sampleRate, bytes.NewReader(strudelLoop))
	if err != nil {
		t.Fatalf("DecodeWithSampleRate() error = %v", err)
	}

	const bytesPerFrame = 4
	const wantLength = nativeTuneDuration * sampleRate * bytesPerFrame
	if decoded.Length() != wantLength {
		t.Fatalf("decoded length = %d, want %d", decoded.Length(), wantLength)
	}
}

func TestNativeTuneLengthAndSamples(t *testing.T) {
	data := createNativeTune()

	const bytesPerFrame = 4
	const wantLength = nativeTuneDuration * sampleRate * bytesPerFrame
	if len(data) != wantLength {
		t.Fatalf("native tune length = %d, want %d", len(data), wantLength)
	}
	if bytes.Equal(data, make([]byte, len(data))) {
		t.Fatal("native tune is silent")
	}
}

func BenchmarkCreateNativeTune(b *testing.B) {
	for i := 0; i < b.N; i++ {
		createNativeTune()
	}
}

func BenchmarkDecodeStrudelTune(b *testing.B) {
	for i := 0; i < b.N; i++ {
		if _, err := wav.DecodeWithSampleRate(sampleRate, bytes.NewReader(strudelLoop)); err != nil {
			b.Fatal(err)
		}
	}
}
