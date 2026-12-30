// Command split-budget reads finished fit-physical checkpoints and compares one
// search run to its end with several shorter ones of the same total cost, best
// kept, and with a race between three. It is the evaluation of Results 20 and 21
// in docs/physical-objective-validation.md.
//
//	go run ./scripts/split-budget <checkpoint>...
//
// It needs no shorter runs: under mayfly's "ma" variant a search never looks at
// its iteration budget, so its first n iterations are the n-iteration search
// under the same seed. That does not hold for the other variants.
package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
)

// What one search costs at -pop 12: 24 starting points, then 37 candidates per
// iteration.
const (
	startCost     = 24
	iterationCost = 37
)

var errInput = errors.New("invalid input")

// splits are the ways of spending the budget. Each costs at most the 764
// candidates of the first.
var splits = []struct{ searches, iterations int }{{1, 20}, {2, 9}, {3, 6}, {4, 4}, {5, 3}}

// The race of Result 21: three searches, of which only the one leading after
// raceHeat iterations goes on, to raceEnd. That is 738 candidates.
const (
	raceSearches = 3
	raceHeat     = 3
	raceEnd      = 12
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "split-budget: %v\n", err)
		os.Exit(1)
	}
}

func run(paths []string) error {
	curves := make([][]float64, 0, len(paths))

	for _, path := range paths {
		curve, err := convergence(path)
		if err != nil {
			return err
		}

		curves = append(curves, curve)
	}

	fmt.Printf("%d searches\n%8s %10s %10s %8s\n", len(curves), "searches", "iterations", "candidates", "expected")

	for _, split := range splits {
		if len(curves) < split.searches {
			continue // not enough searches to pick from
		}

		totals := make([]float64, 0, len(curves))
		for _, curve := range curves {
			totals = append(totals, curve[split.iterations-1])
		}

		fmt.Printf("%8d %10d %10d %8.3f\n", split.searches, split.iterations,
			split.searches*(startCost+iterationCost*split.iterations),
			expectedBest(totals, split.searches))
	}

	if len(curves) >= raceSearches {
		fmt.Printf("%8s %10s %10d %8.3f\n", "race", fmt.Sprintf("%d to %d", raceHeat, raceEnd),
			raceSearches*(startCost+iterationCost*raceHeat)+iterationCost*(raceEnd-raceHeat),
			expectedRace(curves))
	}

	return nil
}

// expectedRace is the mean total of the race over every way of picking its
// entrants.
func expectedRace(curves [][]float64) float64 {
	ranked := slices.Clone(curves)
	slices.SortStableFunc(ranked, func(left, right []float64) int {
		return cmp.Compare(left[raceHeat-1], right[raceHeat-1])
	})

	sum, ways := 0.0, 0.0

	for index, curve := range ranked {
		// The races this one leads are those whose other entrants rank below it.
		races := binomial(len(ranked)-index-1, raceSearches-1)
		sum += races * curve[raceEnd-1]
		ways += races
	}

	return sum / ways
}

// convergence is the best total after each iteration of a one-restart search.
func convergence(path string) ([]float64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var checkpoint struct {
		Restarts []struct {
			Complete    bool      `json:"complete"`
			Convergence []float64 `json:"convergence"`
		} `json:"restarts"`
	}

	if err := json.Unmarshal(data, &checkpoint); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	if len(checkpoint.Restarts) != 1 || !checkpoint.Restarts[0].Complete ||
		len(checkpoint.Restarts[0].Convergence) != splits[0].iterations {
		return nil, fmt.Errorf("%w: %s is not one finished search of %d iterations",
			errInput, path, splits[0].iterations)
	}

	return checkpoint.Restarts[0].Convergence, nil
}

// expectedBest is the mean, over every way of picking count of the totals, of
// the lowest one picked.
func expectedBest(totals []float64, count int) float64 {
	sorted := slices.Sorted(slices.Values(totals))
	sum, ways := 0.0, 0.0

	for index, total := range sorted {
		// The picks whose lowest is this one take the rest from those above it.
		picks := binomial(len(sorted)-index-1, count-1)
		sum += picks * total
		ways += picks
	}

	return sum / ways
}

func binomial(items, picked int) float64 {
	if picked > items {
		return 0
	}

	result := 1.0
	for i := range picked {
		result = result * float64(items-i) / float64(i+1)
	}

	return result
}
