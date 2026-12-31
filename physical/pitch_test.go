package physical

import (
	"errors"
	"math"
	"math/rand"
	"testing"
)

const (
	testPitchWindowDB = 20
	minTestTension    = 300
	maxTestTension    = 3500
)

// randomTom draws what moves the pitch over the ranges the knobs have.
func randomTom(random *rand.Rand) PhysicalDrum {
	config := smallTom()
	between := func(low, high float64) float64 {
		return low * math.Pow(high/low, random.Float64())
	}

	config.Batter.TensionNPerM = between(minTestTension, maxTestTension)
	config.Resonant.TensionNPerM = between(minTestTension, maxTestTension)
	config.Cavity.DepthM = between(0.05, 0.6)
	config.Cavity.Coupling01 = random.Float64()

	return config
}

// TestTensionForPitchReturnsTheTensionThatMadeThePitch is the property the anchor
// rests on: with everything else known, the pitch determines the batter tension.
func TestTensionForPitchReturnsTheTensionThatMadeThePitch(t *testing.T) {
	t.Parallel()

	random := rand.New(rand.NewSource(1))

	for drum := range 60 {
		config := randomTom(random)

		pitch, err := PitchHz(config, testPitchWindowDB)
		if err != nil {
			t.Fatal(err)
		}

		want := config.Batter.TensionNPerM
		config.Batter.TensionNPerM = 1250 // the solve may not look at the answer

		got, err := TensionForPitch(config, pitch, testPitchWindowDB, minTestTension, maxTestTension)
		if err != nil {
			t.Fatalf("drum %d at %.1f Hz: %v", drum, pitch, err)
		}

		if math.Abs(got/want-1) > 1e-3 {
			t.Errorf("drum %d at %.1f Hz: got %.2f N/m, made with %.2f N/m", drum, pitch, got, want)
		}
	}
}

// TestPitchIsTheBatterHeadsWhenTheOtherHeadIsLower guards the choice of mode. A
// slack resonant head has the lowest mode of the drum, but it is not struck and
// not heard, so it does not carry the pitch.
func TestPitchIsTheBatterHeadsWhenTheOtherHeadIsLower(t *testing.T) {
	t.Parallel()

	config := smallTom()
	config.Batter.TensionNPerM = 2500
	config.Resonant.TensionNPerM = 400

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

	random := rand.New(rand.NewSource(2))

	for drum := range 10 {
		config := randomTom(random)
		last := 0.0

		for step := range 25 {
			config.Batter.TensionNPerM = minTestTension *
				math.Pow(maxTestTension/minTestTension, float64(step)/24)

			pitch, err := PitchHz(config, testPitchWindowDB)
			if err != nil {
				t.Fatal(err)
			}

			if pitch <= last {
				t.Fatalf("drum %d: %.3f Hz at %.0f N/m after %.3f Hz",
					drum, pitch, config.Batter.TensionNPerM, last)
			}

			last = pitch
		}
	}
}

func TestTensionForPitchSaysWhenNoTensionReachesIt(t *testing.T) {
	t.Parallel()

	for _, target := range []float64{40, 900} {
		_, err := TensionForPitch(smallTom(), target, testPitchWindowDB, minTestTension, maxTestTension)
		if !errors.Is(err, ErrPitchUnreachable) {
			t.Errorf("%.0f Hz: got %v, want ErrPitchUnreachable", target, err)
		}
	}

	for _, target := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		_, err := TensionForPitch(smallTom(), target, testPitchWindowDB, minTestTension, maxTestTension)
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

	config := smallTom()
	config.Resonant.TensionNPerM = 800

	low, high := float64(minTestTension), float64(maxTestTension)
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
		minTestTension, maxTestTension)
	if !errors.Is(err, ErrPitchUnreachable) {
		t.Fatalf("a pitch between %.2f and %.2f Hz: got %v, want ErrPitchUnreachable", below, above, err)
	}
}
