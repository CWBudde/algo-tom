package physical

import (
	"errors"
	"math"
	"math/cmplx"
	"testing"
)

// smallTom is an 8" x 8" drum, where the air spring is stiff against the heads and
// the single-membrane formula is furthest from the pitch the model sounds.
func smallTom() PhysicalDrum { return shrunk(DefaultPhysicalDrum()) }

// smallEarlierTom is the same size without the air the heads carry and with a softer
// spring, where the single-head formulas hold.
func smallEarlierTom() PhysicalDrum { return shrunk(earlierDrum()) }

func shrunk(config PhysicalDrum) PhysicalDrum {
	config.Quality = QualityDraft
	config.Batter.RadiusM = 0.1016
	config.Resonant.RadiusM = 0.1016
	config.Cavity.DepthM = 0.2032

	return config
}

// TestCoupledModesAreTheHeadsAloneWithoutTheAir is the limit in which the answer
// is the formula everybody would write down.
func TestCoupledModesAreTheHeadsAloneWithoutTheAir(t *testing.T) {
	t.Parallel()

	config := smallEarlierTom()
	config.Cavity.Coupling01 = 0

	zero, err := BesselZero(0, 1)
	if err != nil {
		t.Fatal(err)
	}

	modes, err := CoupledModes(config, 0)
	if err != nil {
		t.Fatal(err)
	}

	want := []float64{
		NaturalFrequencyHz(config.Batter, zero),
		NaturalFrequencyHz(config.Resonant, zero),
	}
	if want[0] > want[1] {
		want[0], want[1] = want[1], want[0]
	}

	for index, expected := range want {
		if math.Abs(centsBetween(modes[index].FrequencyHz, expected)) > 1e-6 {
			t.Errorf("mode %d at %.6f Hz, the head alone is at %.6f Hz",
				index, modes[index].FrequencyHz, expected)
		}
	}
}

// TestIdenticalHeadsMoveTogetherWithoutCompressingTheAir checks the two-head part
// against an exact case: two equal heads moving the same way leave the volume
// alone, so the uniform air mode cannot touch that pitch, and it must raise the
// other member of the pair.
func TestIdenticalHeadsMoveTogetherWithoutCompressingTheAir(t *testing.T) {
	t.Parallel()

	config := smallEarlierTom()
	config.Cavity.ModeCount = 1
	config.Resonant = config.Batter
	config.Resonant.AxisymmetricOnly = true

	zero, err := BesselZero(0, 1)
	if err != nil {
		t.Fatal(err)
	}

	alone := NaturalFrequencyHz(config.Batter, zero)

	modes, err := CoupledModes(config, 0)
	if err != nil {
		t.Fatal(err)
	}

	// Not exact: the two banks keep different mode counts, so the high end of one
	// head has no partner in the other.
	if off := centsBetween(modes[0].FrequencyHz, alone); math.Abs(off) > 0.5 {
		t.Errorf("the heads moving together sound %.3f cents from one head alone", off)
	}

	if math.Abs(modes[0].BatterShare-0.5) > 0.01 {
		t.Errorf("batter share of the common mode is %.3f, want one half", modes[0].BatterShare)
	}

	// Moving apart they both push on the same air: w^2 + 2 K S^2 / m, but for the
	// few cents by which the higher modes of each head give way.
	air, err := GenerateCavityModes(config)
	if err != nil {
		t.Fatal(err)
	}

	head, err := GenerateModes(config)
	if err != nil {
		t.Fatal(err)
	}

	area := config.Cavity.Coupling01 * head[0].SweptAreaM2
	apart := math.Sqrt(head[0].AngularFrequency*head[0].AngularFrequency+
		2*air[0].StiffnessPaPerM3*area*area/head[0].ModalMassKg) / (2 * math.Pi)

	if off := centsBetween(modes[1].FrequencyHz, apart); math.Abs(off) > 10 {
		t.Errorf("the heads moving apart are at %.2f Hz, want %.2f Hz", modes[1].FrequencyHz, apart)
	}

	if centsBetween(modes[1].FrequencyHz, alone) < 50 {
		t.Errorf("the air does not raise the heads moving apart: %.2f Hz against %.2f Hz",
			modes[1].FrequencyHz, alone)
	}
}

// TestCoupledModesSitOnTheModelsOwnResonances holds the eigenvalue solve against
// the frequency response the model is validated with. With the losses taken out,
// the response must blow up at every coupled mode and nowhere near it otherwise.
func TestCoupledModesSitOnTheModelsOwnResonances(t *testing.T) {
	t.Parallel()

	for name, config := range map[string]PhysicalDrum{
		"v0.2.0":  smallEarlierTom(),
		"default": smallTom(),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assertCoupledModesResonate(t, config)
		})
	}
}

func assertCoupledModesResonate(t *testing.T, config PhysicalDrum) {
	t.Helper()

	config.Cavity.LossPerSecond = 0
	config.AirLoad.RadiationScale = 0

	setUniformLoss(&config.Batter, 0.01)
	setUniformLoss(&config.Resonant, 0.01)

	model, err := NewDoubleHead(config)
	if err != nil {
		t.Fatal(err)
	}

	modes, err := CoupledModes(config, 0)
	if err != nil {
		t.Fatal(err)
	}

	pressure := func(frequencyHz float64) float64 {
		response, err := model.ReferenceFrequencyResponse(frequencyHz)
		if err != nil {
			t.Fatal(err)
		}

		return cmplx.Abs(response.CavityPressurePa)
	}

	for index, mode := range modes[:4] {
		peak := pressure(mode.FrequencyHz)
		for _, cents := range []float64{-5, 5} {
			beside := pressure(mode.FrequencyHz * math.Exp2(cents/1200))
			if peak < 10*beside {
				t.Errorf("mode %d at %.2f Hz: response %.3g there and %.3g at %+.0f cents",
					index, mode.FrequencyHz, peak, beside, cents)
			}
		}
	}
}

// TestCoupledModesCarryTheAirLoad compares with the independent solve the air load is
// validated by, which takes the radiating sphere's impedance at each mode's own
// frequency. The lowest pair is what carries the pitch.
func TestCoupledModesCarryTheAirLoad(t *testing.T) {
	t.Parallel()

	for _, order := range []int{0, 1} {
		config := smallTom()
		config.AirLoad = AirLoad{MassScale: 1, RadiationScale: 1}
		config.Cavity.StiffnessScale = 1

		model, err := NewDoubleHead(config)
		if err != nil {
			t.Fatal(err)
		}

		want := linearModes(t, model, order, 2)
		got := model.CoupledModes(order)

		// Both members of a pair are listed for the orders above zero; the split
		// between them is 0.4 %, 7 cents.
		step := 1
		if order > 0 {
			step = 2
		}

		for index, mode := range want {
			// The upper (0,1) lies where the sphere is no longer all mass.
			limit := 3.0
			if order == 0 && index == 1 {
				limit = 25
			}

			if off := centsBetween(got[index*step].FrequencyHz, mode.hz); math.Abs(off) > limit {
				t.Errorf("order %d mode %d at %.2f Hz, the reference solve has %.2f Hz (%.1f cents)",
					order, index, got[index*step].FrequencyHz, mode.hz, off)
			}
		}
	}
}

func TestCoupledModesRejectAnInvalidDrum(t *testing.T) {
	t.Parallel()

	config := smallTom()
	config.Batter.RadiusM = -1

	if _, err := CoupledModes(config, 0); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("got %v, want ErrInvalidConfig", err)
	}
}
