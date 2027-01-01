package main

import (
	"fmt"
	"io"
	"math"
	"slices"

	"github.com/cwbudde/algo-tom/physical"
	"github.com/cwbudde/algo-tom/physical/match"
)

// The pitch check: is the fitted drum tuned like the recorded one?
//
// No term of the distance says so. Partials are paired within a wide tolerance, an
// invented partial below the reference's lowest is free, and levels are read
// against the loudest matched pair, so a drum a fifth too low can score as well as
// one in tune. Seven of the eight fits of Result 18 were such drums, and their
// reports looked like any other. See docs/physical-objective-validation.md,
// Result 26. This file reports; it changes no score.

const (
	// pitchToleranceCents is when a fit is called off pitch. A semitone, many times
	// what a listener hears: the archived fits lie within 73 cents or beyond 480,
	// so any line between those sorts them alike.
	pitchToleranceCents = 100

	// swapToleranceCents is how close the wrong mode must come to the recorded pitch
	// to be called a swap. The five archived swaps miss by 21 to 139 cents, the other
	// fits that are off by 183 and more.
	swapToleranceCents = 150
)

// The two ways to exchange the lowest two modes.
const (
	swapLow  = "the fit's (1,1) sits on the recording's (0,1)"
	swapHigh = "the fit's (0,1) sits on the recording's (1,1)"
)

// TakePitch compares the lowest strong partial of one take and of its render.
type TakePitch struct {
	// Measured is false when either side had no partial to read, and then the
	// numbers are zero because there are none.
	Measured    bool    `json:"measured"`
	ReferenceHz float64 `json:"referenceHz"`
	FittedHz    float64 `json:"fittedHz"`
	// Cents is positive when the fit is sharp.
	Cents float64 `json:"cents"`
}

// PitchSummary is the verdict over all takes, with the rule it was reached by.
type PitchSummary struct {
	Measured bool `json:"measured"`
	// ReferenceHz, FittedHz and Cents are medians over the takes that could be read.
	ReferenceHz float64 `json:"referenceHz"`
	FittedHz    float64 `json:"fittedHz"`
	Cents       float64 `json:"cents"`
	// TakesMeasured and TakesOff count the takes that could be read and those of them
	// further than ToleranceCents from the recording, either way.
	TakesMeasured int `json:"takesMeasured"`
	TakesOff      int `json:"takesOff"`
	// Off marks a fit with at least half of its takes off, or one that reads right
	// only because its fundamental is too quiet to be read; see Swap. It does not go
	// by Cents, because takes that are too low and too high cancel in a median.
	Off bool `json:"off"`
	// Swap names the mode exchange that explains the error, if one does.
	Swap string `json:"swap,omitempty"`
	// ModelHz and ModelOneOneHz are the fitted drum's own small-signal (0,1) and
	// (1,1), solved and not read off a render. Heavily damped renders can have an
	// attack peak below the drum, and these do not.
	ModelHz       float64 `json:"modelHz"`
	ModelOneOneHz float64 `json:"modelOneOneHz"`

	WindowDB       float64 `json:"windowDB"`
	ToleranceCents float64 `json:"toleranceCents"`
}

func comparePitch(reference, fitted match.Features, windowDB float64) TakePitch {
	wanted, haveReference := match.LowestStrongPartial(reference.Partials, windowDB)

	got, haveFitted := match.LowestStrongPartial(fitted.Partials, windowDB)
	if !haveReference || !haveFitted {
		return TakePitch{}
	}

	return TakePitch{
		Measured:    true,
		ReferenceHz: wanted.FrequencyHz,
		FittedHz:    got.FrequencyHz,
		Cents:       1200 * math.Log2(got.FrequencyHz/wanted.FrequencyHz),
	}
}

func summarizePitch(
	takes []TakeResult, drum physical.PhysicalDrum, options match.Options,
) (PitchSummary, error) {
	summary := PitchSummary{
		WindowDB: options.GlidePartialWindowDB, ToleranceCents: pitchToleranceCents,
	}

	var err error

	if summary.ModelHz, err = physical.PitchHz(drum, summary.WindowDB); err != nil {
		return summary, fmt.Errorf("solve the fitted drum's pitch: %w", err)
	}

	summary.ModelOneOneHz, err = physical.LowestHeardHz(drum, 1, summary.WindowDB)
	if err != nil {
		return summary, fmt.Errorf("solve the fitted drum's (1,1): %w", err)
	}

	var wanted, got, cents []float64

	for _, take := range takes {
		if take.Pitch.Measured {
			wanted = append(wanted, take.Pitch.ReferenceHz)
			got = append(got, take.Pitch.FittedHz)
			cents = append(cents, take.Pitch.Cents)

			if math.Abs(take.Pitch.Cents) > pitchToleranceCents {
				summary.TakesOff++
			}
		}
	}

	if len(cents) == 0 {
		return summary, nil
	}

	summary.Measured = true
	summary.TakesMeasured = len(cents)
	summary.ReferenceHz = lowerMedian(wanted)
	summary.FittedHz = lowerMedian(got)
	summary.Cents = lowerMedian(cents)
	summary.Swap = modeSwap(summary)
	summary.Off = 2*summary.TakesOff >= summary.TakesMeasured || summary.Swap != ""

	return summary, nil
}

// modeSwap compares the fitted drum's own modes with the recorded pitch. It uses
// the solved modes and not the render's partials, because a (0,1) the render hardly
// sounds leaves the (1,1) as its lowest strong partial, and that one is in place.
func modeSwap(summary PitchSummary) string {
	cents := func(frequencyHz float64) float64 {
		return 1200 * math.Log2(frequencyHz/summary.ReferenceHz)
	}

	fundamental := cents(summary.ModelHz)
	apart := cents(summary.ModelOneOneHz) - fundamental

	switch {
	case fundamental < -pitchToleranceCents && math.Abs(fundamental+apart) <= swapToleranceCents:
		return swapLow
	case fundamental > pitchToleranceCents && math.Abs(fundamental-apart) <= swapToleranceCents:
		return swapHigh
	}

	return ""
}

// lowerMedian returns one of the values, so that a median over takes is a reading
// somebody can find in the table.
func lowerMedian(values []float64) float64 {
	sorted := slices.Sorted(slices.Values(values))

	return sorted[(len(sorted)-1)/2]
}

// writePitch prints the check for every take and then the verdict.
func writePitch(stdout io.Writer, best Candidate) {
	_, _ = fmt.Fprintf(stdout,
		"\npitch, the lowest strong partial (within %.0f dB of the loudest):\n%-40s %12s %12s %8s\n",
		best.Pitch.WindowDB, "REFERENCE", "RECORDED Hz", "FITTED Hz", "CENTS")

	for _, take := range best.Takes {
		if !take.Pitch.Measured {
			_, _ = fmt.Fprintf(stdout, "%-40s %12s\n", take.Path, "not read")

			continue
		}

		_, _ = fmt.Fprintf(stdout, "%-40s %12.1f %12.1f %+8.0f\n",
			take.Path, take.Pitch.ReferenceHz, take.Pitch.FittedHz, take.Pitch.Cents)
	}

	_, _ = fmt.Fprintf(stdout, "the fitted drum's own (0,1) is at %.1f Hz and its (1,1) at %.1f Hz.\n",
		best.Pitch.ModelHz, best.Pitch.ModelOneOneHz)

	switch {
	case !best.Pitch.Measured:
		_, _ = fmt.Fprintf(stdout, "WARNING: the pitch could not be read, so nothing says this drum is in tune.\n")
	case best.Pitch.Off:
		// A swap can hide behind readings that are all in tune.
		count := ""
		if best.Pitch.TakesOff > 0 {
			count = fmt.Sprintf(" on %d of %d takes", best.Pitch.TakesOff, best.Pitch.TakesMeasured)
		}

		_, _ = fmt.Fprintf(stdout,
			"WARNING: the pitch is off%s. The median render reads %+.0f cents, "+
				"the drum itself %+.0f (tolerance %.0f). The total does not show this.\n",
			count, best.Pitch.Cents, 1200*math.Log2(best.Pitch.ModelHz/best.Pitch.ReferenceHz),
			best.Pitch.ToleranceCents)

		if best.Pitch.Swap != "" {
			_, _ = fmt.Fprintf(stdout,
				"  This matches a swap: %s. The batter tension is in the wrong basin.\n", best.Pitch.Swap)
		}
	default:
		writeStrayTakes(stdout, best.Pitch, "")
	}
}

// writeStrayTakes warns of single takes that are off in a fit that is not. kind is
// empty or ends in a space.
func writeStrayTakes(stdout io.Writer, pitch PitchSummary, kind string) {
	if pitch.TakesOff == 0 {
		return
	}

	verb := "are"
	if pitch.TakesOff == 1 {
		verb = "is"
	}

	_, _ = fmt.Fprintf(stdout, "WARNING: %d of %d %stakes %s off pitch by more than %.0f cents.\n",
		pitch.TakesOff, pitch.TakesMeasured, kind, verb, pitch.ToleranceCents)
}
