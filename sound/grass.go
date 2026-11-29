package sound

import (
	"math"
	"math/rand"
)

// createGrassRustle builds a soft low-passed noise swish.
func createGrassRustle() []byte {
	n := int(sampleRate * toneDuration)
	data := make([]byte, int(sampleRate*stepInterval)*4)
	rng := rand.New(rand.NewSource(2))
	var low float64
	for i := 0; i < n; i++ {
		p := float64(i) / float64(n)
		env := math.Sin(math.Pi*p) * math.Sin(math.Pi*p)
		low += 0.35 * ((rng.Float64()*2 - 1) - low)
		writeSample(data, i, 0.5*env*low*2)
	}
	return data
}
