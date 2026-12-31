package physical

import (
	"encoding/json"
	"errors"
	"math"
	"math/rand"
	"strings"
	"testing"
)

// frozenFilmConfig is a drum with neither of the two new settings, whatever the
// default is.
func frozenFilmConfig() PhysicalDrum {
	config := DefaultPhysicalDrum()
	config.Nonlinearity.MaximumTensionRatio = 0.15
	config.Nonlinearity.TensionLimit = TensionLimitConfigured
	config.Nonlinearity.Coupling.Form = CouplingLocalQuartic
	config.Nonlinearity.Coupling.CoefficientNPerM = 7.0e5

	return config
}

// TestNewNonlinearityFieldsAreInertWhenAbsent holds the promise the two new
// fields make to a stored drum: not written, not read, nothing changes.
func TestNewNonlinearityFieldsAreInertWhenAbsent(t *testing.T) {
	t.Parallel()

	config := frozenFilmConfig()

	data, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}

	for _, field := range []string{`"form"`, `"tensionLimit"`} {
		if strings.Contains(string(data), field) {
			t.Errorf("the document carries %s", field)
		}
	}

	model, err := NewDoubleHead(config)
	if err != nil {
		t.Fatal(err)
	}

	batter, _ := model.TensionLimitsNPerM()
	if want := 0.15 * config.Batter.TensionNPerM; batter != want {
		t.Errorf("the batter limit is %v N/m, want %v", batter, want)
	}

	if got, want := model.batterNonlinear.coefficientNPerM3,
		config.Nonlinearity.BatterTensionCoefficientNPerM3; got != want {
		t.Errorf("the tension coefficient became %v, want %v", got, want)
	}
}

func TestUnknownNonlinearityFormsAreRejected(t *testing.T) {
	t.Parallel()

	config := frozenFilmConfig()
	config.Nonlinearity.Coupling.Form = "vonkarman"

	if err := config.Validate(); !errors.Is(err, ErrInvalidConfig) {
		t.Errorf("an unknown coupling form gave %v", err)
	}

	config = frozenFilmConfig()
	config.Nonlinearity.TensionLimit = "none"

	if err := config.Validate(); !errors.Is(err, ErrInvalidConfig) {
		t.Errorf("an unknown tension limit gave %v", err)
	}

	config = frozenFilmConfig()
	config.Nonlinearity.Coupling.CoefficientNPerM = 0

	if err := config.Validate(); !errors.Is(err, ErrInvalidConfig) {
		t.Errorf("the local quartic without a coefficient gave %v", err)
	}
}

// TestVonKarmanCouplingFollowsTheTensionCoefficient is what makes NLIN fade the
// coupling out together with the bend: one film, one stiffness.
func TestVonKarmanCouplingFollowsTheTensionCoefficient(t *testing.T) {
	t.Parallel()

	for _, scale := range []float64{0.01, 0.5, 2} {
		config := vonKarmanConfig(DefaultPhysicalDrum())
		config.Nonlinearity.BatterTensionCoefficientNPerM3 *= scale

		model, err := NewDoubleHead(config)
		if err != nil {
			t.Fatal(err)
		}

		area := math.Pi * config.Batter.RadiusM * config.Batter.RadiusM
		uniform := model.batterNonlinear.coefficientNPerM3 * area
		want := uniformTensionShare * model.coupling.coefficientNPerM

		if math.Abs(uniform/want-1) > 1e-12 {
			t.Errorf("scale %v: uniform part %v N/m, want %v", scale, uniform, want)
		}

		if want := config.Nonlinearity.BatterTensionCoefficientNPerM3 * area; math.Abs(model.coupling.coefficientNPerM/want-1) > 1e-12 {
			t.Errorf("scale %v: film stiffness %v N/m, want %v",
				scale, model.coupling.coefficientNPerM, want)
		}
	}
}

// TestHeldTensionIsTheGradientOfItsPotential checks the held law on both sides of
// its limit and across it, where a mismatch would create energy.
func TestHeldTensionIsTheGradientOfItsPotential(t *testing.T) {
	t.Parallel()

	head := newNonlinearHead(true, 9.6e6, 0.15, 1250).heldAt(20, 1250)
	limit := head.maxTensionNPerM / head.coefficientNPerM3

	for _, pair := range [][2]float64{
		{0, 0}, {0, 0.3}, {0.3, 0.3000001}, {0.9, 1.1}, {1.1, 0.9}, {0.2, 7}, {1, 1}, {2, 5}, {3, 3},
	} {
		from, to := pair[0]*limit, pair[1]*limit
		reference := head.tensionReferenceAt(from)
		tension := head.discreteTension(&reference, to)
		work := 0.5 * tension * (to - from)
		change := head.potentialEnergy(to) - head.potentialEnergy(from)
		scale := head.potentialEnergy(limit)

		if math.Abs(work-change) > 1e-14*scale*(1+math.Abs(change)/scale) {
			t.Errorf("%v: work %.17g J, stored %.17g J", pair, work, change)
		}
	}

	if got, want := head.tensionAt(0.4*limit), 0.4*head.maxTensionNPerM; math.Abs(got/want-1) > 1e-15 {
		t.Errorf("below the limit the tension is %v, want Berger's %v", got, want)
	}

	if got := head.tensionAt(9 * limit); got != head.maxTensionNPerM {
		t.Errorf("above the limit the tension is %v, want %v", got, head.maxTensionNPerM)
	}
}

// TestEveryModeStaysBelowTheRealisedFrequencyLimit runs one mode at the limit of
// its head and measures the pitch the midpoint rule gives it.
func TestEveryModeStaysBelowTheRealisedFrequencyLimit(t *testing.T) {
	t.Parallel()

	for _, rate := range []float64{8_000, 48_000} {
		config := vonKarmanConfig(DefaultPhysicalDrum())
		config.SampleRateHz = rate
		config.Nonlinearity.Coupling.Enabled = false
		config.Attack.Enabled = false

		modes, err := generateHeadModes(config, config.Batter)
		if err != nil {
			t.Fatal(err)
		}

		ratio := retainedTensionRatio(modes, config.Batter, rate)
		highest := 0.0

		for _, mode := range modes {
			continuous := math.Sqrt(mode.AngularFrequency*mode.AngularFrequency +
				ratio*config.Batter.TensionNPerM/config.Batter.SurfaceDensityKgPerM2*
					mode.WavenumberPerM*mode.WavenumberPerM)
			highest = max(highest, rate/math.Pi*math.Atan(continuous/(2*rate)))
		}

		t.Logf("%.0f Hz: ratio %.1f, highest realised mode %.1f Hz", rate, ratio, highest)

		if math.Abs(highest/(realisedFrequencyLimit*rate)-1) > 1e-9 {
			t.Errorf("%.0f Hz: the highest mode is heard at %.1f Hz", rate, highest)
		}

		if ratio < 15 {
			t.Errorf("%.0f Hz: a ratio of %.1f is within reach of a strike", rate, ratio)
		}
	}
}

// vonKarmanStressDrums are drums a player can set, at the ends of size, tension,
// tier and sample rate, all with the strongest nonlinearity the knob has.
func vonKarmanStressDrums() map[string]PhysicalDrum {
	drums := map[string]PhysicalDrum{}
	add := func(name string, radiusM, tensionNPerM, rate float64, quality Quality) {
		config := vonKarmanConfig(DefaultPhysicalDrum())
		config.SampleRateHz = rate
		config.Quality = quality
		scale := 0.1524 / radiusM
		config.Batter.RadiusM = radiusM
		config.Resonant.RadiusM = radiusM
		RetuneTension(&config.Batter, tensionNPerM)
		RetuneTension(&config.Resonant, tensionNPerM)
		config.Nonlinearity.BatterTensionCoefficientNPerM3 *= 2 * scale * scale
		config.Nonlinearity.ResonantTensionCoefficientNPerM3 *= 2 * scale * scale
		config.Attack.Enabled = false
		drums[name] = config
	}
	add("16 cm slack 48k high", 0.08, 300, 48_000, QualityHigh)
	add("16 cm tight 44.1k standard", 0.08, 3500, 44_100, QualityStandard)
	add("50 cm slack 48k draft", 0.25, 300, 48_000, QualityDraft)
	add("50 cm slack 8k high", 0.25, 300, 8_000, QualityHigh)
	add("16 cm slack 16k draft", 0.08, 300, 16_000, QualityDraft)
	add("30 cm 96k high", 0.1524, 1250, 96_000, QualityHigh)

	return drums
}

// TestVonKarmanDrumsNeverGainEnergyInARoll plays full strikes with random gaps,
// the case where the tension is highest and a strike meets a moving head. The
// limit must stay out of reach, every step must be solved, and between strikes
// the energy may only fall.
func TestVonKarmanDrumsNeverGainEnergyInARoll(t *testing.T) {
	t.Parallel()

	for name, config := range vonKarmanStressDrums() {
		for _, contact := range []ContactModel{ContactPrescribed, ContactHertzian} {
			config.Strike.Contact.Model = contact

			model, err := NewDoubleHead(config)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}

			batterLimit, resonantLimit := model.TensionLimitsNPerM()
			random := rand.New(rand.NewSource(3))
			reach, rise, tension := 0.0, 0.0, 0.0
			iterations := 0

			for range 4 {
				if err := model.Trigger(1); err != nil {
					t.Fatal(err)
				}

				previous := math.Inf(1)
				largest := 0.0

				for range int((0.03 + 0.05*random.Float64()) * config.SampleRateHz) {
					output := model.Tick()
					energy := output.TotalMechanicalEnergyJ
					largest = max(largest, energy)

					if model.contact.isActive() {
						previous = math.Inf(1)
					} else {
						rise = max(rise, (energy-previous)/largest)
						previous = energy
					}

					reach = max(
						reach,
						output.BatterTensionIncreaseNPerM/batterLimit,
						output.ResonantTensionIncreaseNPerM/resonantLimit,
						channelNorm(model.channelTension)/model.channelTensionCap,
					)
					tension = max(tension, output.BatterTensionIncreaseNPerM/config.Batter.TensionNPerM)
					iterations = max(iterations, output.NonlinearSolveIterations)
				}
			}

			t.Logf("%s, %s: tension up to %.2f times the static one, %.4f of the limit, %d iterations, energy rise %.1g",
				name, contact, tension, reach, iterations, rise)

			if reach > 0.2 {
				t.Errorf("%s, %s: a strike used %.2f of the tension limit", name, contact, reach)
			}

			if steps := model.CouplingDivergedSteps(); steps != 0 {
				t.Errorf("%s, %s: %d steps were not solved", name, contact, steps)
			}

			if iterations >= heldSolveIterations {
				t.Errorf("%s, %s: the solve ran out of iterations", name, contact)
			}

			if rise > 1e-9 {
				t.Errorf("%s, %s: energy rose by %.2g in one step", name, contact, rise)
			}
		}
	}
}

// TestVonKarmanLosslessEnergyIsConserved is the exact statement behind it.
func TestVonKarmanLosslessEnergyIsConserved(t *testing.T) {
	t.Parallel()

	config := vonKarmanConfig(DefaultPhysicalDrum())
	silenceLosses(&config.Batter)
	silenceLosses(&config.Resonant)
	config.Cavity.LossPerSecond = 0
	config.Attack.Enabled = false

	model, err := NewDoubleHead(config)
	if err != nil {
		t.Fatal(err)
	}

	if err := model.Trigger(1); err != nil {
		t.Fatal(err)
	}

	reference, worst, share := 0.0, 0.0, 0.0

	settled := model.PulseSamples() + 16

	for sample := range int(0.5 * config.SampleRateHz) {
		output := model.Tick()
		if sample <= settled {
			reference = output.TotalMechanicalEnergyJ

			continue
		}

		worst = max(worst, relativeDifference(output.TotalMechanicalEnergyJ, reference))
		share = max(share, output.CouplingPotentialEnergyJ/reference)
	}

	t.Logf("drift %.2g, the channels hold up to %.1f %% of the energy", worst, 100*share)

	if worst > 1e-9 {
		t.Errorf("lossless energy moved by %.3g", worst)
	}

	if share < 1e-3 {
		t.Errorf("the channels hold only %.2g of the energy, so this tests nothing", share)
	}
}

// TestRetainedLimitSurvivesTheValidatedExtremes goes where no knob does: the
// stiffest film and the hardest strike the validator lets through. There the
// limit does its work, and the render has to stay finite and bounded.
func TestRetainedLimitSurvivesTheValidatedExtremes(t *testing.T) {
	t.Parallel()

	for _, form := range []CouplingForm{CouplingLocalQuartic, CouplingVonKarman} {
		for _, rate := range []float64{8_000, 48_000} {
			config := vonKarmanConfig(DefaultPhysicalDrum())
			config.Nonlinearity.Coupling.Form = form
			config.Nonlinearity.Coupling.CoefficientNPerM = 1e8
			config.SampleRateHz = rate
			config.Quality = QualityDraft
			config.Attack.Enabled = false
			config.Strike.VelocityMPerS = 20
			config.Strike.MalletMassKg = 0.05
			config.Nonlinearity.BatterTensionCoefficientNPerM3 = 1e9
			config.Nonlinearity.ResonantTensionCoefficientNPerM3 = 1e9

			model, buffer := renderCoupled(t, config, 1, 0)
			batterLimit, resonantLimit := model.TensionLimitsNPerM()

			if index := firstNonFinite(buffer); index >= 0 {
				t.Errorf("%q %.0f Hz: sample %d is not finite", form, rate, index)
			}

			energy := model.Tick().TotalMechanicalEnergyJ
			t.Logf("%q %.0f Hz: %d steps without coupling, %.3g J left, limits %.3g and %.3g N/m",
				form, rate, model.CouplingDivergedSteps(), energy, batterLimit, resonantLimit)
		}
	}
}

// TestALooseDrumBendsAsDahlMeasured compares the glide with the one published
// tom that matches the default in size: a 12" Ludwig at 110 Hz, struck fortissimo
// at the centre. S. Dahl, TMH-QPSR 38(1), 1997, p. 61, gives 20 Hz in the text,
// which is 289 cents, and 355 cents at the start of her figure 5, gone after about
// 150 ms. The strike is the default stick at 10 m/s with a Hertzian contact; the
// prescribed one does not react to the head.
//
// Shape before size: a tanh limit holds the pitch for 100 ms and then lets go.
func TestALooseDrumBendsAsDahlMeasured(t *testing.T) {
	t.Parallel()

	config := vonKarmanConfig(isolatedNonlinearConfig())
	config.Strike.VelocityMPerS = 10
	config.Strike.MalletMassKg = 0.015
	RetuneTension(&config.Batter, 1250*(110/150.1)*(110/150.1))
	setUniformLoss(&config.Batter, 8)
	config.Strike.Contact.Model = ContactHertzian

	model, err := NewDoubleHead(config)
	if err != nil {
		t.Fatal(err)
	}

	if err := model.Trigger(1); err != nil {
		t.Fatal(err)
	}

	mode, _ := model.BatterMode(0)

	var crossings []float64

	previous := 0.0
	for sample := range int(0.3 * config.SampleRateHz) {
		model.Tick()

		current := model.displacement[0]
		if previous < 0 && current >= 0 {
			crossings = append(crossings, (float64(sample)-current/(current-previous))/config.SampleRateHz)
		}

		previous = current
	}

	bendAt := func(seconds float64) float64 {
		for index := 1; index+1 < len(crossings); index++ {
			if crossings[index] >= seconds {
				frequency := 2 / (crossings[index+1] - crossings[index-1])

				return 1200 * math.Log2(frequency/mode.FrequencyHz)
			}
		}

		t.Fatal("no crossing that late")

		return 0
	}

	early, middle, late := bendAt(0.02), bendAt(0.07), bendAt(0.15)
	t.Logf("%.0f cents at 20 ms, %.0f at 70, %.0f at 150", early, middle, late)

	if early < 260 || early > 390 {
		t.Errorf("the bend at 20 ms is %.0f cents, Dahl's drum gave 289 to 355", early)
	}

	if early-middle < middle-late {
		t.Errorf("the pitch falls by %.0f cents in the first 50 ms and %.0f in the next 80",
			early-middle, middle-late)
	}
}

func TestVonKarmanRenderDoesNotAllocate(t *testing.T) {
	model, err := NewDoubleHead(vonKarmanConfig(DefaultPhysicalDrum()))
	if err != nil {
		t.Fatal(err)
	}

	buffer := make([]float64, 512)

	if allocations := testing.AllocsPerRun(20, func() {
		if err := model.Trigger(1); err != nil {
			t.Fatal(err)
		}

		model.Render(buffer)
	}); allocations != 0 {
		t.Errorf("a render made %v allocations", allocations)
	}
}
