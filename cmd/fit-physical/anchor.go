package main

import (
	"fmt"
	"io"
	"math"
	"math/rand"
	"slices"

	"github.com/cwbudde/algo-tom/physical"
	"github.com/cwbudde/algo-tom/physical/match"
	"github.com/cwbudde/algo-tom/tomparams"
)

// -anchor-pitch takes the batter tension out of the search and solves it, for every
// candidate, so that the drum sounds at the pitch the takes were measured at.
//
// Searched freely, the tension settles in whichever basin the start falls into, and
// the distance hardly tells a drum in tune from one a fifth too low (Result 26). But
// the pitch is the one thing about the drum that can be read straight off the
// recording, and once the other parameters are given it leaves one tension.
//
// Solved per candidate rather than once: the resonant head and the air spring move
// the pitch too and are still searched, so a tension fixed beforehand would be right
// for one setting of them. The inversion is the model's own linear two-head system
// and not a formula for one membrane; see physical.TensionForPitch.
//
// What it cannot do is notice that the measured partial is not the fundamental. It
// makes every candidate agree with the reading, a wrong reading included.

// pitchAnchor is the pitch every candidate is tuned to. Never written after it is
// built, so the evaluators of all restarts share one.
type pitchAnchor struct {
	targetHz float64
	windowDB float64
}

// anchorProbes is how many random banks are tried to tell a pitch the drum does not
// have from one that only some settings of the other parameters miss.
const anchorProbes = 64

// anchorConflicts refuses the modes that would ignore the anchor or contradict it.
func anchorConflicts(reportOnly, rescore, hessian, seeded bool) error {
	for _, conflict := range []struct {
		given  bool
		name   string
		reason string
	}{
		{reportOnly, "-report-only", "which measures the shipped drum and searches nothing"},
		{rescore, "-rescore-report", "which holds the archived bank fixed"},
		{hessian, "-hessian", "which would differentiate along a moving tension"},
		{seeded, "-seeded-restarts", "which chooses the tension from the partials in its own way"},
	} {
		if conflict.given {
			return fmt.Errorf("%w: -anchor-pitch cannot be combined with %s, %s",
				errInvalidFitOption, conflict.name, conflict.reason)
		}
	}

	return nil
}

// anchorPitch reads the pitch off the fitted takes and returns base with its batter
// tension tied to it.
func anchorPitch(base *evaluator, fixed assignmentFlag, stderr io.Writer) (*evaluator, error) {
	spec := tomparams.Specs()[tomparams.ParamBatterTension]

	for name := range fixed {
		if name == spec.ID || name == spec.Label {
			return nil, fmt.Errorf("%w: -anchor-pitch solves %s, which is also given a value",
				errInvalidFitOption, spec.Label)
		}
	}

	windowDB := base.options.GlidePartialWindowDB

	measured, err := match.SharedPitchHz(base.references, windowDB)
	if err != nil {
		return nil, fmt.Errorf("%w: -anchor-pitch: %w", errInvalidFitOption, err)
	}

	anchored := *base
	anchored.free = slices.DeleteFunc(slices.Clone(base.free), func(index int) bool {
		return index == tomparams.ParamBatterTension
	})

	if len(anchored.free) == 0 {
		return nil, fmt.Errorf("%w: every parameter but the anchored %s is fixed, leaving nothing to search",
			errInvalidFitOption, spec.Label)
	}

	// Rounded to a fourteenth of a cent at the lowest pitch a tom has, so that the
	// value in a checkpoint survives the last-bit changes -inspect tolerates.
	anchored.anchor = &pitchAnchor{targetHz: math.Round(measured*100) / 100, windowDB: windowDB}

	reached, reason := anchored.anchorReach()
	if reached == 0 {
		return nil, fmt.Errorf("%w: -anchor-pitch: %w", errInvalidFitOption, reason)
	}

	_, _ = fmt.Fprintf(stderr,
		"anchor:    %s is solved so that the drum's (0,1) is at %.2f Hz, the lowest of the takes' "+
			"readings %.2f to %.2f s after the onset, past the sharp start of a hard stroke; "+
			"%d of %d random banks reach it\n",
		spec.Label, anchored.anchor.targetHz, base.options.SustainStartSecs,
		base.options.SustainEndSecs, reached, anchorProbes)

	return &anchored, nil
}

// anchorReach counts the random banks that can be tuned to the anchor, and returns
// why the shipped one or, failing that, the last random one could not.
func (e *evaluator) anchorReach() (int, error) {
	probe := newEvaluator(e)
	random := rand.New(rand.NewSource(1))
	_, reason := probe.config()
	reached := 0

	for range anchorProbes {
		for _, index := range probe.free {
			probe.bank[index] = random.Float64()
		}

		_, err := probe.config()
		if err == nil {
			reached++
		} else if reason == nil {
			reason = err
		}
	}

	return reached, reason
}

// tune writes the anchored tension into the bank, given the drum the rest of the
// bank describes.
func (e *evaluator) tune(drum physical.PhysicalDrum) error {
	spec := tomparams.Specs()[tomparams.ParamBatterTension]

	tension, err := physical.TensionForPitch(drum,
		e.anchor.targetHz, e.anchor.windowDB, spec.Min, spec.Max)
	if err != nil {
		return err
	}

	e.bank[tomparams.ParamBatterTension] = spec.Unmap(tension)

	return nil
}
