package main

import (
	"fmt"
	"math"
	"testing"

	"github.com/cwbudde/algo-tom/physical/match"
)

// TestReadGlideFindsAKnownBend plants a decaying tone whose frequency settles
// exponentially and compares the reading with the same bend's mean frequency in
// the two windows.
func TestReadGlideFindsAKnownBend(t *testing.T) {
	const (
		rate     = 48_000.0
		settled  = 239.0
		bendHz   = 8.0
		settling = 0.1
	)

	samples := make([]float64, int(rate))
	phase := 0.0

	for index := range samples {
		at := float64(index) / rate
		phase += 2 * math.Pi * (settled + bendHz*math.Exp(-at/settling)) / rate
		samples[index] = math.Exp(-3*at) * math.Cos(phase)
	}

	got, err := readGlide(samples, rate)
	if err != nil {
		t.Fatal(err)
	}

	mean := func(span window) float64 {
		return settled + bendHz*settling*(math.Exp(-span.from/settling)-math.Exp(-span.to/settling))/(span.to-span.from)
	}

	want := 1200 * math.Log2(mean(earlyWindow)/mean(lateWindow))
	if math.Abs(got.Cents-want) > 1 {
		t.Errorf("glide = %.2f cents, want %.2f", got.Cents, want)
	}
}

// TestReadGlideReproducesResult17 pins the reader to the committed recordings.
// The code that first measured the table was never committed.
func TestReadGlideReproducesResult17(t *testing.T) {
	want := []float64{
		13.2, 16.0, 19.4, 19.4, 19.1, 25.9, 17.6, 20.4,
		28.5, 35.1, 37.9, 38.9, 36.9, 39.4, 40.1, 44.5,
	}

	for index, cents := range want {
		path := fmt.Sprintf("../../reference/tt08x08/lp/hd/v%02d.wav", index+1)

		take, err := match.LoadReference(path, match.ChannelMono)
		if err != nil {
			t.Fatal(err)
		}

		got, err := readGlide(take.Samples, take.SampleRateHz)
		if err != nil {
			t.Fatal(err)
		}

		t.Logf("v%02d %.2f -> %.2f Hz, %.1f cents (recorded %.1f)", index+1, got.EarlyHz, got.LateHz, got.Cents, cents)

		if math.Abs(got.Cents-cents) > 1 {
			t.Errorf("v%02d glide = %.1f cents, Result 17 has %.1f", index+1, got.Cents, cents)
		}
	}
}
