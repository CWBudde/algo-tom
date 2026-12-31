package physical

import (
	"math"
	"testing"

	algofft "github.com/cwbudde/algo-fft"
)

// TestDefaultStickContactMatchesMeasuredOffCentreRange holds the pulse the model
// plays to the softest and the hardest stroke of Wagner's crescendo at 0.31 of the
// radius, 6.64 and 4.25 ms. The 8 to 5.5 ms asked for here before were Dahl's, for
// blows at the centre, and belong to ContactPulseHalfSine.
func TestDefaultStickContactMatchesMeasuredOffCentreRange(t *testing.T) {
	t.Parallel()

	const toleranceFraction = 0.10 // as TestMeasuredPulseFollowsWagnersCrescendo

	softest, hardest := wagnerCrescendo[0], wagnerCrescendo[len(wagnerCrescendo)-1]

	config := DefaultPhysicalDrum()
	quiet, err := NewSingleHead(config)
	if err != nil {
		t.Fatal(err)
	}
	loud, err := NewSingleHead(config)
	if err != nil {
		t.Fatal(err)
	}

	if err := quiet.Trigger(softest.speedRatio); err != nil {
		t.Fatal(err)
	}
	if err := loud.Trigger(1); err != nil {
		t.Fatal(err)
	}

	quietMs := float64(quiet.PulseSamples()) / config.SampleRateHz * 1e3
	loudMs := float64(loud.PulseSamples()) / config.SampleRateHz * 1e3
	if math.Abs(quietMs/softest.offCentreMs-1) > toleranceFraction {
		t.Fatalf("quiet contact = %.2f ms, measured %.2f", quietMs, softest.offCentreMs)
	}
	if math.Abs(loudMs/hardest.offCentreMs-1) > toleranceFraction {
		t.Fatalf("loud contact = %.2f ms, measured %.2f", loudMs, hardest.offCentreMs)
	}
	if loud.PulseSamples() >= quiet.PulseSamples() {
		t.Fatalf(
			"loud contact %d samples is not shorter than quiet %d",
			loud.PulseSamples(),
			quiet.PulseSamples(),
		)
	}
}

func TestContactHardnessChangesDurationWithoutAllocating(t *testing.T) {
	config := DefaultPhysicalDrum()
	softConfig := config
	softConfig.Strike.Hardness01 = 0.2
	hardConfig := config
	hardConfig.Strike.Hardness01 = 0.9

	soft, err := NewDoubleHead(softConfig)
	if err != nil {
		t.Fatal(err)
	}
	hard, err := NewDoubleHead(hardConfig)
	if err != nil {
		t.Fatal(err)
	}
	if err := soft.Trigger(0.8); err != nil {
		t.Fatal(err)
	}
	if err := hard.Trigger(0.8); err != nil {
		t.Fatal(err)
	}
	if hard.PulseSamples() >= soft.PulseSamples() {
		t.Fatalf(
			"hard contact %d samples is not shorter than soft %d",
			hard.PulseSamples(),
			soft.PulseSamples(),
		)
	}

	allocations := testing.AllocsPerRun(100, func() {
		hard.Reset()
		if triggerErr := hard.Trigger(0.8); triggerErr != nil {
			panic(triggerErr)
		}
	})
	if allocations != 0 {
		t.Fatalf("Trigger allocated %v times, want 0", allocations)
	}
}

func TestContactPulsePreservesPrescribedImpulse(t *testing.T) {
	t.Parallel()

	const (
		scale       = 37.5
		shortLength = 64
		longLength  = 640
	)

	for _, sampleCount := range []int{shortLength, longLength} {
		pending := make([]float64, sampleCount)
		addContactPulse(pending, 0, sampleCount, scale)

		sum := 0.0
		for _, sample := range pending {
			if sample < 0 {
				t.Fatalf("%d-sample contact contains negative force %v", sampleCount, sample)
			}
			sum += sample
		}
		if math.Abs(sum-scale) > scale*1e-13 {
			t.Fatalf(
				"%d-sample contact sum = %.16g, want %.16g",
				sampleCount,
				sum,
				scale,
			)
		}
	}
}

// TestCentreStrikeSoundStaysWithTheFundamental: a centre hit excites the
// axisymmetric modes, so the fundamental leads it, and on a tom it goes on leading.
// Recorded 12-inch toms hold theirs for 0.6 to 3.2 s (objective-validation Result 27).
//
// This test used to want the sustain to pass to a higher mode, because a fundamental
// with a T60 of 0.21 s was gone by then. That figure was a snare's. What does move is
// the pitch: it starts sharp and settles on the small-signal fundamental.
func TestCentreStrikeSoundStaysWithTheFundamental(t *testing.T) {
	t.Parallel()

	config := DefaultPhysicalDrum()
	config.Strike.Radius01 = 0
	model, err := NewDoubleHead(config)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Trigger(0.8); err != nil {
		t.Fatal(err)
	}

	// 171 ms, the window in which the pitch falls.
	const fftSize = 8192
	samples := make([]float64, fftSize)
	resonantBecameAudible := false
	for index := range samples {
		output := model.Tick()
		samples[index] = output.Radiated
		// The microphone hears the batter head plus the attack layer, and
		// specifically not the resonant head's own outward radiation — that
		// leaves the far side of the shell and needs a propagation transfer
		// nothing here supplies.
		if output.RawRadiated !=
			output.BatterRawRadiated+output.AttackRawRadiated {
			t.Fatalf(
				"sample %d pickup %v is not the batter radiation %v plus the attack layer %v",
				index,
				output.RawRadiated,
				output.BatterRawRadiated,
				output.AttackRawRadiated,
			)
		}
		if output.ResonantRawRadiated != 0 {
			resonantBecameAudible = true
		}
	}
	if !resonantBecameAudible {
		t.Fatal("resonant head was not dynamically excited")
	}

	pitchHz, err := PitchHz(config, 20)
	if err != nil {
		t.Fatal(err)
	}

	// The upper end is the bend of the slackest recorded 12-inch tom, 365 cents at
	// 30 ms, and is still below the (1,1) at 250 Hz.
	attackHz := strongestSpectralPeakHz(t, samples, config.SampleRateHz, 60, 1_000)
	if attackHz < pitchHz || attackHz > pitchHz*math.Exp2(365.0/1200) {
		t.Errorf("attack peak %.2f Hz, want at most 365 cents above %.2f", attackHz, pitchHz)
	}

	sustain := make([]float64, 32_768)
	for index := range sustain {
		sustain[index] = model.Tick().Radiated
	}

	binHz := config.SampleRateHz / float64(len(sustain))
	sustainHz := strongestSpectralPeakHz(t, sustain, config.SampleRateHz, 60, 1_000)
	t.Logf("fundamental %.2f Hz, attack peak %.2f, sustain peak %.2f", pitchHz, attackHz, sustainHz)
	if math.Abs(sustainHz-pitchHz) > 2*binHz {
		t.Errorf("sustain peak %.2f Hz left the fundamental at %.2f", sustainHz, pitchHz)
	}
}

// TestDefaultSoundKeepsTheFundamentalAudible is the other half of the property
// above. The shipped strike is off centre, so the fundamental is not required to
// lead, but a drum whose fundamental has gone missing has no body at all.
//
// The bound is a regression guard, not a target. The fundamental of the present
// default is the strongest partial; on the drum before it was 9.8 dB down.
func TestDefaultSoundKeepsTheFundamentalAudible(t *testing.T) {
	t.Parallel()

	config := DefaultPhysicalDrum()
	model, err := NewDoubleHead(config)
	if err != nil {
		t.Fatal(err)
	}

	fundamental, ok := model.BatterMode(0)
	if !ok {
		t.Fatal("batter head has no modes")
	}
	if fundamental.AzimuthalOrder != 0 || fundamental.RadialOrder != 1 {
		t.Fatalf(
			"lowest batter mode is (%d,%d), want the (0,1)",
			fundamental.AzimuthalOrder,
			fundamental.RadialOrder,
		)
	}
	if err := model.Trigger(0.8); err != nil {
		t.Fatal(err)
	}

	samples := make([]float64, 8192)
	for index := range samples {
		samples[index] = model.Tick().Radiated
	}

	magnitudes := spectralMagnitudes(t, samples)
	binHz := config.SampleRateHz / float64(len(samples))
	fundamentalBin := int(math.Round(fundamental.FrequencyHz / binHz))
	// One bin either side: the coupled and tension-modulated frequency is close
	// to the analytic one but not identical to it.
	fundamentalMagnitude := 0.0
	for offset := -1; offset <= 1; offset++ {
		fundamentalMagnitude = max(
			fundamentalMagnitude,
			magnitudes[fundamentalBin+offset],
		)
	}

	strongest := 0.0
	for index := max(1, int(60/binHz)); index <= int(1_000/binHz); index++ {
		strongest = max(strongest, magnitudes[index])
	}

	belowStrongestDB := 20 * math.Log10(strongest/fundamentalMagnitude)
	t.Logf(
		"fundamental %.2f Hz sits %.2f dB below the strongest partial",
		fundamental.FrequencyHz,
		belowStrongestDB,
	)
	if belowStrongestDB > 12 {
		t.Fatalf(
			"fundamental is %.2f dB below the strongest partial, want within 12 dB",
			belowStrongestDB,
		)
	}
}

func spectralMagnitudes(t *testing.T, samples []float64) []float64 {
	t.Helper()

	windowed := make([]float64, len(samples))
	for index, sample := range samples {
		windowed[index] = sample * (0.5 - 0.5*math.Cos(
			2*math.Pi*float64(index)/float64(len(samples)-1),
		))
	}

	plan, err := algofft.NewPlanReal64(len(windowed))
	if err != nil {
		t.Fatal(err)
	}
	bins := make([]complex128, plan.SpectrumLen())
	if err := plan.Forward(bins, windowed); err != nil {
		t.Fatal(err)
	}

	magnitudes := make([]float64, len(bins))
	for index, bin := range bins {
		magnitudes[index] = math.Hypot(real(bin), imag(bin))
	}

	return magnitudes
}

func strongestSpectralPeakHz(
	t *testing.T,
	samples []float64,
	sampleRate, minimumHz, maximumHz float64,
) float64 {
	t.Helper()

	for index := range samples {
		samples[index] *= 0.5 - 0.5*math.Cos(
			2*math.Pi*float64(index)/float64(len(samples)-1),
		)
	}

	plan, err := algofft.NewPlanReal64(len(samples))
	if err != nil {
		t.Fatal(err)
	}
	bins := make([]complex128, plan.SpectrumLen())
	if err := plan.Forward(bins, samples); err != nil {
		t.Fatal(err)
	}

	minimumBin := max(1, int(math.Ceil(minimumHz*float64(len(samples))/sampleRate)))
	maximumBin := min(
		len(bins)-1,
		int(math.Floor(maximumHz*float64(len(samples))/sampleRate)),
	)
	strongestBin := minimumBin
	strongestMagnitude := 0.0
	for index := minimumBin; index <= maximumBin; index++ {
		magnitude := math.Hypot(real(bins[index]), imag(bins[index]))
		if magnitude > strongestMagnitude {
			strongestMagnitude = magnitude
			strongestBin = index
		}
	}

	return float64(strongestBin) * sampleRate / float64(len(samples))
}
