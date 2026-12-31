package main

import (
	"math"
	"testing"
)

const testRateHz = 48_000.0

// bentTake is a decaying partial whose pitch falls from startCents above lateHz
// with the given time constant, with a second partial beside it as every drum has.
func bentTake(lateHz, startCents, tauSeconds, t60Seconds float64) []float64 {
	samples := make([]float64, int(1.2*testRateHz))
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

func TestReadCurveRefusesAShortTake(t *testing.T) {
	if _, err := readCurve(make([]float64, 100), testRateHz, 177); err == nil {
		t.Fatal("a hundred samples were read as a drum")
	}
}
