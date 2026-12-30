package main

import (
	"errors"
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

	// exp(-3t) between the window centres, 0.085 s and 0.5 s. The smoothing takes a
	// little off the early level, where the tone is off the carrier.
	if wantDB := 3 * 0.415 * 20 * math.Log10(math.E); math.Abs(got.FallDB-wantDB) > 0.2 {
		t.Errorf("level fell %.2f dB, want %.2f", got.FallDB, wantDB)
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

func TestVelocityForInterpolatesAndRefusesWhatIsOutOfReach(t *testing.T) {
	curve := []strike{{velocity: 0.2, cents: 2}, {velocity: 0.6, cents: 10}, {velocity: 1, cents: 30}}

	if got, ok := velocityFor(curve, 20); !ok || math.Abs(got-0.8) > 1e-12 {
		t.Errorf("velocity for 20 cents = %v, %v, want 0.8", got, ok)
	}

	if got, ok := velocityFor(curve, 31); ok {
		t.Errorf("31 cents answered with velocity %v, but a full strike bends by 30", got)
	}
}

// TestClosestSettingFindsItsOwn lets a drum estimate itself, where the answer is
// certain.
func TestClosestSettingFindsItsOwn(t *testing.T) {
	drum := matched{curves: make([][]strike, len(settings))}

	for index, nonlinearity := range settings {
		for step := 1; step <= velocitySteps; step++ {
			velocity := float64(step) / velocitySteps
			drum.curves[index] = append(drum.curves[index], strike{
				velocity: velocity,
				cents:    400 * nonlinearity * velocity * velocity,
				crest:    2 + velocity,
			})
		}
	}

	glides := []float64{13, 20, 30, 44}

	for index, nonlinearity := range settings {
		crests, ok := crestsAt(drum.curves[index], glides)
		if !ok {
			t.Fatalf("setting %v cannot reach the glides", nonlinearity)
		}

		if got, ok := closestSetting(drum, glides, crests); !ok || got != nonlinearity {
			t.Errorf("closest setting = %v, %v, want %v", got, ok, nonlinearity)
		}
	}
}

// TestReadGlideRefusesATakeOneSampleShort covers both sides of the shortest take
// the late window and its smoothing fit into.
func TestReadGlideRefusesATakeOneSampleShort(t *testing.T) {
	const (
		rate     = 48_000.0
		shortest = 31_105 // 0.6 s, four smoothing widths, and the sample at zero
	)

	samples := make([]float64, shortest)
	for index := range samples {
		samples[index] = math.Cos(2 * math.Pi * carrierHz * float64(index) / rate)
	}

	if _, err := readGlide(samples, rate); err != nil {
		t.Errorf("%d samples: %v", shortest, err)
	}

	if _, err := readGlide(samples[:shortest-1], rate); !errors.Is(err, errTooShort) {
		t.Errorf("%d samples: error = %v, want %v", shortest-1, err, errTooShort)
	}
}
