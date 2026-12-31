package main

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cwbudde/algo-tom/physical"
	"github.com/cwbudde/algo-tom/physical/match"
	"github.com/cwbudde/algo-tom/tomparams"
)

// anchoredEvaluator is profiledEvaluator with its targets struck on a drum of the
// given tension, and with that tension taken out of the search.
func anchoredEvaluator(t *testing.T, truth float64) *evaluator {
	t.Helper()

	base := benchEvaluator(t, 0.9)
	base.references, base.referencePaths = nil, nil
	base.bank[tomparams.ParamBatterTension] = truth

	// Soft strokes. This head is slack, and half a full strike bends it by more than the
	// 100 cents within which takes count as sharing a pitch.
	for _, velocity := range []float64{0.1, 0.2} {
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

	base.velocityGrid = []float64{0.1, 0.2}
	base.bank[tomparams.ParamBatterTension] = tomparams.Specs()[tomparams.ParamBatterTension].Default

	anchored, err := anchorPitch(base, assignmentFlag{}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}

	return newEvaluator(anchored)
}

// TestTheAnchorFindsTheTensionOfAKnownDrum is the whole option in one case: only
// the takes are given, and the tension comes back.
func TestTheAnchorFindsTheTensionOfAKnownDrum(t *testing.T) {
	t.Parallel()

	// Below the resonant head, so that the pitch is the batter's. Far above it the
	// lowest strong partial belongs to the other head and says little about this one.
	const truth = 0.35

	subject := anchoredEvaluator(t, truth)

	if slices.Contains(subject.free, tomparams.ParamBatterTension) {
		t.Fatal("the batter tension is still searched")
	}

	position := subject.position(0)
	if len(position) != subject.dimensions() {
		t.Fatalf("position of %d for %d dimensions", len(position), subject.dimensions())
	}

	candidate, err := subject.describe(position)
	if err != nil {
		t.Fatal(err)
	}

	tension := candidate.Params[tomparams.ParamBatterTension]
	if !tension.Fixed || !tension.Solved || tension.Pinned {
		t.Errorf("the tension is reported as %+v, want fixed and solved", tension)
	}

	if math.Abs(tension.Normalized-truth) > 0.02 {
		t.Errorf("solved %.4f, the takes were struck at %.4f", tension.Normalized, truth)
	}

	if candidate.Config.Batter.TensionNPerM != tension.Value {
		t.Errorf("rendered at %v N/m and reported %v N/m",
			candidate.Config.Batter.TensionNPerM, tension.Value)
	}
}

// TestTheAnchorHoldsThePitchWhileTheRestOfTheDrumMoves is what a formula for one
// head alone would fail: the other head and the air move the pitch too.
func TestTheAnchorHoldsThePitchWhileTheRestOfTheDrumMoves(t *testing.T) {
	t.Parallel()

	subject := anchoredEvaluator(t, 0.6)
	tensions := map[float64]bool{}

	for _, resonant := range []float64{0.45, 0.6, 0.9} {
		position := subject.position(0)
		position[slices.Index(subject.free, tomparams.ParamResonantTension)] = resonant
		position[slices.Index(subject.free, tomparams.ParamCavityCoupling)] = 1

		candidate, err := subject.describe(position)
		if err != nil {
			t.Fatal(err)
		}

		cents := 1200 * math.Log2(candidate.Pitch.ModelHz/subject.anchor.targetHz)
		if math.Abs(cents) > 5 {
			t.Errorf("R.TUNE %.2f: the drum is %.1f cents off the anchor", resonant, cents)
		}

		tensions[candidate.Config.Batter.TensionNPerM] = true
	}

	if len(tensions) != 3 {
		t.Errorf("the tension did not follow the other head: %v", tensions)
	}
}

// TestACandidateThatCannotReachThePitchIsNoDrum: the search must move on from it.
func TestACandidateThatCannotReachThePitchIsNoDrum(t *testing.T) {
	t.Parallel()

	subject := anchoredEvaluator(t, 0.6)
	subject.anchor = &pitchAnchor{targetHz: 2000, windowDB: subject.anchor.windowDB}

	if cost := subject.cost(subject.position(0)); !math.IsInf(cost, 1) {
		t.Errorf("cost %v, want +Inf", cost)
	}

	if _, err := subject.describe(subject.position(0)); !errors.Is(err, physical.ErrPitchUnreachable) {
		t.Errorf("describe says %v, want ErrPitchUnreachable", err)
	}
}

func TestTheAnchorRefusesWhatItCannotAnchor(t *testing.T) {
	t.Parallel()

	reference := writeSyntheticReference(t) // sounds at 118 Hz

	other := writeSyntheticReferenceTones(t, "other.wav", []tone{{260, 1, 1.5}})
	silent := writeSyntheticReferenceTones(t, "high.wav", []tone{{1400, 1, 1.5}})

	cases := map[string]struct {
		args []string
		want string
	}{
		"takes of two drums": {[]string{"-reference", other}, "share a pitch"},
		"a pitch out of range": {
			[]string{"-set", "SIZE=0.16"}, "no batter tension reaches",
		},
		"tension fixed":    {[]string{"-fix", "B.TUNE=0.5"}, "B.TUNE"},
		"tension fixed ID": {[]string{"-fix", "physicalTom.batterTension=0.5"}, "B.TUNE"},
		"tension set":      {[]string{"-set", "B.TUNE=1200"}, "B.TUNE"},
		"seeded":           {[]string{"-seeded-restarts", "1"}, "-seeded-restarts"},
		"hessian":          {[]string{"-hessian", "bank", "-checkpoint", "x"}, "-hessian"},
		"report only":      {[]string{"-report-only"}, "-report-only"},
		"rescoring":        {[]string{"-rescore-report", "x.json"}, "-rescore-report"},
	}

	for name, test := range cases {
		args := append([]string{"-anchor-pitch", "-reference", reference}, test.args...)

		err := run(args, io.Discard, io.Discard)
		if !errors.Is(err, errInvalidFitOption) || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s: got %v, want an invalid option naming %q", name, err, test.want)
		}
	}

	err := run([]string{"-anchor-pitch", "-reference", silent}, io.Discard, io.Discard)
	if !errors.Is(err, errInvalidFitOption) || !strings.Contains(err.Error(), "no batter tension reaches") {
		t.Errorf("a pitch no drum has: got %v", err)
	}
}

// TestAnAnchoredSearchKeepsToItsPitchAndItsCheckpoint runs the option through the
// command: the fit ends on pitch, a resume adopts it, and a run without the option
// is refused the file.
func TestAnAnchoredSearchKeepsToItsPitchAndItsCheckpoint(t *testing.T) {
	t.Parallel()

	reference := writeSyntheticReference(t)
	checkpoint := filepath.Join(t.TempDir(), "fit.checkpoint")
	path := filepath.Join(t.TempDir(), "report.json")
	args := tinySearch(reference, checkpoint, "-anchor-pitch", "-o", path)

	var first, stderr strings.Builder
	if err := run(args, &first, &stderr); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(stderr.String(), "0.05 to 0.85 s") {
		t.Errorf("the run does not say what the pitch was read from:\n%s", stderr.String())
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var report Report
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}

	if math.Abs(report.Search.PitchAnchorHz-118) > 0.5 {
		t.Errorf("the report records an anchor of %v Hz, want 118 Hz", report.Search.PitchAnchorHz)
	}

	if cents := 1200 * math.Log2(report.Best.Pitch.ModelHz/report.Search.PitchAnchorHz); math.Abs(cents) > 5 {
		t.Errorf("the fitted drum is %.1f cents off its anchor", cents)
	}

	shipped := tomparams.Specs()[tomparams.ParamBatterTension].Shipped
	if got := report.Baseline.Params[tomparams.ParamBatterTension]; got.Value != shipped || got.Solved {
		t.Errorf("the baseline is no longer the shipped drum: %+v", got)
	}

	var second, resumed strings.Builder
	if err := run(args, &second, &resumed); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(resumed.String(), "resuming:  2 of 2") || first.String() != second.String() {
		t.Errorf("the resumed run differs:\n%s", resumed.String())
	}

	err = run(tinySearch(reference, checkpoint), io.Discard, io.Discard)
	if !errors.Is(err, errCheckpointMismatch) || !strings.Contains(err.Error(), "pitch anchor") {
		t.Errorf("a run without the anchor on this checkpoint: got %v", err)
	}
}

// TestWithheldTakesAreScoredAtTheFittedTension guards a quiet way to be wrong: the
// scorer shares the evaluator, and an anchor left on would tune the finished bank
// again instead of scoring it.
func TestWithheldTakesAreScoredAtTheFittedTension(t *testing.T) {
	t.Parallel()

	subject := anchoredEvaluator(t, 0.6)

	scorer := withhold(subject, []string{"unseen"}, subject.references[:1], 3)
	if scorer.anchor != nil {
		t.Fatal("the scorer of withheld takes solves the tension again")
	}
}

// TestWithoutTheAnchorTheSearchIsTheOneBefore pins that the option is off unless
// asked for: the tension is a dimension, nothing about an anchor is written, and a
// candidate costs exactly what mapping, rendering and scoring it by hand gives.
func TestWithoutTheAnchorTheSearchIsTheOneBefore(t *testing.T) {
	t.Parallel()

	reference := writeSyntheticReference(t)
	path := filepath.Join(t.TempDir(), "fit.checkpoint")

	if err := run(tinySearch(reference, path), io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(string(raw), "pitchAnchor") {
		t.Error("the checkpoint of a plain search mentions an anchor, so old ones would not resume")
	}

	var checkpoint Checkpoint
	if err := json.Unmarshal(raw, &checkpoint); err != nil {
		t.Fatal(err)
	}

	bank, free, err := resolveFixed(assignmentFlag{"QUAL": 0}, true, false)
	if err != nil {
		t.Fatal(err)
	}

	if !slices.Contains(free, tomparams.ParamBatterTension) {
		t.Fatal("the batter tension is not searched")
	}

	options := match.DefaultOptions()

	_, targets, sampleRateHz, err := loadTakes([]string{reference}, match.ChannelMono, true, options)
	if err != nil {
		t.Fatal(err)
	}

	for _, restart := range checkpoint.Restarts {
		if len(restart.Position) != len(free)+1 {
			t.Fatalf("position of %d, want %d parameters and a velocity", len(restart.Position), len(free))
		}

		for index, parameter := range free {
			bank[parameter] = restart.Position[index]
		}

		drum, err := tomparams.Config(bank, tomparams.NeutralDecayAmount, sampleRateHz)
		if err != nil {
			t.Fatal(err)
		}

		model, err := physical.NewDoubleHead(drum)
		if err != nil {
			t.Fatal(err)
		}

		if err := model.Trigger(restart.Position[len(free)]); err != nil {
			t.Fatal(err)
		}

		samples := make([]float64, int(2*sampleRateHz))
		model.Render(samples)

		features, err := match.Extract(samples, sampleRateHz, options)
		if err != nil {
			t.Fatal(err)
		}

		if got := match.Distance(targets[0], features, match.DefaultWeights()).Total; got != restart.Cost {
			t.Errorf("restart %d cost %v, by hand %v", restart.Run+1, restart.Cost, got)
		}
	}
}
