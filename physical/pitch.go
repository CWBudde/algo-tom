package physical

import (
	"errors"
	"fmt"
	"math"
)

// ErrPitchUnreachable reports a pitch no batter tension in the given range produces.
var ErrPitchUnreachable = errors.New("no batter tension reaches this pitch")

// PitchHz is where the drum sounds its fundamental after a soft stroke: the lowest
// coupled mode in which the batter head's own (0,1) is heard.
//
// "Heard" is the rule the measurement uses on a recording, applied to the model.
// The drum has two (0,1) modes, one led by each head. The stick and the microphone
// are both on the batter side, so a mode sounds in proportion to its batter share,
// and one more than windowDB below the strongest does not carry the pitch even if
// it is the lowest. Without that, a slack resonant head nobody hears would set the
// pitch of the drum.
//
// Small-signal: a hard stroke tightens the head and starts sharp of this.
func PitchHz(config PhysicalDrum, windowDB float64) (float64, error) {
	return LowestHeardHz(config, 0, windowDB)
}

// LowestHeardHz is PitchHz for any azimuthal order: order 1 gives the (1,1), which
// is the mode a fit confuses with the fundamental.
func LowestHeardHz(config PhysicalDrum, azimuthalOrder int, windowDB float64) (float64, error) {
	modes, err := CoupledModes(config, azimuthalOrder)
	if err != nil {
		return 0, err
	}

	loudest := 0.0
	for _, mode := range modes {
		loudest = max(loudest, mode.BatterShare)
	}

	floor := loudest * math.Pow(10, -windowDB/20)

	for _, mode := range modes {
		if mode.BatterShare >= floor && mode.BatterShare > 0 {
			return mode.FrequencyHz, nil
		}
	}

	return 0, fmt.Errorf("%w: the bank holds no (%d,1) batter mode", ErrPitchUnreachable, azimuthalOrder)
}

// TensionForPitch solves the batter tension at which PitchHz returns targetHz,
// with everything else in config held. The tension config carries is ignored.
//
// More tension never lowers a mode, so the pitch rises throughout and bisection
// finds the only answer. It rises with one jump, where the lowest mode passes to
// the resonant head and stops being heard; a target inside the jump is refused like
// one beyond the range, because at these parameters the drum has no such pitch.
func TensionForPitch(
	config PhysicalDrum, targetHz, windowDB, minNPerM, maxNPerM float64,
) (float64, error) {
	const (
		steps          = 20 // of a range of ln(3500/300): 4e-3 cents
		toleranceCents = 0.5
	)

	if !(targetHz > 0) || math.IsInf(targetHz, 0) {
		return 0, fmt.Errorf("%w: pitch %v", ErrInvalidFrequency, targetHz)
	}

	pitchAt := func(tension float64) (float64, error) {
		config.Batter.TensionNPerM = tension

		return PitchHz(config, windowDB)
	}

	lowest, err := pitchAt(minNPerM)
	if err != nil {
		return 0, err
	}

	highest, err := pitchAt(maxNPerM)
	if err != nil {
		return 0, err
	}

	if targetHz < lowest || targetHz > highest {
		return 0, fmt.Errorf("%w: %.1f Hz is outside %.1f to %.1f Hz, which %.0f to %.0f N/m give",
			ErrPitchUnreachable, targetHz, lowest, highest, minNPerM, maxNPerM)
	}

	low, high := minNPerM, maxNPerM

	for range steps {
		middle := math.Sqrt(low * high)

		pitch, err := pitchAt(middle)
		if err != nil {
			return 0, err
		}

		if pitch < targetHz {
			low, lowest = middle, pitch
		} else {
			high, highest = middle, pitch
		}
	}

	if 1200*math.Log2(highest/lowest) > toleranceCents {
		return 0, fmt.Errorf("%w: at %.0f N/m the pitch jumps from %.1f to %.1f Hz, past %.1f Hz",
			ErrPitchUnreachable, high, lowest, highest, targetHz)
	}

	return math.Sqrt(low * high), nil
}
