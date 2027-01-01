package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-tom/physical/match"
)

// profiledEvaluator targets the evaluator's own renders at known velocities, so
// the right answer for each take is on the grid and scores zero.
func profiledEvaluator(t *testing.T, grid []float64, struck ...float64) *evaluator {
	t.Helper()

	base := benchEvaluator(t, 0.9)
	base.references = nil
	base.referencePaths = nil

	for _, velocity := range struck {
		samples, err := base.render(velocity)
		if err != nil {
			t.Fatal(err)
		}

		target, err := match.Extract(samples, base.sampleRateHz, base.options)
		if err != nil {
			t.Fatal(err)
		}

		base.references = append(base.references, target)
		base.referencePaths = append(base.referencePaths, "take")
	}

	base.velocityGrid = grid

	return newEvaluator(base)
}

func TestProfiledVelocityIsTheBestOnTheGrid(t *testing.T) {
	t.Parallel()

	grid := velocityGrid(3)
	if want := []float64{1.0 / 3, 2.0 / 3, 1}; !slices.Equal(grid, want) {
		t.Fatalf("velocityGrid(3) = %v, want %v", grid, want)
	}

	subject := profiledEvaluator(t, grid, grid[2], grid[0])

	if got, want := subject.dimensions(), len(subject.free); got != want {
		t.Errorf("dimensions() = %d, want the %d bank parameters and no velocity", got, want)
	}

	position := subject.position(defaultVelocity)

	candidate, err := subject.describe(position)
	if err != nil {
		t.Fatal(err)
	}

	for index, want := range []float64{grid[2], grid[0]} {
		if got := candidate.Takes[index].Velocity01; got != want {
			t.Errorf("take %d: velocity %.3f, want the %.3f it was struck at", index, got, want)
		}

		if total := candidate.Terms.Total; total != 0 {
			t.Errorf("take %d: the drum scores %.4f against its own render", index, total)
		}
	}

	if cost := subject.cost(position); cost != candidate.Terms.Total {
		t.Errorf("cost() = %v but describe() totals %v", cost, candidate.Terms.Total)
	}
}

func TestVelocityProfilingIsPartOfTheFingerprint(t *testing.T) {
	t.Parallel()

	searched, profiled := Fingerprint{}, Fingerprint{ProfiledVelocities: 12}
	if field := searched.disagreement(profiled); !strings.HasPrefix(field, "profiled velocities") {
		t.Errorf("disagreement() = %q, want it to name the profiled velocities", field)
	}
}

// TestYardsticksScoreRecordingsAgainstTheWithheldTakes builds three fitted takes
// of which the second is the medoid, and checks both yardsticks against distances
// taken directly.
func TestYardsticksScoreRecordingsAgainstTheWithheldTakes(t *testing.T) {
	t.Parallel()

	grid := velocityGrid(4)
	fitted := profiledEvaluator(t, grid, grid[0], grid[1], grid[3])
	withheld := profiledEvaluator(t, grid, grid[2])

	got := recordingYardsticks(fitted, withheld)

	total := func(reference, candidate match.Features) float64 {
		return match.Distance(reference, candidate, fitted.weights).Total
	}

	medoid, lowest := -1, 0.0

	for candidate := range fitted.references {
		sum := 0.0
		for reference := range fitted.references {
			sum += total(fitted.references[reference], fitted.references[candidate])
		}

		if medoid < 0 || sum < lowest {
			medoid, lowest = candidate, sum
		}
	}

	if want := total(withheld.references[0], fitted.references[medoid]); got.SingleTakeTotal != want {
		t.Errorf("single take total = %v, want %v", got.SingleTakeTotal, want)
	}

	nearest := total(withheld.references[0], fitted.references[0])
	for _, candidate := range fitted.references[1:] {
		nearest = min(nearest, total(withheld.references[0], candidate))
	}

	if got.NearestTakeTotal != nearest {
		t.Errorf("nearest take total = %v, want %v", got.NearestTakeTotal, nearest)
	}
}

// TestWithheldTakesAreScoredAndNeverFitted runs the command twice, with and
// without a withheld take. The fit has to come out identical: a withheld take
// that moved it would not be withheld.
func TestWithheldTakesAreScoredAndNeverFitted(t *testing.T) {
	t.Parallel()

	fitted := writeNamedSyntheticReference(t, "fitted.wav")
	withheld := writeNamedSyntheticReference(t, "withheld.wav")

	fit := func(extra ...string) Report {
		path := filepath.Join(t.TempDir(), "report.json")
		args := []string{
			"-reference", fitted, "-restarts", "1", "-iterations", "1", "-pop", "4",
			"-duration", "2", "-progress", "0", "-o", path,
			"-profile-velocities", "-velocity-grid", "2",
		}

		if err := run(append(args, extra...), io.Discard, io.Discard); err != nil {
			t.Fatal(err)
		}

		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}

		var report Report
		if err := json.Unmarshal(raw, &report); err != nil {
			t.Fatal(err)
		}

		return report
	}

	plain, scored := fit(), fit("-holdout", withheld)

	if plain.Best.Terms.Total != scored.Best.Terms.Total {
		t.Errorf("withholding a take moved the fit from %v to %v",
			plain.Best.Terms.Total, scored.Best.Terms.Total)
	}

	if plain.Holdout != nil {
		t.Error("a run without -holdout reports one")
	}

	if scored.Holdout == nil || len(scored.Holdout.Fitted.Takes) != 1 ||
		scored.Holdout.Fitted.Takes[0].Path != withheld {
		t.Fatalf("holdout = %+v, want the withheld take scored", scored.Holdout)
	}

	// The two files hold the same hit, so the bank has to score the same on
	// both and the recording has to be a perfect prediction of its copy.
	if got, want := scored.Holdout.Fitted.Terms.Total, scored.Best.Terms.Total; got != want {
		t.Errorf("the withheld copy scores %v, the fitted original %v", got, want)
	}

	if scored.Holdout.Yardsticks.SingleTakeTotal != 0 {
		t.Errorf("a take scores %v against its own copy", scored.Holdout.Yardsticks.SingleTakeTotal)
	}

	if scored.Search.ProfiledVelocities != 2 {
		t.Errorf("search records %d profiled velocities, want 2", scored.Search.ProfiledVelocities)
	}
}

func TestHoldoutOptionsAreValidated(t *testing.T) {
	t.Parallel()

	take := writeNamedSyntheticReference(t, "take.wav")

	for name, extra := range map[string][]string{
		"withheld and fitted": {"-holdout", take},
		"one-point grid":      {"-profile-velocities", "-velocity-grid", "1"},
		"with hessian":        {"-profile-velocities", "-hessian", "free", "-checkpoint", "x"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if err := run(tinySearch(take, "", extra...), io.Discard, io.Discard); !errors.Is(err, errInvalidFitOption) {
				t.Errorf("error = %v, want errInvalidFitOption", err)
			}
		})
	}
}

// TestWithheldTakesAreScoredWithoutThePitchTerm: two searches under different weights
// can only be compared on a score both of them are given.
func TestWithheldTakesAreScoredWithoutThePitchTerm(t *testing.T) {
	t.Parallel()

	take := writeNamedSyntheticReference(t, "take.wav")
	withheld := writeNamedSyntheticReference(t, "withheld.wav")
	path := filepath.Join(t.TempDir(), "report.json")

	if err := run([]string{
		"-reference", take, "-holdout", withheld, "-restarts", "1", "-iterations", "1", "-pop", "4",
		"-duration", "2", "-progress", "0", "-o", path,
		"-profile-velocities", "-velocity-grid", "2", "-pitch-term",
	}, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var report Report
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}

	if got := report.Gates.Pitch; got != pitchGateCents {
		t.Errorf("the report gives the pitch a gate of %v, want %v", got, pitchGateCents)
	}

	// The terms are those of the search's own weights ...
	fitted := report.Best.Takes[0]
	if want := match.Distance(report.Targets[0], fitted.Features, report.Weights); fitted.Terms != want {
		t.Errorf("the fitted take scores %+v, want %+v", fitted.Terms, want)
	}

	// ... and on the withheld copy of the same hit those of the default ones.
	held := report.Holdout.Fitted.Takes[0]
	if want := match.Distance(report.Targets[0], held.Features, match.DefaultWeights()); held.Terms != want {
		t.Errorf("the withheld take scores %+v, want %+v", held.Terms, want)
	}

	if got, want := report.Holdout.WeightsFingerprint, weightsFingerprint(match.DefaultWeights(), match.DefaultOptions().Noise); got != want {
		t.Errorf("the withheld score names weight set %s, want %s", got, want)
	}

	if report.WeightsFingerprint == report.Holdout.WeightsFingerprint {
		t.Error("the search was not scored with the term")
	}
}

func TestThePitchTermCannotBeDifferentiated(t *testing.T) {
	t.Parallel()

	take := writeNamedSyntheticReference(t, "take.wav")

	err := run(tinySearch(take, "x", "-pitch-term", "-hessian", "free"), io.Discard, io.Discard)
	if !errors.Is(err, errInvalidFitOption) || !strings.Contains(err.Error(), "-pitch-term") {
		t.Errorf("error = %v, want one that names -pitch-term", err)
	}
}
