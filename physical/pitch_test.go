package physical

import (
	"errors"
	"math"
	"math/rand"
	"testing"
)

const testPitchWindowDB = 20

// pitchDrum is a drum with the tension range its tuning knobs have.
type pitchDrum struct {
	name       string
	config     func() PhysicalDrum
	minTension float64
	maxTension float64
}

// Without the air the heads carry the same pitch takes less tension, so the range of
// v0.2.0 lay lower.
var pitchDrums = []pitchDrum{
	{"v0.2.0", smallEarlierTom, 300, 3500},
	{"default", smallTom, 470, 5470},
}

// randomTom draws what moves the pitch over the ranges the knobs have.
func (drum pitchDrum) randomTom(random *rand.Rand) PhysicalDrum {
	config := drum.config()
	between := func(low, high float64) float64 {
		return low * math.Pow(high/low, random.Float64())
	}

	config.Batter.TensionNPerM = between(drum.minTension, drum.maxTension)
	config.Resonant.TensionNPerM = between(drum.minTension, drum.maxTension)
	config.Cavity.DepthM = between(0.05, 0.6)
	config.Cavity.Coupling01 = random.Float64()

	return config
}

// TestTensionForPitchReturnsTheTensionThatMadeThePitch is the property the anchor
// rests on: with everything else known, the pitch determines the batter tension.
func TestTensionForPitchReturnsTheTensionThatMadeThePitch(t *testing.T) {
	t.Parallel()

	for _, drum := range pitchDrums {
		t.Run(drum.name, func(t *testing.T) {
			t.Parallel()
			drum.assertTensionComesBack(t)
		})
	}
}

func (drum pitchDrum) assertTensionComesBack(t *testing.T) {
	t.Helper()

	random := rand.New(rand.NewSource(1))

	for draw := range 60 {
		config := drum.randomTom(random)

		pitch, err := PitchHz(config, testPitchWindowDB)
		if err != nil {
			t.Fatal(err)
		}

		want := config.Batter.TensionNPerM
		config.Batter.TensionNPerM = 1250 // the solve may not look at the answer

		got, err := TensionForPitch(config, pitch, testPitchWindowDB, drum.minTension, drum.maxTension)
		if err != nil {
			t.Fatalf("drum %d at %.1f Hz: %v", draw, pitch, err)
		}

		if math.Abs(got/want-1) > 1e-3 {
			t.Errorf("drum %d at %.1f Hz: got %.2f N/m, made with %.2f N/m", draw, pitch, got, want)
		}
	}
}

// TestPitchIsTheBatterHeadsWhenTheOtherHeadIsLower guards the choice of mode. A
// slack resonant head has the lowest mode of the drum, but it is not struck and
// not heard, so it does not carry the pitch. The full air spring of the default ties
// the heads together harder, so they have to stand further apart before that happens.
func TestPitchIsTheBatterHeadsWhenTheOtherHeadIsLower(t *testing.T) {
	t.Parallel()

	for name, drum := range map[string]struct {
		config           PhysicalDrum
		batter, resonant float64
	}{
		"v0.2.0":  {smallEarlierTom(), 2500, 400},
		"default": {smallTom(), 4500, 470},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			drum.config.Batter.TensionNPerM = drum.batter
			drum.config.Resonant.TensionNPerM = drum.resonant
			assertSecondModeCarriesThePitch(t, drum.config)
		})
	}
}

func assertSecondModeCarriesThePitch(t *testing.T, config PhysicalDrum) {
	t.Helper()

	modes, err := CoupledModes(config, 0)
	if err != nil {
		t.Fatal(err)
	}

	pitch, err := PitchHz(config, testPitchWindowDB)
	if err != nil {
		t.Fatal(err)
	}

	if pitch != modes[1].FrequencyHz {
		t.Fatalf("pitch %.1f Hz, want the second mode at %.1f Hz and not the first at %.1f Hz",
			pitch, modes[1].FrequencyHz, modes[0].FrequencyHz)
	}
}

func TestPitchRisesWithTheBatterTension(t *testing.T) {
	t.Parallel()

	for _, drum := range pitchDrums {
		t.Run(drum.name, func(t *testing.T) {
			t.Parallel()
			drum.assertPitchRises(t)
		})
	}
}

func (drum pitchDrum) assertPitchRises(t *testing.T) {
	t.Helper()

	random := rand.New(rand.NewSource(2))

	for draw := range 10 {
		config := drum.randomTom(random)
		last := 0.0

		for step := range 25 {
			config.Batter.TensionNPerM = drum.minTension *
				math.Pow(drum.maxTension/drum.minTension, float64(step)/24)

			pitch, err := PitchHz(config, testPitchWindowDB)
			if err != nil {
				t.Fatal(err)
			}

			if pitch <= last {
				t.Fatalf("drum %d: %.3f Hz at %.0f N/m after %.3f Hz",
					draw, pitch, config.Batter.TensionNPerM, last)
			}

			last = pitch
		}
	}
}

func TestTensionForPitchSaysWhenNoTensionReachesIt(t *testing.T) {
	t.Parallel()

	drum := pitchDrums[1]

	for _, target := range []float64{40, 900} {
		_, err := TensionForPitch(drum.config(), target, testPitchWindowDB, drum.minTension, drum.maxTension)
		if !errors.Is(err, ErrPitchUnreachable) {
			t.Errorf("%.0f Hz: got %v, want ErrPitchUnreachable", target, err)
		}
	}

	for _, target := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		_, err := TensionForPitch(drum.config(), target, testPitchWindowDB, drum.minTension, drum.maxTension)
		if !errors.Is(err, ErrInvalidFrequency) {
			t.Errorf("%v Hz: got %v, want ErrInvalidFrequency", target, err)
		}
	}
}

// TestTensionForPitchRefusesThePitchBetweenTwoModes covers the hole in the range.
// Where the lowest mode passes from the batter to the slacker resonant head, the
// pitch jumps, and a bisection would return the jump as if it were a solution.
func TestTensionForPitchRefusesThePitchBetweenTwoModes(t *testing.T) {
	t.Parallel()

	for _, drum := range pitchDrums {
		t.Run(drum.name, func(t *testing.T) {
			t.Parallel()
			drum.assertJumpIsRefused(t)
		})
	}
}

func (drum pitchDrum) assertJumpIsRefused(t *testing.T) {
	t.Helper()

	config := drum.config()
	config.Resonant.TensionNPerM = 800

	low, high := drum.minTension, drum.maxTension
	pitchAt := func(tension float64) float64 {
		config.Batter.TensionNPerM = tension

		pitch, err := PitchHz(config, testPitchWindowDB)
		if err != nil {
			t.Fatal(err)
		}

		return pitch
	}

	// Walk to the jump: the half of the interval in which the pitch moves faster
	// than a head can.
	for high/low > 1+1e-9 {
		middle := math.Sqrt(low * high)
		if pitchAt(high)/pitchAt(middle) > pitchAt(middle)/pitchAt(low) {
			low = middle
		} else {
			high = middle
		}
	}

	below, above := pitchAt(low), pitchAt(high)
	if centsBetween(above, below) < 20 {
		t.Fatalf("no jump to test: %.2f Hz to %.2f Hz at %.1f N/m", below, above, low)
	}

	_, err := TensionForPitch(config, math.Sqrt(below*above), testPitchWindowDB,
		drum.minTension, drum.maxTension)
	if !errors.Is(err, ErrPitchUnreachable) {
		t.Fatalf("a pitch between %.2f and %.2f Hz: got %v, want ErrPitchUnreachable", below, above, err)
	}
}
