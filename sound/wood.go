package sound

import (
	"math"
	"math/rand"
)

// createWoodKnock builds a short, hollow knock: a quick decaying low tone plus a click.
func createWoodKnock() []byte {
	n := int(sampleRate * toneDuration)
	data := make([]byte, int(sampleRate*stepInterval)*4)
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < n; i++ {
		t := float64(i) / sampleRate
		body := math.Sin(2*math.Pi*180*t)*math.Exp(-t*35) +
			0.5*math.Sin(2*math.Pi*410*t)*math.Exp(-t*50)
		click := (rng.Float64()*2 - 1) * math.Exp(-t*300) * 0.6
		writeSample(data, i, 0.6*(body+click))
	}
	return data
}
