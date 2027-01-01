package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"slices"
	"time"

	"github.com/cwbudde/algo-tom/tomparams"
)

type rescoreOptions struct {
	path        string
	residual    bool
	wavPath     string
	wavDuration time.Duration
	wavTake     int
	outputPath  string
}

func validateRescoreOptions(path string, residual, reportOnly, inspect, identify, checkpoint bool) error {
	if path != "" && (reportOnly || inspect || identify || checkpoint) {
		return fmt.Errorf("%w: -rescore-report cannot be combined with report-only, inspect, hessian or checkpoint modes",
			errInvalidFitOption)
	}

	if residual && path == "" {
		return fmt.Errorf("%w: -residual-analysis requires -rescore-report",
			errInvalidFitOption)
	}

	return nil
}

func runRescore(
	stdout, stderr io.Writer,
	base *evaluator,
	report Report,
	options rescoreOptions,
) error {
	best, err := rescoreReport(options.path, base, report)
	if err != nil {
		return err
	}

	report.Best = &best
	report.Search.Evaluations = 1
	report.Search.RescoredFrom = options.path

	if options.residual {
		analysis, err := analyzeResidual(report.Targets, best.Takes)
		if err != nil {
			return err
		}

		report.Residual = &analysis
	}

	_, _ = fmt.Fprintf(stderr, "rescored:  %s\n", summarize(best.Terms, report.Weights))

	return finish(stdout, stderr, report, options.wavPath, options.wavDuration,
		options.wavTake, options.outputPath)
}

// rescoreReport re-renders an archived candidate under the evaluator's current
// model overrides. The report contributes positions and velocities only; using
// its stored features or terms would make this a JSON rewrite rather than a
// measurement.
func rescoreReport(path string, base *evaluator, current Report) (Candidate, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Candidate{}, fmt.Errorf("read rescore report %s: %w", path, err)
	}

	var archived Report
	if err := json.Unmarshal(raw, &archived); err != nil {
		return Candidate{}, fmt.Errorf("decode rescore report %s: %w", path, err)
	}

	if archived.Best == nil {
		return Candidate{}, fmt.Errorf("%w: rescore report %s has no fitted candidate",
			errInvalidFitOption, path)
	}
	// Reports written before the fingerprint field existed still carry the full
	// weight set. Admit one only when that object agrees exactly; absence is not
	// permission to compare totals across weights.
	weightsMatch := archived.WeightsFingerprint == current.WeightsFingerprint
	if archived.WeightsFingerprint == "" {
		weightsMatch = reflect.DeepEqual(archived.Weights, current.Weights)
	}

	if !weightsMatch {
		return Candidate{}, fmt.Errorf("%w: rescore report %s uses weight set %s, current set is %s",
			errInvalidFitOption, path, archived.WeightsFingerprint, current.WeightsFingerprint)
	}

	if !reflect.DeepEqual(archived.Options, current.Options) {
		return Candidate{}, fmt.Errorf("%w: rescore report %s uses different objective options",
			errInvalidFitOption, path)
	}

	if archived.Search.Quality != current.Search.Quality ||
		archived.Search.DurationSeconds != current.Search.DurationSeconds {
		return Candidate{}, fmt.Errorf("%w: rescore report %s was rendered at quality %q for %g s, current run uses %q for %g s",
			errInvalidFitOption, path,
			archived.Search.Quality, archived.Search.DurationSeconds,
			current.Search.Quality, current.Search.DurationSeconds)
	}

	archivedPaths := make([]string, len(archived.References))
	currentPaths := make([]string, len(current.References))

	for index := range archived.References {
		archivedPaths[index] = archived.References[index].Path
	}

	for index := range current.References {
		currentPaths[index] = current.References[index].Path
	}

	if !slices.Equal(archivedPaths, currentPaths) {
		return Candidate{}, fmt.Errorf("%w: rescore report references %v, current run references %v",
			errInvalidFitOption, archivedPaths, currentPaths)
	}

	source := *archived.Best
	specs := tomparams.Specs()

	if len(source.Params) != len(specs) {
		return Candidate{}, fmt.Errorf("%w: rescore report has %d parameters, current bank has %d",
			errInvalidFitOption, len(source.Params), len(specs))
	}

	if len(source.Takes) != len(current.References) {
		return Candidate{}, fmt.Errorf("%w: rescore report has %d takes, current run has %d",
			errInvalidFitOption, len(source.Takes), len(current.References))
	}

	// Every bank position is a dimension here so describe applies the archived
	// value verbatim. This is not a search, and the fixed/blind annotations are
	// restored from the source after the measurement.
	scorer := newEvaluator(base)
	scorer.free = make([]int, len(specs))
	position := make([]float64, len(specs)+len(source.Takes))

	for index, spec := range specs {
		param := source.Params[index]
		if param.Index != index || param.ID != spec.ID {
			return Candidate{}, fmt.Errorf("%w: rescore report parameter %d is %q at index %d, want %q",
				errInvalidFitOption, index, param.ID, param.Index, spec.ID)
		}

		scorer.free[index] = index
		position[index] = param.Normalized
	}

	for index, take := range source.Takes {
		if take.Path != current.References[index].Path {
			return Candidate{}, fmt.Errorf("%w: rescore report take %d is %q, want %q",
				errInvalidFitOption, index+1, take.Path, current.References[index].Path)
		}

		position[len(specs)+index] = take.Velocity01
	}

	measured, err := scorer.describe(position)
	if err != nil {
		return Candidate{}, fmt.Errorf("rescore %s: %w", path, err)
	}

	for index := range measured.Params {
		measured.Params[index].Fixed = source.Params[index].Fixed
		measured.Params[index].Blind = source.Params[index].Blind
		measured.Params[index].Pinned = source.Params[index].Pinned
		measured.Params[index].PinnedAt = source.Params[index].PinnedAt
	}

	return measured, nil
}
