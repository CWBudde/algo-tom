package main

import (
	"math"
	"math/rand"
	"testing"
)

const testRateHz = 48_000.0

// bentTake is a decaying partial whose pitch falls from startCents above lateHz
// with the given time constant, with a second partial beside it as every drum has.
func bentTake(lateHz, startCents, tauSeconds, t60Seconds float64) []float64 {
	samples := make([]float64, int(2*testRateHz))
	lead := int(0.02 * testRateHz)
	phase := 0.0

	for index := lead; index < len(samples); index++ {
		seconds := float64(index-lead) / testRateHz
		phase += 2 * math.Pi * lateHz *
			math.Exp2(startCents*math.Exp(-seconds/tauSeconds)/1200) / testRateHz
		decay := math.Pow(10, -3*seconds/t60Seconds)
		samples[index] = decay*math.Cos(phase) +
			0.3*math.Pow(10, -3*seconds/0.4)*math.Cos(2*math.Pi*1.6*lateHz*seconds)
	}

	return samples
}

func TestReadCurveFindsAKnownBendAndRingTime(t *testing.T) {
	const (
		lateHz     = 140.0
		startCents = 300.0
		tauSeconds = 0.08
		t60Seconds = 1.8
	)

	curve, err := readCurve(bentTake(lateHz, startCents, tauSeconds, t60Seconds), testRateHz, lateHz)
	if err != nil {
		t.Fatal(err)
	}

	for index, seconds := range probeSeconds {
		want := startCents * math.Exp(-seconds/tauSeconds)
		if got := curve.cents[index]; math.Abs(got-want) > 15 {
			t.Errorf("at %.0f ms: %.0f cents, planted %.0f", 1000*seconds, got, want)
		}
	}

	if ratio := curve.t60Seconds / t60Seconds; ratio < 0.95 || ratio > 1.05 {
		t.Errorf("ring time %.2f s, planted %.2f", curve.t60Seconds, t60Seconds)
	}
}

func TestReadCurveIsFlatWithoutABend(t *testing.T) {
	curve, err := readCurve(bentTake(177, 0, 1, 1.1), testRateHz, 177)
	if err != nil {
		t.Fatal(err)
	}

	for index, cents := range curve.cents {
		if math.Abs(cents) > 10 {
			t.Errorf("at %.0f ms: %.1f cents where nothing bends", 1000*probeSeconds[index], cents)
		}
	}
}

// TestRingTimeIgnoresTheNoiseFloor plants one decay in takes that end in different ways.
// A fit that runs into the noise reads a longer ring from a longer file, and one that
// looks for the noise at the end of the file misses it behind silence or a fade.
func TestRingTimeIgnoresTheNoiseFloor(t *testing.T) {
	const t60Seconds = 1.1

	for _, take := range []struct {
		name                         string
		seconds, noise, fade, silent float64
	}{
		{name: "1.2 s", seconds: 1.2, noise: 0.035},
		{name: "3 s", seconds: 3, noise: 0.035},
		{name: "6 s", seconds: 6, noise: 0.035},
		{name: "silence after 1.5 s", seconds: 1.5, noise: 0.035, silent: 0.5},
		{name: "silence after 3 s", seconds: 3, noise: 0.035, silent: 0.5},
		{name: "short fade", seconds: 3, noise: 0.035, fade: 0.4},
		{name: "long fade", seconds: 3, noise: 0.035, fade: 1.5},
		{name: "cut off ringing", seconds: 1},
		{name: "cut off ringing, then silence", seconds: 1, silent: 1},
	} {
		for seed := range int64(4) {
			samples := noisyTake(rand.New(rand.NewSource(seed)), t60Seconds,
				take.seconds, take.noise, take.fade, take.silent)

			curve, err := readCurve(samples, testRateHz, 177)
			if err != nil {
				t.Fatal(err)
			}

			// Written so that NaN fails.
			if ratio := curve.t60Seconds / t60Seconds; !(ratio > 0.92 && ratio < 1.08) {
				t.Errorf("%s, seed %d: rings %.2f s, planted %.2f", take.name, seed, curve.t60Seconds, t60Seconds)
			}
		}
	}
}

// noisyTake is a 177 Hz partial of amplitude 1 in white noise, faded out over its last
// fade seconds and followed by silence.
func noisyTake(random *rand.Rand, t60Seconds, seconds, noise, fade, silent float64) []float64 {
	samples := make([]float64, int((seconds+silent)*testRateHz))

	for index := range int(seconds * testRateHz) {
		at := float64(index) / testRateHz
		samples[index] = math.Pow(10, -3*at/t60Seconds)*math.Cos(2*math.Pi*177*at) +
			noise*random.NormFloat64()

		if left := seconds - at; left < fade {
			samples[index] *= left / fade
		}
	}

	return samples
}

func TestRingTimeIsNotReadFromAShortFall(t *testing.T) {
	curve, err := readCurve(bentTake(140, 0, 1, 12), testRateHz, 140)
	if err != nil {
		t.Fatal(err)
	}

	if !math.IsNaN(curve.t60Seconds) {
		t.Errorf("read %.2f s from a take that fell by 5 dB", curve.t60Seconds)
	}
}

func TestReadCurveRefusesAShortTake(t *testing.T) {
	if _, err := readCurve(make([]float64, 100), testRateHz, 177); err == nil {
		t.Fatal("a hundred samples were read as a drum")
	}
}

// TestTheShippedDrumRingsLikeTheRecordedToms holds the shipped losses against seven
// drums, none of which they were fitted to. A factor of 1.5 is wider than the spread
// between two recorded tunings of one pitch range and far from the 0.21 s that every
// tuning rang for before.
func TestTheShippedDrumRingsLikeTheRecordedToms(t *testing.T) {
	const factor = 1.5

	for _, drum := range toms {
		shipped, err := strikeShipped(drum.inches, drum.hertz)
		if err != nil {
			t.Fatal(err)
		}

		if ratio := shipped.t60Seconds / drum.recorded.t60Seconds; ratio < 1/factor || ratio > factor {
			t.Errorf("%.0f\" at %.1f Hz rings %.2f s, recorded %.2f",
				drum.inches, drum.hertz, shipped.t60Seconds, drum.recorded.t60Seconds)
		}
	}
}
