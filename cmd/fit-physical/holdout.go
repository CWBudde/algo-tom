package main

import (
	"fmt"
	"io"
	"math"

	"github.com/cwbudde/algo-tom/physical"
	"github.com/cwbudde/algo-tom/physical/match"
)

// Two things a joint fit's own total cannot say: whether the bank describes the
// drum or only the takes it was fitted to, and whether it describes the drum
// better than another recording of it does. This file measures both.

// Holdout is a fitted bank scored on takes the search never saw.
//
// A withheld take's strike velocity is as unknown as a fitted one's, so it is
// still chosen here, off a grid. That is one free number per take against the
// bank's fourteen shared ones, and the baseline and both yardsticks are reported
// beside it so that nothing has to be read alone.
//
// It is scored under match.DefaultWeights, with or without -pitch-term, and so are
// the velocities chosen. Fits searched under different weights have to be given one
// score to be compared by.
type Holdout struct {
	// WeightsFingerprint is that of the weights the withheld takes are scored under.
	WeightsFingerprint string `json:"weightsFingerprint"`

	VelocityGrid int         `json:"velocityGrid"`
	Fitted       Candidate   `json:"fitted"`
	Baseline     match.Terms `json:"baseline"`
	Yardsticks   Yardsticks  `json:"yardsticks"`
}

// Yardsticks is how well the fitted *recordings* predict the withheld ones.
type Yardsticks struct {
	// SingleTake is the fitted take closest to all the other fitted takes, chosen
	// without looking at the withheld ones. A bank that cannot beat it carries
	// less about the drum than one file does.
	SingleTake      string  `json:"singleTake"`
	SingleTakeTotal float64 `json:"singleTakeTotal"`
	// NearestTakeTotal lets every withheld take pick its own best match among the
	// fitted ones. It is the harder standard, and the fairer one for a model that
	// is also allowed to pick a velocity per take.
	NearestTakeTotal float64 `json:"nearestTakeTotal"`
}

// velocityGrid is count velocities evenly spaced over (0, 1]. Zero is left out
// because it is not a quiet strike but no strike at all.
func velocityGrid(count int) []float64 {
	grid := make([]float64, count)
	for index := range grid {
		grid[index] = float64(index+1) / float64(count)
	}

	return grid
}

// measureProfiled gives every take the grid velocity that scores best for it.
//
// Velocity is a nuisance parameter: nothing downstream reads it, and two searches
// over the same takes returned velocity vectors that correlated at +0.15. Given
// the bank the takes are independent of each other, so the best velocity per take
// is a one-dimensional problem that a grid settles, and the whole grid costs the
// same however many takes there are. A take no grid point can sound is left
// without partials, which cost already reads as "not a drum".
func (e *evaluator) measureProfiled(model *physical.DoubleHead) ([]match.Features, error) {
	best := make([]float64, len(e.references))
	for index := range best {
		best[index] = math.Inf(1)
		e.rendered[index] = match.Features{}
		e.velocities[index] = 0
	}

	for step, velocity := range e.velocityGrid {
		if step > 0 {
			model.Reset()
		}

		if err := e.renderWith(model, velocity); err != nil {
			return nil, err
		}

		features, err := match.Extract(e.buffer, e.sampleRateHz, e.options)
		if err != nil {
			return nil, err
		}

		if len(features.Partials) == 0 {
			continue
		}

		for index, reference := range e.references {
			if total := match.Distance(reference, features, e.weights).Total; total < best[index] {
				best[index] = total
				e.rendered[index] = features
				e.velocities[index] = velocity
			}
		}
	}

	return e.rendered, nil
}

// withhold builds the evaluator that scores finished banks on unseen takes. It
// treats every bank entry as given, fixed ones included.
func withhold(base *evaluator, paths []string, targets []match.Features, grid int) *evaluator {
	scorer := *base
	scorer.references = targets
	scorer.referencePaths = paths
	scorer.velocityGrid = velocityGrid(grid)
	scorer.anchor = nil
	scorer.weights = match.DefaultWeights()
	scorer.free = make([]int, len(base.bank))

	for index := range scorer.free {
		scorer.free[index] = index
	}

	return newEvaluator(&scorer)
}

func bankPosition(candidate Candidate) []float64 {
	position := make([]float64, len(candidate.Params))
	for index, param := range candidate.Params {
		position[index] = param.Normalized
	}

	return position
}

// scoreHoldout measures the fitted and the shipped bank on the withheld takes.
func scoreHoldout(fitted, withheld *evaluator, best, baseline Candidate) (*Holdout, error) {
	scored, err := withheld.describe(bankPosition(best))
	if err != nil {
		return nil, fmt.Errorf("score the withheld takes: %w", err)
	}

	shipped, err := withheld.describe(bankPosition(baseline))
	if err != nil {
		return nil, fmt.Errorf("score the shipped bank on the withheld takes: %w", err)
	}

	for index := range scored.Params {
		scored.Params[index] = best.Params[index]
	}

	return &Holdout{
		WeightsFingerprint: weightsFingerprint(withheld.weights, withheld.options.Noise),

		VelocityGrid: len(withheld.velocityGrid),
		Fitted:       scored,
		Baseline:     shipped.Terms,
		Yardsticks:   recordingYardsticks(fitted, withheld),
	}, nil
}

func recordingYardsticks(fitted, withheld *evaluator) Yardsticks {
	score := func(references []match.Features, candidate match.Features) float64 {
		sum := 0.0
		for _, reference := range references {
			sum += match.Distance(reference, candidate, withheld.weights).Total
		}

		return sum / float64(len(references))
	}

	medoid, lowest := 0, math.Inf(1)

	for index, candidate := range fitted.references {
		if total := score(fitted.references, candidate); total < lowest {
			medoid, lowest = index, total
		}
	}

	nearest := 0.0

	for _, reference := range withheld.references {
		closest := math.Inf(1)
		for _, candidate := range fitted.references {
			closest = min(closest, match.Distance(reference, candidate, withheld.weights).Total)
		}

		nearest += closest
	}

	return Yardsticks{
		SingleTake:       fitted.referencePaths[medoid],
		SingleTakeTotal:  score(withheld.references, fitted.references[medoid]),
		NearestTakeTotal: nearest / float64(len(withheld.references)),
	}
}

// writeHoldout prints the withheld scores. searched is the weight set of the search.
func writeHoldout(stdout io.Writer, holdout *Holdout, searched string) {
	if holdout == nil {
		return
	}

	_, _ = fmt.Fprintf(stdout,
		"\nwithheld takes (%d, never fitted; velocity picked from %d per take):\n",
		len(holdout.Fitted.Takes), holdout.VelocityGrid)

	if holdout.WeightsFingerprint != searched {
		_, _ = fmt.Fprintf(stdout, "  scored without the pitch term, under weight set %s\n", holdout.WeightsFingerprint)
	}

	for _, row := range []struct {
		name  string
		total float64
	}{
		{"fitted bank", holdout.Fitted.Terms.Total},
		{"shipped bank", holdout.Baseline.Total},
		{"one fitted take", holdout.Yardsticks.SingleTakeTotal},
		{"nearest fitted take", holdout.Yardsticks.NearestTakeTotal},
	} {
		_, _ = fmt.Fprintf(stdout, "  %-20s %8.3f\n", row.name, row.total)
	}

	writeStrayTakes(stdout, holdout.Fitted.Pitch, "withheld ")
}
