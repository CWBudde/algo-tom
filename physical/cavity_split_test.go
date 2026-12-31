package physical

import (
	"math"
	"testing"

	algofft "github.com/cwbudde/algo-fft"
)

// What two-headed drums measure, as ratios of their own lines, which no assumption
// about film or geometry enters.
//
// The two (0,1) branches: 240 and 366 Hz, 1.53 (Wagner 2006, Table 4.3, 14x5 in snare);
// 182 and 330, 1.81 (Rossing's snare, in Gough 2007, Fig. 15.119); 101 and 191, 1.89
// (Bork & Meyer's 32 cm tom, in Fletcher & Rossing). The 1.16 this file used to ask for
// is Fischer's 186 and 215 Hz, one head against two and not two branches of one drum.
//
// The (1,1) line over the lower (0,1): the ten tunings of a 12x9 in tom in Richardson
// 2010, Table 6.5, run from 1.32 to 1.76 for the batter head.
const (
	smallestBranchRatio = 1.53
	largestBranchRatio  = 1.89

	smallestDipoleRatio = 1.32
	largestDipoleRatio  = 1.76
)

// spectralPeak is one local maximum of a rendered spectrum, in dB relative to
// the strongest peak in the analysed band.
type spectralPeak struct {
	frequencyHz float64
	levelDB     float64
}

// centreHitPeaks renders a dead-centre strike and returns its spectral peaks
// below limitHz.
//
// The strike has to be central: an offset hit excites the (1,1) pair, which is
// louder than either (0,1) branch and would bury the doublet this file is about.
// Only axisymmetric modes have non-zero swept area, so a central hit isolates
// exactly the modes the cavity couples.
func centreHitPeaks(t *testing.T, config PhysicalDrum, limitHz float64) []spectralPeak {
	t.Helper()

	config.Strike.Radius01 = 0
	model, err := NewDoubleHead(config)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Trigger(0.8); err != nil {
		t.Fatal(err)
	}

	// 341 ms at 48 kHz: 2.9 Hz resolution, enough to separate branches that sit
	// 17 Hz apart, and long enough to cover the fundamental's decay.
	const fftSize = 16_384
	samples := make([]float64, fftSize)
	for index := range samples {
		samples[index] = model.Tick().Radiated * (0.5 - 0.5*math.Cos(
			2*math.Pi*float64(index)/float64(fftSize-1),
		))
	}

	plan, err := algofft.NewPlanReal64(fftSize)
	if err != nil {
		t.Fatal(err)
	}
	bins := make([]complex128, plan.SpectrumLen())
	if err := plan.Forward(bins, samples); err != nil {
		t.Fatal(err)
	}

	binHz := config.SampleRateHz / fftSize
	limitBin := min(len(bins)-1, int(limitHz/binHz))
	magnitude := make([]float64, limitBin+1)
	strongest := 0.0
	for index := range magnitude {
		magnitude[index] = math.Hypot(real(bins[index]), imag(bins[index]))
		strongest = math.Max(strongest, magnitude[index])
	}
	if strongest == 0 {
		t.Fatal("central strike produced no radiated output")
	}

	// Start at 60 Hz. The lowest mode of either head is above 100 Hz and the
	// pickup high-passes at 35 Hz, so the residue of the strike pulse in between
	// is not modal content and must not be mistaken for a branch.
	var peaks []spectralPeak
	for index := max(2, int(60/binHz)); index < limitBin; index++ {
		if magnitude[index] <= magnitude[index-1] || magnitude[index] < magnitude[index+1] {
			continue
		}
		if 20*math.Log10(magnitude[index]/strongest) < -40 {
			continue
		}
		peaks = append(peaks, spectralPeak{
			frequencyHz: float64(index) * binHz,
			levelDB:     20 * math.Log10(magnitude[index]/strongest),
		})
	}
	return peaks
}

// TestTheShippedDoubletIsThatOfATwoHeadedDrum holds the shipped drum to those ratios.
// air_load_drums_test.go predicts the published drums themselves; this says the default
// is a drum of their kind. It also has the (1,1) between the two branches, as Wagner's
// and Bork & Meyer's do.
func TestTheShippedDoubletIsThatOfATwoHeadedDrum(t *testing.T) {
	t.Parallel()

	branches := func(stiffnessScale float64) (lower, upper, dipole float64) {
		config := DefaultPhysicalDrum()
		config.Cavity.StiffnessScale = stiffnessScale
		model := buildDrum(t, config)
		doublet := linearModes(t, model, 0, 2)

		return doublet[0].hz, doublet[1].hz, linearModes(t, model, 1, 1)[0].hz
	}

	lower, upper, dipole := branches(DefaultPhysicalDrum().Cavity.StiffnessScale)
	t.Logf("(0,1) at %.1f and %.1f Hz, ratio %.3f; (1,1) at %.1f Hz, ratio %.3f",
		lower, upper, upper/lower, dipole, dipole/lower)

	if ratio := upper / lower; ratio < smallestBranchRatio || ratio > largestBranchRatio {
		t.Errorf("branch ratio %.3f, measured drums have %.2f to %.2f",
			ratio, smallestBranchRatio, largestBranchRatio)
	}

	if ratio := dipole / lower; ratio < smallestDipoleRatio || ratio > largestDipoleRatio {
		t.Errorf("(1,1) at %.3f of the fundamental, the measured tom has %.2f to %.2f",
			ratio, smallestDipoleRatio, largestDipoleRatio)
	}

	if dipole <= lower || dipole >= upper {
		t.Errorf("(1,1) at %.1f Hz is not between the branches at %.1f and %.1f", dipole, lower, upper)
	}

	// The control: the spring the drum had while the target was 1.16.
	if lower, upper, _ := branches(0.083); upper/lower >= smallestBranchRatio {
		t.Errorf("a scale of 0.083 also gives a ratio of %.3f, so the ratio decides nothing", upper/lower)
	}
}

// TestACentreStrokeLeavesTheTwoOneRegionClear guards the audible side: a centre stroke
// cannot excite the (2,1), so a loud partial in its place would be a branch of the
// doublet or of the (0,2) that masks it in every other stroke.
func TestACentreStrokeLeavesTheTwoOneRegionClear(t *testing.T) {
	t.Parallel()

	config := DefaultPhysicalDrum()
	pair := linearModes(t, buildDrum(t, config), 2, 2)

	for _, peak := range centreHitPeaks(t, config, 700) {
		if peak.frequencyHz < 0.95*pair[0].hz || peak.frequencyHz > 1.05*pair[1].hz {
			continue
		}

		if peak.levelDB > -10 {
			t.Errorf("partial at %.1f Hz is only %.1f dB down beside the (2,1) at %.1f and %.1f Hz",
				peak.frequencyHz, peak.levelDB, pair[0].hz, pair[1].hz)
		}
	}
}

// TestCavityStiffnessScaleScalesBulkStiffness pins the field's meaning: it is a
// factor on rho*c^2/V, and zero is the same uncoupled limit as a disabled
// cavity.
func TestCavityStiffnessScaleScalesBulkStiffness(t *testing.T) {
	t.Parallel()

	config := DefaultPhysicalDrum()
	config.Cavity.StiffnessScale = 1
	rigid, err := NewDoubleHead(config)
	if err != nil {
		t.Fatal(err)
	}

	expected := config.Cavity.AirDensityKgPerM3 *
		config.Cavity.SoundSpeedMPerS * config.Cavity.SoundSpeedMPerS /
		rigid.CavityVolumeM3()
	if relativeDifference(rigid.CavityBulkStiffnessPaPerM3(), expected) > 1e-12 {
		t.Fatalf(
			"unscaled bulk stiffness = %g, want rho*c^2/V = %g",
			rigid.CavityBulkStiffnessPaPerM3(), expected,
		)
	}

	for _, scale := range []float64{0, 0.04, 0.5} {
		scaled := config
		scaled.Cavity.StiffnessScale = scale
		model, err := NewDoubleHead(scaled)
		if err != nil {
			t.Fatal(err)
		}
		want := scale * expected
		if math.Abs(model.CavityBulkStiffnessPaPerM3()-want) > 1e-9*expected {
			t.Fatalf(
				"scale %g gave bulk stiffness %g, want %g",
				scale, model.CavityBulkStiffnessPaPerM3(), want,
			)
		}
	}
}
