package main

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-tom/physical/match"
)

// The band table has to show what the objective scores, and since Result 38 that is the
// render with the noise of the recording added.
func TestTheBandErrorsAreThoseOfTheObjective(t *testing.T) {
	window := func(powers ...float64) match.WindowFeature {
		levels, mean := make([]float64, len(powers)), 0.0
		for band, power := range powers {
			levels[band] = 10 * math.Log10(power)
			mean += levels[band] / float64(len(powers))
		}

		for band := range levels {
			levels[band] -= mean
		}

		return match.WindowFeature{TimeWindow: match.TimeWindow{Name: "body"}, BandPower: powers, BandDB: levels}
	}

	target := match.Features{
		Windows:    []match.WindowFeature{window(1, 1e-6, 1e-6)},
		NoisePower: []float64{1e-6, 1e-6, 1e-6},
	}
	rendered := match.Features{Windows: []match.WindowFeature{window(1, 1e-12, 1e-12)}}

	var read report

	read.Targets = []match.Features{target}
	read.Best.Takes = append(read.Best.Takes, struct {
		Velocity01 float64        `json:"velocity01"`
		Features   match.Features `json:"features"`
		Pitch      struct {
			ReferenceHz float64 `json:"referenceHz"`
		} `json:"pitch"`
	}{Features: rendered})

	for _, got := range signedErrors(read)[0][0] {
		near(t, "band error", got, 0, 0.01)
	}
}
