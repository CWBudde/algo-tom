package physical

import (
	"math"
	"slices"
	"testing"
)

// silenceLosses removes every loss channel a head has. Tests that check the
// conservative core — exact state transitions, energy exchange, the passive
// cavity solve, the discrete-gradient nonlinear update — need a genuinely
// lossless configuration, and missing one channel turns an energy-conservation
// assertion into an unexplained slow drift. Two channels are not the head's and
// must be silenced beside this: AirLoad.RadiationScale and Cavity.LossPerSecond.
func silenceLosses(head *Head) {
	head.Loss0PerSecond = 0
	head.Loss1MPerSecond = 0
	head.Loss2M2PerSecond = 0
	head.RadiationLossPerSecond = 0
	head.ModeDecayCorrections = nil
}

// setUniformLoss silences the frequency-dependent channels and leaves one flat
// decay rate, for tests that want a known, mode-independent envelope.
func setUniformLoss(head *Head, ratePerSecond float64) {
	silenceLosses(head)
	head.Loss0PerSecond = ratePerSecond
}

// modeByOrder finds one retained mode by its (m,n) index. Non-axisymmetric
// modes return whichever orientation comes first; their decay rates are equal.
func modeByOrder(modes []Mode, azimuthalOrder, radialOrder int) (Mode, bool) {
	for _, mode := range modes {
		if mode.AzimuthalOrder == azimuthalOrder &&
			mode.RadialOrder == radialOrder {
			return mode, true
		}
	}

	return Mode{}, false
}

func t60Milliseconds(decayRatePerSecond float64) float64 {
	return 1000 * math.Log(1000) / decayRatePerSecond
}

// The constant-Q window the v0.2.0 loss law was calibrated to hold.
//
// Package-level rather than local to the test below, because
// damping_band_test.go derives its own tolerance from this window: the shape
// budget the mode table is allowed is exactly the shape budget the rendered
// measurement must be read against, and two copies of it would drift.
const (
	targetZeta           = 0.0072
	targetZetaLowFactor  = 0.9
	targetZetaHighFactor = 1.35
)

// TestLoss1HoldsConstantQAcrossTheBank pins what the k¹ term does to a whole bank:
// one fraction of critical damping for every mode. The drum of v0.2.0 was built on
// that law alone, but for the (0,1), which it corrected separately.
//
// It is not how a tom decays. See TestDefaultDampingAboveOneKilohertzIsARecordedToms
// for the size and TestDefaultFundamentalRingsAsLongAsRecordedOnes for the (0,1).
func TestLoss1HoldsConstantQAcrossTheBank(t *testing.T) {
	t.Parallel()

	config := earlierDrum()
	modes, err := generateHeadModes(config, config.Batter)
	if err != nil {
		t.Fatal(err)
	}

	for _, mode := range modes {
		if mode.AzimuthalOrder == 0 && mode.RadialOrder == 1 {
			continue
		}

		zeta := mode.DecayRatePerSecond / mode.AngularFrequency
		if zeta < targetZeta*targetZetaLowFactor || zeta > targetZeta*targetZetaHighFactor {
			t.Errorf(
				"mode (%d,%d) at %.1f Hz: zeta = %.4f, want %.3f within [%g,%g]x",
				mode.AzimuthalOrder,
				mode.RadialOrder,
				mode.FrequencyHz,
				zeta,
				targetZeta,
				targetZetaLowFactor,
				targetZetaHighFactor,
			)
		}
	}
}

// Slopes of T60 against frequency in the six recorded sets of one 12-inch tom, four
// tunings and two strike positions, as the median over all pairs of partials.
const (
	recordedDecaySlopeSteep = -1.15
	recordedDecaySlopeFlat  = -0.73
)

// TestDefaultDampingAboveOneKilohertzIsARecordedToms holds the size of the film loss.
// Radiation is small up there, so it shows on its own: 611 recorded partials above
// 1 kHz have a median zeta of 0.21 % and none exceeds 0.62 %, and the medians of the
// 12-inch sets run from 0.14 to 0.31 % (Result 27a).
func TestDefaultDampingAboveOneKilohertzIsARecordedToms(t *testing.T) {
	t.Parallel()

	modes, err := GenerateModes(DefaultPhysicalDrum())
	if err != nil {
		t.Fatal(err)
	}

	var zetas []float64

	for _, mode := range modes {
		if mode.FrequencyHz > 1000 {
			zetas = append(zetas, 100*mode.DecayRatePerSecond/mode.AngularFrequency)
		}
	}

	slices.Sort(zetas)

	median, largest := zetas[len(zetas)/2], zetas[len(zetas)-1]
	t.Logf("%d modes above 1 kHz: median zeta %.3f %%, largest %.3f %%", len(zetas), median, largest)

	if median < 0.14 || median > 0.31 {
		t.Errorf("median zeta %.3f %%, the recorded 12-inch sets have 0.14 to 0.31", median)
	}

	if largest > 0.62 {
		t.Errorf("largest zeta %.3f %%, no recorded partial exceeds 0.62", largest)
	}
}

// TestDefaultDampingFallsWithFrequencyAsRecorded reads the shape of the decay the way
// it was read off the recordings, over all partials and with the fundamental in. A bank
// damped at one uniform rate has slope 0.
func TestDefaultDampingFallsWithFrequencyAsRecorded(t *testing.T) {
	t.Parallel()

	modes, err := GenerateModes(DefaultPhysicalDrum())
	if err != nil {
		t.Fatal(err)
	}

	var slopes []float64

	for first, low := range modes {
		for _, high := range modes[first+1:] {
			// The two members of a split pair say nothing about a slope.
			if high.FrequencyHz > 1.01*low.FrequencyHz {
				slopes = append(slopes, math.Log(low.DecayRatePerSecond/high.DecayRatePerSecond)/
					math.Log(high.FrequencyHz/low.FrequencyHz))
			}
		}
	}

	slices.Sort(slopes)

	slope := slopes[len(slopes)/2]
	t.Logf("T60 falls as f^%.2f", slope)

	if slope < recordedDecaySlopeSteep || slope > recordedDecaySlopeFlat {
		t.Errorf("T60 falls as f^%.2f, recorded 12-inch sets as f^%.2f to f^%.2f",
			slope, recordedDecaySlopeFlat, recordedDecaySlopeSteep)
	}
}

// TestDefaultFundamentalRingsAsLongAsRecordedOnes replaces a claim that did not hold: a
// fundamental that dies first, in 0.21 s, was measured on a snare. A 12-inch tom rings
// at its fundamental for 2.8 s at 137 Hz and for 1.1 s at 177 Hz (Result 27b), and
// the shipped 150 Hz lies between.
//
// What does die fast is the other (0,1). There the heads move against each other and
// push the air out like a loudspeaker; the low partials of recorded toms that could be
// it last 0.24 to 0.29 s.
func TestDefaultFundamentalRingsAsLongAsRecordedOnes(t *testing.T) {
	t.Parallel()

	model := buildDrum(t, DefaultPhysicalDrum())
	branches := linearModes(t, model, 0, 2)
	fundamental, breathing := branches[0], branches[1]
	t.Logf("%.1f Hz rings %.2f s, %.1f Hz rings %.2f s",
		fundamental.hz, fundamental.t60(), breathing.hz, breathing.t60())

	// Opposite signs of the flow out of the shell cancel when the heads move together.
	if fundamental.batterFlow*fundamental.resonantFlow >= 0 ||
		breathing.batterFlow*breathing.resonantFlow <= 0 {
		t.Fatal("the lower (0,1) is not the one in which the heads move together")
	}

	if t60 := fundamental.t60(); t60 < 1 || t60 > 2.5 {
		t.Errorf("the fundamental rings %.2f s, want 1 to 2.5", t60)
	}

	if t60 := breathing.t60(); t60 > 0.3 {
		t.Errorf("the heads moving apart ring %.2f s, want at most 0.3", t60)
	}

	// And the engine renders what the eigenvalues say, at a full strike too.
	for _, velocity := range []float64{0.05, 1} {
		model.Reset()

		if err := model.Trigger(velocity); err != nil {
			t.Fatal(err)
		}

		signal := make([]float64, int(bandRenderSeconds*model.Config().SampleRateHz))
		model.Render(signal)

		rendered := bandT60(t, signal, fundamental.hz, model.Config().SampleRateHz)
		if math.Abs(rendered/fundamental.t60()-1) > 0.05 {
			t.Errorf("velocity %.2f renders a fundamental of %.2f s, the linear drum has %.2f",
				velocity, rendered, fundamental.t60())
		}
	}
}

// TestTheFrequencyTiltCannotMakeAModeRingForever covers D.TILT at 0, which removes the
// k¹ and k² terms and leaves a mode that does not radiate with Loss0 alone. That is what
// Loss0 is for: 0.5 /s is 13.8 s for the bare film, and the air the (3,1) and (4,1)
// carry stretches it by a sixth, to 15.9 s.
func TestTheFrequencyTiltCannotMakeAModeRingForever(t *testing.T) {
	t.Parallel()

	config := DefaultPhysicalDrum()
	for _, head := range []*Head{&config.Batter, &config.Resonant} {
		head.Loss1MPerSecond = 0
		head.Loss2M2PerSecond = 0
	}

	model := buildDrum(t, config)
	heads := make(map[int]int)

	for _, mode := range model.modes {
		if mode.Orientation == OrientationCosine {
			heads[mode.AzimuthalOrder]++
		}
	}

	longest := 0.0

	for order, count := range heads {
		for _, mode := range linearModes(t, model, order, count) {
			longest = max(longest, mode.t60())

			if mode.t60() > 16 {
				t.Errorf("order %d at %.1f Hz rings %.1f s", order, mode.hz, mode.t60())
			}
		}
	}

	t.Logf("the longest mode rings %.1f s", longest)
}

// TestModalDecayLawIsSeparableByTerm keeps the three coefficients individually
// meaningful, so calibration can attribute a change to a cause.
func TestModalDecayLawIsSeparableByTerm(t *testing.T) {
	t.Parallel()

	const wavenumber = 20.0

	head := Head{Loss0PerSecond: 2}
	if got := ModalDecayRatePerSecond(head, wavenumber); got != 2 {
		t.Errorf("d0 only = %v, want 2", got)
	}

	head = Head{Loss1MPerSecond: 0.5}
	if got := ModalDecayRatePerSecond(head, wavenumber); got != 10 {
		t.Errorf("d1 only = %v, want 10", got)
	}

	head = Head{Loss2M2PerSecond: 0.25}
	if got := ModalDecayRatePerSecond(head, wavenumber); got != 100 {
		t.Errorf("d2 only = %v, want 100", got)
	}

	head = Head{Loss0PerSecond: 2, Loss1MPerSecond: 0.5, Loss2M2PerSecond: 0.25}
	if got := ModalDecayRatePerSecond(head, wavenumber); got != 112 {
		t.Errorf("combined = %v, want 112", got)
	}
}

// TestLoss1ProducesConstantQOnAnIdealMembrane checks the identity behind Loss1: on a
// membrane where ω = c·k, and with no air to carry, choosing d1 = ζ·c makes ζ exactly
// frequency-independent.
func TestLoss1ProducesConstantQOnAnIdealMembrane(t *testing.T) {
	t.Parallel()

	config := earlierDrum()
	head := config.Batter
	silenceLosses(&head)

	const zeta = 0.011
	waveSpeed := math.Sqrt(head.TensionNPerM / head.SurfaceDensityKgPerM2)
	head.Loss1MPerSecond = zeta * waveSpeed
	// Bending stiffness lifts ω above c·k, and the asymmetry split moves ω
	// without moving k, so the identity is exact only for the ideal membrane.
	head.BendingStiffnessNM = 0
	head.TensionAsymmetry = TensionAsymmetry{}

	modes, err := generateHeadModes(config, head)
	if err != nil {
		t.Fatal(err)
	}

	for _, mode := range modes {
		got := mode.DecayRatePerSecond / mode.AngularFrequency
		if math.Abs(got-zeta) > 1e-9 {
			t.Fatalf(
				"mode (%d,%d) at %.1f Hz: zeta = %.12f, want %.12f",
				mode.AzimuthalOrder,
				mode.RadialOrder,
				mode.FrequencyHz,
				got,
				zeta,
			)
		}
	}
}

// TestTheLongestRingingModeIsTheLowestUncorrectedOne states the shape of the v0.2.0
// loss law as a property, because PLAN item N3 named the wrong mode for its defect.
//
// There γ is monotone in k — d0 + d1k + d2k² plus a radiation term that is small
// everywhere — with exactly one exception, the (0,1) correction. So the mode that rings
// longest is forced: it is the lowest-wavenumber mode the correction table does not
// name, the (1,1), and no value of DAMP or D.TILT moves it, because both scale the
// whole law. N3's instance, a mode at 186 Hz with a T60 of 1.81 s, is that (1,1) at a
// fitted config, and not the (0,1) doublet it proposed to damp.
//
// The default has no correction, and with radiation computed the law is not monotone.
func TestTheLongestRingingModeIsTheLowestUncorrectedOne(t *testing.T) {
	t.Parallel()

	config := earlierDrum()

	modes, err := generateHeadModes(config, config.Batter)
	if err != nil {
		t.Fatal(err)
	}

	longest, lowestUncorrected := modes[0], Mode{WavenumberPerM: math.Inf(1)}

	for _, mode := range modes {
		if mode.DecayRatePerSecond < longest.DecayRatePerSecond {
			longest = mode
		}

		if mode.DecayCorrectionPerSecond == 0 && mode.WavenumberPerM < lowestUncorrected.WavenumberPerM {
			lowestUncorrected = mode
		}
	}

	if longest.AzimuthalOrder != lowestUncorrected.AzimuthalOrder ||
		longest.RadialOrder != lowestUncorrected.RadialOrder {
		t.Errorf("longest-ringing mode is (%d,%d) at %.1f Hz but the lowest uncorrected "+
			"mode is (%d,%d) at %.1f Hz: the loss law is no longer monotone in k plus "+
			"one correction, and N3's analysis needs redoing",
			longest.AzimuthalOrder, longest.RadialOrder, longest.FrequencyHz,
			lowestUncorrected.AzimuthalOrder, lowestUncorrected.RadialOrder,
			lowestUncorrected.FrequencyHz)
	}

	if longest.AzimuthalOrder != 1 || longest.RadialOrder != 1 {
		t.Errorf("longest-ringing mode is (%d,%d) at %.1f Hz, want the (1,1)",
			longest.AzimuthalOrder, longest.RadialOrder, longest.FrequencyHz)
	}

	fundamental, ok := modeByOrder(modes, 0, 1)
	if !ok {
		t.Fatal("no (0,1) mode retained")
	}

	// And the doublet N3 prescribed damping is already the most heavily damped
	// mode in the bank, by the correction rather than by the law.
	if fundamental.DecayCorrectionPerSecond <= fundamental.StructuralDecayPerSecond {
		t.Errorf("(0,1) correction %.2f /s against a structural rate of %.2f /s: the "+
			"premise that the fundamental is under-damped is back",
			fundamental.DecayCorrectionPerSecond, fundamental.StructuralDecayPerSecond)
	}

	t.Logf("longest (%d,%d) at %.1f Hz, T60 %.0f ms; (0,1) at %.1f Hz, T60 %.0f ms",
		longest.AzimuthalOrder, longest.RadialOrder, longest.FrequencyHz,
		t60Milliseconds(longest.DecayRatePerSecond),
		fundamental.FrequencyHz, t60Milliseconds(fundamental.DecayRatePerSecond))
}
