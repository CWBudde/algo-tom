package match

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

// ErrNoSharedPitch reports takes that cannot be given one pitch.
var ErrNoSharedPitch = errors.New("the takes do not share a pitch")

// SharedPitchToleranceCents is how far from the middle reading a take may lie and
// still be hearing the same mode. One semitone: a hard stroke on the most nonlinear
// drums the bank holds reads more than half of one sharp, and the mode a fit takes
// for the pitch by mistake, the (1,1), is about a fifth above it.
const SharedPitchToleranceCents = 100

// LowestStrongPartial is this package's answer to "what note is it": the lowest
// partial standing within windowDB of the loudest. It is the partial the glide is
// read off, by the same rule; see glidePartial for why neither the lowest nor the
// loudest will do, and Options.GlidePartialWindowDB for the window both use.
//
// Distance scores it only when Weights.Pitch is set.
func LowestStrongPartial(partials []Partial, windowDB float64) (Partial, bool) {
	index := glidePartial(partials, windowDB)
	if index < 0 {
		return Partial{}, false
	}

	return partials[index], true
}

// SharedPitchHz is the small-signal pitch of the drum several takes were struck on.
//
// Most takes must agree: more than half of all given, silent ones included, within
// SharedPitchToleranceCents of the median reading. Of those the lowest reading is
// returned and not the middle one, because a stroke can only tighten the head. The
// reading least above the resting pitch is the lowest.
//
// The frequencies come from the detection windows, 0.05 to 0.85 s after the onset
// by default. The first 50 ms, where the pitch bends most, are not in them.
func SharedPitchHz(takes []Features, windowDB float64) (float64, error) {
	readings := make([]float64, 0, len(takes))

	for _, take := range takes {
		if partial, found := LowestStrongPartial(take.Partials, windowDB); found {
			readings = append(readings, partial.FrequencyHz)
		}
	}

	if len(readings) == 0 {
		return 0, fmt.Errorf("%w: no partial was found in any of %d", ErrNoSharedPitch, len(takes))
	}

	slices.Sort(readings)
	middle := readings[(len(readings)-1)/2]

	agreeing := make([]float64, 0, len(readings))

	for _, reading := range readings {
		if math.Abs(1200*math.Log2(reading/middle)) <= SharedPitchToleranceCents {
			agreeing = append(agreeing, reading)
		}
	}

	if 2*len(agreeing) <= len(takes) {
		return 0, fmt.Errorf("%w: only %d of %d read within %d cents of %.1f Hz, all of them %.1f to %.1f Hz",
			ErrNoSharedPitch, len(agreeing), len(takes), SharedPitchToleranceCents,
			middle, readings[0], readings[len(readings)-1])
	}

	return agreeing[0], nil
}

// pitchWindowDB is the window the pitch term reads through. It has to be
// Options.GlidePartialWindowDB, which the pitch check of a report uses, and
// TestThePitchTermReadsWhatTheReportReads fails if they drift apart.
const pitchWindowDB = 20

// pitchError is how many cents the candidate's note is from the reference's, and no
// more than a missing partial costs: beyond that it is another note, and how far away
// says nothing. A candidate without a note pays the same. A reference without one
// leaves nothing to compare.
func pitchError(reference, candidate []Partial) float64 {
	wanted, found := LowestStrongPartial(reference, pitchWindowDB)
	if !found {
		return 0
	}

	got, found := LowestStrongPartial(candidate, pitchWindowDB)
	if !found {
		return unmatchedFrequencyCents
	}

	return min(math.Abs(1200*math.Log2(got.FrequencyHz/wanted.FrequencyHz)), unmatchedFrequencyCents)
}
