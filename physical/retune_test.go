package physical

import (
	"math"
	"testing"
)

// drumAtPitch tunes both heads of the default together until it sounds pitchHz. This is
// what the two tuning knobs do: tomparams.Config writes the tensions and leaves every
// loss coefficient alone. Up to v0.2.0 it scaled those with the wave speed, which held
// zeta and let the ring time fall only as fast as the pitch rose.
func drumAtPitch(t *testing.T, pitchHz float64) PhysicalDrum {
	t.Helper()

	config := DefaultPhysicalDrum()

	for range 20 {
		sounds, err := PitchHz(config, testPitchWindowDB)
		if err != nil {
			t.Fatal(err)
		}

		// The pitch of a membrane is the root of its tension; the air and the bending
		// stiffness change that rule a little, so it takes a few steps.
		ratio := pitchHz / sounds
		config.Batter.TensionNPerM *= ratio * ratio
		config.Resonant.TensionNPerM *= ratio * ratio
	}

	return config
}

// TestATighterDrumRingsShorterAsRecorded is the rule for the product, against the one
// tom recorded at several tunings (Result 27b). Its fundamental rings 2.83 s at 118 Hz
// and 1.11 s at 177 Hz, 2.5 times shorter for 2.2 times the tension.
//
// The film loses the same at every tension. What grows is the sound given off, and at
// the fundamental that is the larger part from the shipped tuning upwards.
func TestATighterDrumRingsShorterAsRecorded(t *testing.T) {
	t.Parallel()

	// Room, mount and heads of that tom are not known, and a second reading of the slack
	// tuning gives 3.15 s, 11 % more. Twice that is what a drum of the same size may miss.
	const tolerance = 0.22

	recorded := []struct{ pitchHz, t60 float64 }{{118, 2.83}, {177, 1.11}}
	rings := make([]float64, len(recorded))
	tensions := make([]float64, len(recorded))

	for index, take := range recorded {
		config := drumAtPitch(t, take.pitchHz)
		fundamental := linearModes(t, buildDrum(t, config), 0, 1)[0]
		rings[index], tensions[index] = fundamental.t60(), config.Batter.TensionNPerM

		t.Logf("%.1f Hz at %.0f N/m rings %.2f s, recorded %.2f s",
			fundamental.hz, tensions[index], rings[index], take.t60)

		if math.Abs(rings[index]/take.t60-1) > tolerance {
			t.Errorf("at %.0f Hz the fundamental rings %.2f s, recorded %.2f s",
				take.pitchHz, rings[index], take.t60)
		}
	}

	// Radiation predicts a ring shorter in proportion to the tension, a constant zeta one
	// shorter by its root, 1.5 times. The recordings are past the former.
	shorter, tighter := rings[0]/rings[1], tensions[1]/tensions[0]
	if shorter < 0.9*tighter {
		t.Errorf("%.2f times the tension shortens the ring only %.2f times", tighter, shorter)
	}
}

// TestTensionLeavesTheFilmLossAlone separates the two parts of that rule for one mode at
// two tensions: the film's rate stays, its zeta therefore falls as the pitch rises, and
// the radiated part grows at least as fast as the tension.
func TestTensionLeavesTheFilmLossAlone(t *testing.T) {
	t.Parallel()

	slack, err := GenerateModes(drumAtPitch(t, 118))
	if err != nil {
		t.Fatal(err)
	}

	tight, err := GenerateModes(drumAtPitch(t, 177))
	if err != nil {
		t.Fatal(err)
	}

	for _, order := range [][2]int{{0, 1}, {1, 1}, {2, 1}, {0, 2}} {
		low, lowKept := modeByOrder(slack, order[0], order[1])
		high, highKept := modeByOrder(tight, order[0], order[1])

		if !lowKept || !highKept {
			t.Fatalf("mode (%d,%d) is not in both banks", order[0], order[1])
		}

		if relativeDifference(low.StructuralDecayPerSecond, high.StructuralDecayPerSecond) > 1e-12 {
			t.Errorf("(%d,%d): the film loses %.4f /s slack and %.4f /s tight",
				order[0], order[1], low.StructuralDecayPerSecond, high.StructuralDecayPerSecond)
		}

		pitch := high.FrequencyHz / low.FrequencyHz
		tension := pitch * pitch
		if grown := high.RadiationDecayPerSecond / low.RadiationDecayPerSecond; grown < tension {
			t.Errorf("(%d,%d): %.2f times the tension radiates %.2f times as fast",
				order[0], order[1], tension, grown)
		}
	}
}

// TestDefaultTuningIsARackTom guards the pitch itself, with the air the head carries. At
// the 600 N/m this once shipped with, the 12-inch batter head's fundamental was 104 Hz
// even without that air, a floor tom.
func TestDefaultTuningIsARackTom(t *testing.T) {
	t.Parallel()

	config := DefaultPhysicalDrum()
	config.Resonant.Enabled = false

	modes, err := GenerateModes(config)
	if err != nil {
		t.Fatal(err)
	}

	fundamental, ok := modeByOrder(modes, 0, 1)
	if !ok {
		t.Fatal("no fundamental")
	}

	t.Logf("default (0,1) at %.2f Hz", fundamental.FrequencyHz)

	if fundamental.FrequencyHz < 135 || fundamental.FrequencyHz > 175 {
		t.Fatalf(
			"default 12-inch fundamental %.2f Hz outside the [135,175] a rack tom sits in",
			fundamental.FrequencyHz,
		)
	}
}
