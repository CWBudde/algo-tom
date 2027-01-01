package main

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/cwbudde/algo-tom/physical/match"
)

const testRate = 48000

func near(t *testing.T, what string, got, want, within float64) {
	t.Helper()

	if math.Abs(got-want) > within {
		t.Errorf("%s = %v, want %v within %v", what, got, want, within)
	}
}

func TestSharedShare(t *testing.T) {
	same := [][]grid{{{{3, -3}}}, {{{3, -3}}}}
	near(t, "fits that err alike", sharedShare(same, grid{{3, -3}}, 0), 1, 1e-12)

	opposed := [][]grid{{{{3, -3}}}, {{{-3, 3}}}}
	near(t, "fits that err against each other", sharedShare(opposed, grid{{0, 0}}, 0), 0, 1e-12)
}

func TestRingTimeTakesTheStrongestPartialNearTheMode(t *testing.T) {
	features := match.Features{Partials: []match.Partial{
		{FrequencyHz: 239, LevelDB: -20, T60Seconds: 9},
		{FrequencyHz: 241, LevelDB: 0, T60Seconds: 1.1},
		{FrequencyHz: 260, LevelDB: 6, T60Seconds: 5},
	}}

	near(t, "the (0,1)", ringTime(features, 240), 1.1, 0)
	near(t, "a mode that is not there", ringTime(features, 400), 0, 0)
}

// TestNoiseIsReadBeforeTheFade: a tone that dies into noise, all of it faded to
// nothing at the end, as the recordings are. The noise has to come out at its own
// level, in the tone's band too, and not at the level of the fade.
func TestNoiseIsReadBeforeTheFade(t *testing.T) {
	const amplitude = 1e-4

	random := rand.New(rand.NewPCG(1, 2))
	hit := make([]float64, 2*testRate)

	for i := range hit {
		seconds := float64(i) / testRate
		fade := min(1, (2-seconds)/0.4)
		hit[i] = fade * (math.Exp(-6.9*seconds)*math.Sin(2*math.Pi*250*seconds) +
			amplitude*random.NormFloat64())
	}

	target := match.Features{
		BandCentresHz: []float64{250, 1000, 4000},
		Windows: []match.WindowFeature{
			{TimeWindow: match.TimeWindow{Name: "attack", EndSeconds: 0.02}},
			{TimeWindow: match.TimeWindow{Name: "tail", StartSeconds: 0.4, EndSeconds: 2}},
		},
	}

	measured, err := measureRecording(hit, testRate, target)
	if err != nil {
		t.Fatal(err)
	}

	// White noise puts its power evenly over the rate; a third octave holds 0.2316 of
	// its centre frequency, and the transform returns half of it, one side only.
	for band, centre := range target.BandCentresHz[1:] {
		want := amplitude * amplitude * centre * 0.2316 / testRate
		near(t, "noise in dB", 10*math.Log10(measured.noise[band+1]), 10*math.Log10(want), 1)
	}

	shares := noisyShares([]recording{measured})
	near(t, "the tone's band in the tail", shares[1][0], 0, 0)
	near(t, "4 kHz in the tail", shares[1][2], 1, 0)
}

func TestShapeErrorWithAndWithoutTheNoise(t *testing.T) {
	recorded := []float64{1, 1e-6 + 1e-9}
	rendered := []float64{1, 1e-6}
	noise := []float64{1e-12, 1e-9}

	near(t, "the noise added", shapeError(recorded, rendered, noise), 0, 1e-6)

	silent := []float64{1, 1e-12}
	if shapeError(recorded, silent, nil) < 20 {
		t.Error("a band that is missing from the render costs nothing")
	}
}

// TestShapeErrorIsTheObjectives holds the copy to the original.
func TestShapeErrorIsTheObjectives(t *testing.T) {
	strike := func(decay float64) []float64 {
		samples := make([]float64, 2*testRate)
		for i := range samples {
			seconds := float64(i) / testRate
			samples[i] = math.Exp(-decay*seconds)*math.Sin(2*math.Pi*240*seconds) +
				0.3*math.Exp(-3*decay*seconds)*math.Sin(2*math.Pi*1300*seconds)
		}

		return samples
	}

	options := match.DefaultOptions()

	var (
		features [2]match.Features
		powers   [2]grid
	)

	for i, samples := range [][]float64{strike(5), strike(8)} {
		var err error
		if features[i], err = match.Extract(samples, testRate, options); err != nil {
			t.Fatal(err)
		}

		powers[i], err = windowPowers(normalized(samples[features[i].OnsetSample:]), testRate, features[i])
		if err != nil {
			t.Fatal(err)
		}
	}

	mean := 0.0
	for window := range powers[0] {
		mean += shapeError(powers[0][window], powers[1][window], nil) / float64(len(powers[0]))
	}

	want := match.Distance(features[0], features[1], match.DefaultWeights()).SpectralEnvelope
	near(t, "spectral envelope", mean, want, 0.3)
}
