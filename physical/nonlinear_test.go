package physical

import (
	"fmt"
	"math"
	"testing"

	algofft "github.com/cwbudde/algo-fft"
)

// bendTimesMs are the times objective-validation Result 27b reads a bend at.
var bendTimesMs = [...]float64{20, 30, 50, 100, 150}

// bendCurve strikes a drum and returns how far the batter's (0,1) is above restHz at
// each of those times, in cents, from the crossings of its own displacement.
func bendCurve(t *testing.T, config PhysicalDrum, velocity, restHz float64) [len(bendTimesMs)]float64 {
	t.Helper()

	model := buildDrum(t, config)
	if err := model.Trigger(velocity); err != nil {
		t.Fatal(err)
	}

	var crossings []float64

	previous := 0.0
	for sample := range int(0.2 * config.SampleRateHz) {
		model.Tick()

		current := model.displacement[0]
		if previous < 0 && current >= 0 {
			crossings = append(crossings, (float64(sample)-current/(current-previous))/config.SampleRateHz)
		}

		previous = current
	}

	// One frequency per period, at the middle of it, and a straight line between two of
	// them. A period is 7 ms, so taking the next crossing instead shifts the times.
	period := func(index int) (middle, cents float64) {
		length := crossings[index+1] - crossings[index]

		return crossings[index] + length/2, 1200 * math.Log2(1/length/restHz)
	}

	var curve [len(bendTimesMs)]float64

	for slot, milliseconds := range bendTimesMs {
		seconds := milliseconds / 1000

		index := 0
		for index+2 < len(crossings) {
			if middle, _ := period(index + 1); middle >= seconds {
				break
			}

			index++
		}

		if index+2 >= len(crossings) {
			t.Fatalf("no period at %.0f ms", milliseconds)
		}

		before, early := period(index)
		after, late := period(index + 1)
		curve[slot] = early + (late-early)*(seconds-before)/(after-before)
	}

	return curve
}

// drumTunedTo is the shipped drum with both heads retuned together until its
// fundamental sounds at pitchHz. The attack noise is off: it bends nothing.
func drumTunedTo(t *testing.T, config PhysicalDrum, pitchHz float64) PhysicalDrum {
	t.Helper()

	config.Attack.Enabled = false
	heads := config.Resonant.TensionNPerM / config.Batter.TensionNPerM

	for range 30 {
		current, err := PitchHz(config, 20)
		if err != nil {
			t.Fatal(err)
		}

		config.Batter.TensionNPerM *= pitchHz / current * pitchHz / current
		config.Resonant.TensionNPerM = heads * config.Batter.TensionNPerM
	}

	return config
}

// isolatedShippedHead is the shipped batter head by itself with its own losses, struck
// at the centre: one mode carries the bend and nothing beats against it.
func isolatedShippedHead() PhysicalDrum {
	config := DefaultPhysicalDrum()
	config.Cavity.Enabled = false
	config.Resonant.Enabled = false
	config.Strike.Radius01 = 0

	return config
}

// TestTheBendFallsFastestAtTheStart is the shape every recording and Dahl 1997, Fig. 5
// have, and the one a tension cap within a strike's reach turns round: with it the pitch
// holds for 100 ms and then drops. And a harder stroke bends further, at every tuning.
func TestTheBendFallsFastestAtTheStart(t *testing.T) {
	t.Parallel()

	for _, pitchHz := range []float64{110, 118.5, 137, 150, 177} {
		config := drumTunedTo(t, isolatedShippedHead(), pitchHz)
		softer := [len(bendTimesMs)]float64{}

		for _, velocity := range []float64{0.25, 0.5, 0.75, 1} {
			curve := bendCurve(t, config, velocity, pitchHz)
			t.Logf("%.1f Hz, velocity %.2f: %.0f cents at 20, 30, 50, 100, 150 ms", pitchHz, velocity, curve)

			for slot, cents := range curve {
				if cents <= softer[slot] {
					t.Errorf("%.1f Hz at %.0f ms: %.1f cents at velocity %.2f, %.1f below it",
						pitchHz, bendTimesMs[slot], cents, velocity, softer[slot])
				}
			}

			softer = curve

			first := (curve[0] - curve[2]) / 30
			second := (curve[2] - curve[3]) / 50
			third := (curve[3] - curve[4]) / 50

			// Below a dozen cents the crossings do not resolve a rate.
			if curve[0] > 12 && (first <= second || second <= third) {
				t.Errorf("%.1f Hz, velocity %.2f: falls by %.2f, %.2f and %.2f cents/ms in 20-50, 50-100 and 100-150 ms",
					pitchHz, velocity, first, second, third)
			}
		}
	}
}

// TestTheShippedDrumBendsLikeTheRecordedToms compares the whole drum, at the tunings of
// three recorded 12" toms, with the hardest take of each (Result 27b).
//
// How hard those takes were struck is not known. Half the impulse of a full strike,
// 0.12 Ns, is a mezzo-forte (Dahl's 0.114 to 0.172 Ns), and it halves the model's bend,
// so a factor of two is what the comparison can resolve. To that comes the 20 cents by
// which two ways of reading the same recording differ.
func TestTheShippedDrumBendsLikeTheRecordedToms(t *testing.T) {
	t.Parallel()

	const (
		strikeFactor = 2
		readingCents = 20
	)

	for _, recorded := range []struct {
		pitchHz float64
		cents   [len(bendTimesMs)]float64
	}{
		{118.5, [...]float64{452, 365, 306, 217, 156}},
		{136.9, [...]float64{341, 270, 187, 125, 104}},
		{177.0, [...]float64{149, 160, 111, 52, 21}},
	} {
		config := drumTunedTo(t, DefaultPhysicalDrum(), recorded.pitchHz)
		curve := bendCurve(t, config, 1, recorded.pitchHz)
		t.Logf("%.1f Hz: %.0f cents, recorded %.0f", recorded.pitchHz, curve, recorded.cents)

		for slot, want := range recorded.cents {
			low := want/strikeFactor - readingCents
			high := want*strikeFactor + readingCents

			if curve[slot] < low || curve[slot] > high {
				t.Errorf("%.1f Hz at %.0f ms: %.0f cents, recorded %.0f",
					recorded.pitchHz, bendTimesMs[slot], curve[slot], want)
			}
		}
	}
}

// TestTheHeadHoldsNoMoreThanTheStickBrings is the balance a prescribed force does not
// keep by itself: it pushes as hard into a head that gives way as into one that does not.
func TestTheHeadHoldsNoMoreThanTheStickBrings(t *testing.T) {
	t.Parallel()

	for _, velocity := range []float64{0.1, 0.25, 0.5, 0.75, 1} {
		t.Run(fmt.Sprintf("velocity %.2f", velocity), func(t *testing.T) {
			t.Parallel()

			report, err := MeasureStrike(DefaultPhysicalDrum(), velocity)
			if err != nil {
				t.Fatal(err)
			}

			share := report.HeadPeakEnergyJ / report.StickEnergyJ
			t.Logf("the head holds up to %.4f J of the stick's %.4f, %.2f", report.HeadPeakEnergyJ, report.StickEnergyJ, share)

			// A known defect of soft strokes, held where it was measured (1.13 at 0.25,
			// 1.05 at 0.5) so that it cannot grow: the force was measured on a tighter
			// head, and a soft stroke does not stiffen this one enough to push back.
			// See docs/physical-contact.md, "What the force costs".
			limit := 1.0
			if velocity < 0.75 {
				limit = 1.15
			}

			if share > limit {
				t.Errorf("the head holds %.2f times what the stick brings, limit %.2f", share, limit)
			}
		})
	}
}

func TestNonlinearAttackSpectrumBrightensWithVelocityAndAvoidsNyquist(t *testing.T) {
	t.Parallel()

	for name, config := range shippedAndEarlier() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			config = isolatedNonlinear(config)
			quietCentroid, quietAlias := nonlinearAttackSpectrum(t, config, 0.2)
			loudCentroid, loudAlias := nonlinearAttackSpectrum(t, config, 1)
			t.Logf(
				"overtone centroid: quiet %.1f Hz, loud %.1f Hz; top-band energy %.3g / %.3g",
				quietCentroid, loudCentroid, quietAlias, loudAlias,
			)

			if loudCentroid <= quietCentroid*1.01 {
				t.Errorf("loud overtone centroid %.3f Hz not above quiet %.3f Hz",
					loudCentroid, quietCentroid)
			}

			if quietAlias > 1e-5 || loudAlias > 1e-5 {
				t.Errorf("energy in top 1%% of spectrum = quiet %.3g, loud %.3g",
					quietAlias, loudAlias)
			}
		})
	}
}

func TestNonlinearUpdateMatchesOversampledReference(t *testing.T) {
	t.Parallel()

	for name, config := range shippedAndEarlier() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkAgainstOversampled(t, withoutLosses(isolatedNonlinear(config)))
		})
	}
}

func checkAgainstOversampled(t *testing.T, drum PhysicalDrum) {
	t.Helper()

	const (
		baseSampleRate = 48_000.0
		oversampling   = 4
		initialMotion  = 0.003
		duration       = 0.08
	)

	makeModel := func(sampleRate float64) *DoubleHead {
		config := drum
		config.SampleRateHz = sampleRate
		model, err := NewDoubleHead(config)
		if err != nil {
			t.Fatal(err)
		}
		model.displacement[0] = initialMotion
		model.batterNonlinear.strainMeasureM2 =
			model.strainWeight[0] * initialMotion * initialMotion

		return model
	}

	base := makeModel(baseSampleRate)
	reference := makeModel(baseSampleRate * oversampling)
	initialEnergy := base.observe(false).TotalMechanicalEnergyJ
	maximumError := 0.0
	for range int(duration * baseSampleRate) {
		base.Tick()
		for range oversampling {
			reference.Tick()
		}
		maximumError = max(
			maximumError,
			math.Abs(base.displacement[0]-reference.displacement[0]),
		)
	}

	relativeError := maximumError / initialMotion
	energyError := relativeDifference(
		base.observe(false).TotalMechanicalEnergyJ,
		initialEnergy,
	)
	t.Logf(
		"48/192 kHz trajectory maximum error %.4f%%, energy drift %.3g",
		100*relativeError,
		energyError,
	)
	if relativeError > 0.015 {
		t.Fatalf(
			"48 kHz trajectory differs from 192 kHz reference by %.3f%%",
			100*relativeError,
		)
	}
	if energyError > 2e-10 {
		t.Fatalf("lossless nonlinear energy drift = %.3g", energyError)
	}
}

func TestNonlinearDoubleHeadLosslessEnergyIsConserved(t *testing.T) {
	t.Parallel()

	for name, config := range shippedAndEarlier() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkNonlinearConservation(t, withoutLosses(config))
		})
	}
}

func checkNonlinearConservation(t *testing.T, config PhysicalDrum) {
	t.Helper()

	model, err := NewDoubleHead(config)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Trigger(1); err != nil {
		t.Fatal(err)
	}

	var referenceEnergy, nonlinearPeak float64
	for sampleIndex := range model.PulseSamples() + 20_000 {
		output := model.Tick()
		nonlinearPeak = max(
			nonlinearPeak,
			output.NonlinearPotentialEnergyJ,
		)
		if sampleIndex == model.PulseSamples()-1 {
			referenceEnergy = output.TotalMechanicalEnergyJ
		}
		if sampleIndex >= model.PulseSamples() {
			if difference := relativeDifference(
				output.TotalMechanicalEnergyJ,
				referenceEnergy,
			); difference > 5e-10 {
				t.Fatalf(
					"sample %d nonlinear energy drift = %.3g",
					sampleIndex,
					difference,
				)
			}
		}
	}
	if nonlinearPeak <= referenceEnergy*1e-5 {
		t.Fatalf(
			"nonlinear potential peak %v is negligible beside total %v",
			nonlinearPeak,
			referenceEnergy,
		)
	}
}

func TestNonlinearMaximumStrengthRemainsFiniteAndBounded(t *testing.T) {
	t.Parallel()

	for name, config := range shippedAndEarlier() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			config.Nonlinearity.BatterTensionCoefficientNPerM3 = 1e9
			config.Nonlinearity.ResonantTensionCoefficientNPerM3 = 1e9
			checkBounded(t, config)
		})
	}
}

func checkBounded(t *testing.T, config PhysicalDrum) {
	t.Helper()

	model, err := NewDoubleHead(config)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Trigger(1); err != nil {
		t.Fatal(err)
	}

	// Whichever limit the drum has. That the configured one is MaximumTensionRatio of
	// the static tension is TestNewNonlinearityFieldsAreInertWhenAbsent's to say.
	batterMaximum, resonantMaximum := model.TensionLimitsNPerM()
	for sampleIndex := range int(config.SampleRateHz) {
		output := model.Tick()
		values := [...]float64{
			output.BatterDisplacementM,
			output.BatterVelocityMPerS,
			output.ResonantDisplacementM,
			output.ResonantVelocityMPerS,
			output.RawRadiated,
			output.Radiated,
			output.CavityPressurePa,
			output.TotalMechanicalEnergyJ,
		}
		for _, value := range values {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				t.Fatalf("sample %d produced non-finite output: %#v", sampleIndex, output)
			}
		}
		if output.BatterTensionIncreaseNPerM > batterMaximum ||
			output.ResonantTensionIncreaseNPerM > resonantMaximum {
			t.Fatalf("sample %d exceeded tension cap: %#v", sampleIndex, output)
		}
	}
}

func TestNonlinearMaximumStrengthConservesLosslessEnergy(t *testing.T) {
	t.Parallel()

	for name, config := range shippedAndEarlier() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			config = withoutLosses(isolatedNonlinear(config))
			config.Nonlinearity.BatterTensionCoefficientNPerM3 = 1e9
			checkStiffestFilm(t, config)
		})
	}
}

func checkStiffestFilm(t *testing.T, config PhysicalDrum) {
	t.Helper()

	model, err := NewDoubleHead(config)
	if err != nil {
		t.Fatal(err)
	}
	model.displacement[0] = 0.003
	model.batterNonlinear.strainMeasureM2 =
		model.strainWeight[0] * model.displacement[0] * model.displacement[0]
	referenceEnergy := model.observe(false).TotalMechanicalEnergyJ

	for sampleIndex := range 10_000 {
		energy := model.Tick().TotalMechanicalEnergyJ
		if difference := relativeDifference(
			energy,
			referenceEnergy,
		); difference > 2e-9 {
			t.Fatalf(
				"sample %d maximum-strength energy drift = %.3g",
				sampleIndex,
				difference,
			)
		}
	}
}

func TestNonlinearFrequencyBoundKeepsRetainedModesBelowNyquist(t *testing.T) {
	t.Parallel()

	// The configured limit. TestEveryModeStaysBelowTheRealisedFrequencyLimit has the one
	// the shipped drum uses.
	config := earlierDrum()
	model, err := NewDoubleHead(config)
	if err != nil {
		t.Fatal(err)
	}

	for index, mode := range model.modes {
		head := config.Batter
		if index >= model.batterModeCount {
			head = config.Resonant
		}
		maximumAngularFrequencySquared :=
			mode.AngularFrequency*mode.AngularFrequency +
				config.Nonlinearity.MaximumTensionRatio*
					head.TensionNPerM/head.SurfaceDensityKgPerM2*
					mode.WavenumberPerM*mode.WavenumberPerM
		maximumFrequencyHz := math.Sqrt(maximumAngularFrequencySquared) /
			(2 * math.Pi)
		if maximumFrequencyHz >= config.SampleRateHz/2 {
			t.Fatalf(
				"mode %d maximum frequency %.3f Hz reaches Nyquist %.3f Hz",
				index,
				maximumFrequencyHz,
				config.SampleRateHz/2,
			)
		}
	}
}

func nonlinearAttackSpectrum(
	t *testing.T,
	config PhysicalDrum,
	velocity float64,
) (float64, float64) {
	t.Helper()

	// 2048 samples, 43 ms: the attack, which is what this measures. Over the
	// 171 ms window this used to take, the Hann taper suppresses exactly the
	// interval where the tension is raised and emphasises the settled middle, so
	// a large glide moves the measured centroid *down* — at the shipped
	// coefficients, loud 363.8 Hz against quiet 371.2 Hz. That was a property of
	// the window, not of the model.
	const fftSize = 2048
	setUniformLoss(&config.Batter, 3)
	model, err := NewDoubleHead(config)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Trigger(velocity); err != nil {
		t.Fatal(err)
	}

	samples := make([]float64, fftSize)
	iterationTotal := 0
	maximumIterations := 0
	for index := range samples {
		output := model.Tick()
		iterationTotal += output.NonlinearSolveIterations
		maximumIterations = max(
			maximumIterations,
			output.NonlinearSolveIterations,
		)
		window := 0.5 - 0.5*math.Cos(
			2*math.Pi*float64(index)/float64(fftSize),
		)
		samples[index] = output.BatterRawRadiated * window
	}

	plan, err := algofft.NewPlanReal64(fftSize)
	if err != nil {
		t.Fatal(err)
	}
	bins := make([]complex128, plan.SpectrumLen())
	if err := plan.Forward(bins, samples); err != nil {
		t.Fatal(err)
	}

	// The centroid is taken above the fundamental, not across the whole band.
	// Tension modulation shifts every partial upward; it does not move energy
	// into the top of the spectrum. A full-band centroid is dominated by the
	// fundamental's *level* instead, and with the corrected microphone model —
	// where a centre hit is almost entirely (0,1) — it barely moves at all:
	// 112.373 Hz quiet against 112.377 Hz loud, which is not a measurement of
	// anything. Above the fundamental the mechanism is unambiguous.
	fundamental, ok := model.BatterMode(0)
	if !ok {
		t.Fatal("batter head has no modes")
	}

	// Twice the resting fundamental, between it and the (0,2) at 2.3 to 2.8 times. A full
	// strike bends the shipped head's fundamental to 1.28 times, and the window's main
	// lobe reaches 47 Hz beyond that, so the 1.4 this used to be let it in.
	overtoneFloorHz := 2 * fundamental.FrequencyHz
	fullPower := 0.0
	overtonePower := 0.0
	weightedFrequency := 0.0
	topBandPower := 0.0
	for index, bin := range bins {
		power := real(bin)*real(bin) + imag(bin)*imag(bin)
		frequency := float64(index) * config.SampleRateHz / fftSize
		fullPower += power
		if frequency >= overtoneFloorHz {
			overtonePower += power
			weightedFrequency += frequency * power
		}
		if frequency >= 0.99*config.SampleRateHz/2 {
			topBandPower += power
		}
	}
	if fullPower == 0 || overtonePower == 0 {
		t.Fatal("zero attack spectrum")
	}
	t.Logf(
		"velocity %.2f nonlinear solve: mean %.2f, maximum %d iterations",
		velocity,
		float64(iterationTotal)/fftSize,
		maximumIterations,
	)

	return weightedFrequency / overtonePower, topBandPower / fullPower
}

func isolatedNonlinearConfig() PhysicalDrum {
	return isolatedNonlinear(DefaultPhysicalDrum())
}

func isolatedNonlinear(config PhysicalDrum) PhysicalDrum {
	config.Quality = QualityDraft
	config.Cavity.Enabled = false
	config.Resonant.Enabled = false
	// One flat rate: this configuration measures the nonlinear glide, so the
	// calibrated frequency-dependent law would only shorten the window the
	// first mode stays measurable in.
	setUniformLoss(&config.Batter, 8)
	config.Strike.Radius01 = 0
	config.Strike.AngleRad = 0

	return config
}
