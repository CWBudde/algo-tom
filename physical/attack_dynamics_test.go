package physical

import (
	"math"
	"testing"
)

// The strength law may not touch a full strike: that is where the level was
// fitted, and the one point at which the two settings can be compared.
func TestAttackStrengthExponentLeavesTheFullStrikeAlone(t *testing.T) {
	t.Parallel()

	render := func(exponent, velocity float64) []float64 {
		config := attackConfigWith(func(a *Attack) { a.StrengthExponent = exponent })

		model, err := NewDoubleHead(config)
		if err != nil {
			t.Fatal(err)
		}
		if err := model.Trigger(velocity); err != nil {
			t.Fatal(err)
		}

		samples := make([]float64, 4_096)
		for index := range samples {
			samples[index] = model.Tick().AttackRawRadiated
		}

		return samples
	}

	linear, shaped := render(0, 1), render(0.5, 1)
	for index := range linear {
		if linear[index] != shaped[index] {
			t.Fatalf("sample %d at velocity 1: %v against %v", index, shaped[index], linear[index])
		}
	}

	// Below it, the layer falls by the extra power and by nothing else.
	const velocity = 0.25

	linear, shaped = render(0, velocity), render(0.5, velocity)
	for index := range linear {
		if want := linear[index] * math.Pow(velocity, 0.5); math.Abs(shaped[index]-want) > 1e-9*math.Abs(want)+1e-15 {
			t.Fatalf("sample %d at velocity %v: %v, want %v", index, velocity, shaped[index], want)
		}
	}
}

// Strikes overlap in a roll. What the first one has already put into the layer
// must not change when the second arrives, and two strikes landing together must
// give the sum of what each gives alone.
func TestAttackStrengthSurvivesOverlappingStrikes(t *testing.T) {
	t.Parallel()

	const exponent = 0.5

	attack := DefaultPhysicalDrum().Attack
	attack.StrengthExponent = exponent
	layer := newAttackLayer(attack, DefaultPhysicalDrum().Batter, 48_000)

	layer.strike(1, false)
	layer.tick(100)

	charged := layer.bands[0].envelope
	layer.strike(0.1, false)

	if layer.bands[0].envelope != charged {
		t.Fatal("a new strike rescaled what an earlier one left ringing")
	}

	// A quiet strike after the contact has ended stands on its own.
	if want := math.Pow(0.1, exponent); math.Abs(layer.strikeGain-want) > 1e-12 {
		t.Fatalf("gain after a separate quiet strike %v, want %v", layer.strikeGain, want)
	}

	// Two at once: forces 1 and 0.25, each with its own gain.
	layer.strike(1, false)
	layer.strike(0.25, true)

	together := (1 + 0.25) * layer.strikeGain
	if want := 1 + 0.25*math.Pow(0.25, exponent); math.Abs(together-want) > 1e-12 {
		t.Fatalf("simultaneous strikes charge %v, separately %v", together, want)
	}

	// Never above a full strike's gain, whatever overlaps.
	for range 100 {
		layer.strike(1, true)
		layer.strike(0, true)
	}
	if layer.strikeGain > 1 || math.IsNaN(layer.strikeGain) {
		t.Fatalf("gain reached %v", layer.strikeGain)
	}

	layer.reset()
	if layer.strikeGain != 1 {
		t.Fatalf("Reset left a gain of %v", layer.strikeGain)
	}
}

// Silence below velocity 0+ and no allocation while rolling.
func TestAttackStrengthDoesNotAllocate(t *testing.T) {
	config := attackConfigWith(func(a *Attack) {
		a.StrengthExponent = 0.5
		a.TiltDBPerOctave = -6
	})

	model, err := NewDoubleHead(config)
	if err != nil {
		t.Fatal(err)
	}

	buffer := make([]float64, 256)
	velocity := 0.0

	if allocations := testing.AllocsPerRun(50, func() {
		velocity = math.Mod(velocity+0.37, 1)
		if err := model.Trigger(velocity); err != nil {
			t.Fatal(err)
		}

		model.Render(buffer)
	}); allocations != 0 {
		t.Fatalf("a roll allocates %v times per hit", allocations)
	}

	for index, sample := range buffer {
		if math.IsNaN(sample) || math.IsInf(sample, 0) {
			t.Fatalf("sample %d is %v", index, sample)
		}
	}
}

// The tilt turns the band group about its centre: the middle band, where
// CentreHz says the weight sits, keeps its level.
func TestAttackTiltTurnsAboutTheCentreBand(t *testing.T) {
	t.Parallel()

	const tilt = -6.0

	attack := DefaultPhysicalDrum().Attack
	attack.TiltDBPerOctave = 0
	head := DefaultPhysicalDrum().Batter
	flat := newAttackLayer(attack, head, 48_000)
	attack.TiltDBPerOctave = tilt
	tilted := newAttackLayer(attack, head, 48_000)

	for index, ratio := range attackBandRatios {
		got := 20 * math.Log10(tilted.bands[index].gain/flat.bands[index].gain)
		if want := tilt * math.Log2(ratio); math.Abs(got-want) > 1e-9 {
			t.Errorf("band %d moved by %.3f dB, want %.3f", index, got, want)
		}
	}
}

// TestVoiceBrightensWithVelocityWithTheAttackLayerOn covers what the brightness
// tests in nonlinear_test.go and nonlinear_coupling_test.go cannot: they look at
// the modes, and above the modal band the voice is the attack layer.
//
// The yardstick is a velocity-layered tom whose files keep their level (SM Drums,
// tom 1, 36 hits over 20 dB). Against its own 60-1000 Hz level its 2-5 kHz band
// gains 0.32 dB per dB and its 5-10 kHz band 0.48. Four further channels of two
// more toms (Naked Drums) scatter from -0.04 to 1.2 and from 0.5 to 2.2.
func TestVoiceBrightensWithVelocityWithTheAttackLayerOn(t *testing.T) {
	t.Parallel()

	slopeOf := func(exponent float64) (float64, float64) {
		config := attackConfigWith(func(a *Attack) { a.StrengthExponent = exponent })

		var low, middle, high [2]float64
		for index, velocity := range []float64{0.1, 1} {
			low[index], middle[index], high[index] = strikeBandsDB(t, config, velocity)
		}

		rise := low[1] - low[0]

		return (middle[1]-middle[0])/rise - 1, (high[1]-high[0])/rise - 1
	}

	// Without the law the layer loses ground to the modes, which is the defect.
	linearMiddle, linearHigh := slopeOf(0)
	middle, high := slopeOf(0.7)
	t.Logf(
		"dB per dB of low band: linear %+.2f and %+.2f, exponent 0.7 %+.2f and %+.2f",
		linearMiddle, linearHigh, middle, high,
	)

	if linearMiddle >= 0 || linearHigh >= 0 {
		t.Errorf(
			"a layer linear in force now brightens by itself (%+.2f, %+.2f); re-derive the exponent",
			linearMiddle, linearHigh,
		)
	}

	// The shipped exponent is lower. From the softest quarter of a series to the
	// hardest, four recorded 12-inch series gain 3.0 to 6.5 dB at 2-5 kHz and 3.4 to
	// 10.0 at 5-10 kHz against 60-1000 Hz.
	softLow, softMiddle, softHigh := strikeBandsDB(t, DefaultPhysicalDrum(), 0.1)
	hardLow, hardMiddle, hardHigh := strikeBandsDB(t, DefaultPhysicalDrum(), 1)
	gainMiddle := (hardMiddle - hardLow) - (softMiddle - softLow)
	gainHigh := (hardHigh - hardLow) - (softHigh - softLow)
	t.Logf("default gains %.1f dB at 2-5 kHz and %.1f at 5-10 kHz", gainMiddle, gainHigh)

	if gainMiddle < 3.0 || gainMiddle > 6.5 || gainHigh < 3.4 || gainHigh > 10.0 {
		t.Errorf(
			"the default gains %.1f and %.1f dB, recorded 3.0 to 6.5 and 3.4 to 10.0",
			gainMiddle, gainHigh,
		)
	}

	for _, band := range []struct {
		name  string
		slope float64
	}{{"2-5 kHz", middle}, {"5-10 kHz", high}} {
		if band.slope < 0.2 || band.slope > 0.6 {
			t.Errorf("%s gains %+.2f dB per dB, want 0.2 to 0.6", band.name, band.slope)
		}
	}
}

// strikeBandsDB is the energy of the first 43 ms at 60-1000 Hz, 2-5 kHz and
// 5-10 kHz.
func strikeBandsDB(t *testing.T, config PhysicalDrum, velocity float64) (low, middle, high float64) {
	t.Helper()

	levelDB := strikeSpectrum(t, config, velocity)

	return levelDB(60, 1_000), levelDB(2_000, 5_000), levelDB(5_000, 10_000)
}

// strikeSpectrum returns the energy of the first 43 ms of a strike between two
// frequencies, in dB.
func strikeSpectrum(
	t *testing.T, config PhysicalDrum, velocity float64,
) func(lowHz, highHz float64) float64 {
	t.Helper()

	// spectralMagnitudes applies a Hann window, so the strike goes in the middle:
	// all there at the onset, where the burst is, and falling over 43 ms.
	const (
		fftSize = 4096
		onset   = fftSize / 2
	)

	model, err := NewDoubleHead(config)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Trigger(velocity); err != nil {
		t.Fatal(err)
	}

	samples := make([]float64, fftSize)
	for index := range samples[onset:] {
		samples[onset+index] = model.Tick().Radiated
	}

	magnitudes := spectralMagnitudes(t, samples)

	return func(lowHz, highHz float64) float64 {
		return bandEnergyDB(magnitudes, config.SampleRateHz, lowHz, highHz)
	}
}

// bandEnergyDB sums the bins of a real transform between two frequencies.
func bandEnergyDB(magnitudes []float64, sampleRateHz, lowHz, highHz float64) float64 {
	binHz := sampleRateHz / float64(2*(len(magnitudes)-1))
	energy := 0.0

	for index, magnitude := range magnitudes {
		if hz := float64(index) * binHz; hz >= lowHz && hz < highHz {
			energy += magnitude * magnitude
		}
	}

	return 10 * math.Log10(energy)
}
