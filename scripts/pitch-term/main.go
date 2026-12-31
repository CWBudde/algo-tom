// Command pitch-term calculates what two possible terms about pitch would have said
// of drums that are already fitted. It is the tool of
// docs/physical-objective-validation.md, Result 31, and changes no score.
//
//	go run ./scripts/pitch-term -takes reference/tt08x08/lp/hd <report of cmd/fit-physical>...
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cwbudde/algo-tom/physical/match"
)

const (
	// pitchCapCents is what the objective charges for a partial that is missing.
	pitchCapCents = 120
	// agreeCents and agreeTakes are rule 1: how close the two channels of a hit must
	// read, and in how many takes.
	agreeCents = 100
	agreeTakes = 15

	pitchStep  = 5
	tooLowStep = 0.05
)

var (
	errUsage  = errors.New("usage: pitch-term -takes <directory of stereo takes> <reports>")
	errStored = errors.New("the stored score does not come out again")
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "pitch-term: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("pitch-term", flag.ContinueOnError)

	takes := flags.String("takes", "", "directory of the stereo takes the gates are measured on")
	if err := flags.Parse(args); err != nil {
		return err
	}

	paths, err := filepath.Glob(filepath.Join(*takes, "v*.wav"))
	if err != nil {
		return err
	}

	if *takes == "" || len(paths) == 0 {
		return errUsage
	}

	pitchGate, tooLowGate, err := measureGates(paths, out)
	if err != nil {
		return err
	}

	banks := make([]bank, 0, flags.NArg())

	for _, path := range flags.Args() {
		read, err := readBank(path)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}

		banks = append(banks, read)
	}

	if len(banks) > 0 {
		writeBanks(banks, pitchGate, tooLowGate, out)
	}

	return nil
}

func centsBetween(reference, candidate float64) float64 {
	return 1200 * math.Log2(candidate/reference)
}

// pitchTerm is term A.
func pitchTerm(reference, candidate match.Features) float64 {
	window := match.DefaultOptions().GlidePartialWindowDB

	wanted, found := match.LowestStrongPartial(reference.Partials, window)
	if !found {
		return 0
	}

	got, found := match.LowestStrongPartial(candidate.Partials, window)
	if !found {
		return pitchCapCents
	}

	return min(math.Abs(centsBetween(wanted.FrequencyHz, got.FrequencyHz)), pitchCapCents)
}

// tooLowTerm is term B: the objective's share of invented partials, with the ones
// below the reference's lowest counted too. Which partial is invented comes from the
// objective's own matching.
func tooLowTerm(reference, candidate match.Features) float64 {
	if len(reference.Partials) == 0 {
		return 0
	}

	low, high := reference.Partials[0].FrequencyHz, reference.Partials[0].FrequencyHz
	for _, partial := range reference.Partials {
		low, high = min(low, partial.FrequencyHz), max(high, partial.FrequencyHz)
	}

	// The level at which the detector stops finding partials, from which the
	// objective counts how audible one is.
	audibility := func(index int) float64 {
		return max(0, candidate.Partials[index].LevelDB-match.DefaultOptions().PartialFloorDB)
	}

	explained := match.Explain(reference, candidate, match.DefaultWeights())
	invented, total := 0.0, 0.0

	for _, index := range explained.SpuriousCandIndices {
		invented += audibility(index)
	}

	for _, index := range explained.UnclaimedOutsideBandIndices {
		if candidate.Partials[index].FrequencyHz < low {
			invented += audibility(index)
		}
	}

	for index, partial := range candidate.Partials {
		if partial.FrequencyHz <= high {
			total += audibility(index)
		}
	}

	if total <= 0 {
		return 0
	}

	return invented / total
}

// ninetieth is the nearest-rank 90th percentile, as cmd/measure-objective takes it.
func ninetieth(values []float64) float64 {
	ordered := slices.Clone(values)
	slices.Sort(ordered)

	return ordered[int(math.Ceil(0.9*float64(len(ordered))))-1]
}

// gateOf rounds the percentile up, and to one step at least: a weight is 1/gate.
func gateOf(values []float64, step float64) float64 {
	return max(step, step*math.Ceil(ninetieth(values)/step-1e-9))
}

func measureGates(paths []string, out io.Writer) (pitchGate, tooLowGate float64, err error) {
	var pitch, tooLow, today []float64

	strongAgree, lowestAgree := 0, 0
	window := match.DefaultOptions().GlidePartialWindowDB

	_, _ = fmt.Fprintf(out, "%-8s %12s %12s %12s %12s\n",
		"take", "strong L", "strong R", "lowest L", "lowest R")

	for _, path := range paths {
		var sides [2]match.Features

		for index, channel := range []match.Channel{match.ChannelLeft, match.ChannelRight} {
			take, err := match.LoadReference(path, channel)
			if err != nil {
				return 0, 0, fmt.Errorf("%s: %w", path, err)
			}

			if take.Channels != 2 {
				return 0, 0, fmt.Errorf("%s: %w", path, errUsage)
			}

			sides[index], err = match.Extract(take.Samples, take.SampleRateHz, match.DefaultOptions())
			if err != nil {
				return 0, 0, fmt.Errorf("%s: %w", path, err)
			}
		}

		var strong, lowest [2]float64

		for index, side := range sides {
			if partial, found := match.LowestStrongPartial(side.Partials, window); found {
				strong[index] = partial.FrequencyHz
				lowest[index] = side.Partials[0].FrequencyHz
			}
		}

		strongAgree += agree(strong)
		lowestAgree += agree(lowest)

		for _, pair := range [][2]match.Features{{sides[0], sides[1]}, {sides[1], sides[0]}} {
			pitch = append(pitch, pitchTerm(pair[0], pair[1]))
			tooLow = append(tooLow, tooLowTerm(pair[0], pair[1]))
			today = append(today, match.Distance(pair[0], pair[1], match.DefaultWeights()).Spurious)
		}

		_, _ = fmt.Fprintf(out, "%-8s %12.1f %12.1f %12.1f %12.1f\n",
			strings.TrimSuffix(filepath.Base(path), ".wav"), strong[0], strong[1], lowest[0], lowest[1])
	}

	pitchGate, tooLowGate = gateOf(pitch, pitchStep), gateOf(tooLow, tooLowStep)

	_, _ = fmt.Fprintf(out, "\nA pitch:   p90 %.2f cents, gate %.0f, channels agree in %d of %d, usable %v\n",
		ninetieth(pitch), pitchGate, strongAgree, len(paths), strongAgree >= agreeTakes)
	_, _ = fmt.Fprintf(out, "B too low: p90 %.3f, gate %.2f, channels agree in %d of %d, usable %v (today's term: p90 %.3f)\n\n",
		ninetieth(tooLow), tooLowGate, lowestAgree, len(paths), lowestAgree >= agreeTakes, ninetieth(today))

	return pitchGate, tooLowGate, nil
}

// agree is 1 when both channels were read and lie within agreeCents.
func agree(hz [2]float64) int {
	if hz[0] > 0 && hz[1] > 0 && math.Abs(centsBetween(hz[0], hz[1])) <= agreeCents {
		return 1
	}

	return 0
}

// bank is one fitted drum. The terms are means over its takes, as its total is.
type bank struct {
	name                    string
	half                    string
	off                     bool
	cents                   float64
	total                   float64
	spurious, pitch, tooLow float64
}

func (b bank) withPitch(gate float64) float64 { return b.total + b.pitch/gate }

func (b bank) withTooLow(gate float64) float64 {
	return b.total - b.spurious*match.DefaultWeights().Spurious + b.tooLow/gate
}

// fitted is the part of a report of cmd/fit-physical that is needed here.
type fitted struct {
	Weights match.Weights    `json:"weights"`
	Targets []match.Features `json:"targets"`
	Best    *struct {
		Terms match.Terms `json:"terms"`
		Pitch struct {
			Measured bool    `json:"measured"`
			Off      bool    `json:"off"`
			Cents    float64 `json:"cents"`
		} `json:"pitch"`
		Takes []struct {
			Path     string         `json:"path"`
			Terms    match.Terms    `json:"terms"`
			Features match.Features `json:"features"`
		} `json:"takes"`
	} `json:"best"`
}

func readBank(path string) (bank, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return bank{}, err
	}

	var report fitted
	if err := json.Unmarshal(raw, &report); err != nil {
		return bank{}, err
	}

	switch {
	case report.Best == nil || len(report.Best.Takes) == 0 ||
		len(report.Best.Takes) != len(report.Targets):
		return bank{}, errors.New("no finished fit with one target for each take")
	case report.Weights != match.DefaultWeights():
		return bank{}, errors.New("scored under other weights")
	case !report.Best.Pitch.Measured:
		return bank{}, errors.New("no pitch check")
	}

	read := bank{
		name: strings.TrimSuffix(filepath.Base(path), ".json"),
		off:  report.Best.Pitch.Off, cents: report.Best.Pitch.Cents,
		total: report.Best.Terms.Total, spurious: report.Best.Terms.Spurious,
	}

	names := make([]string, 0, len(report.Targets))
	count := float64(len(report.Targets))

	for index, take := range report.Best.Takes {
		target := report.Targets[index]
		if err := sameTerms(take.Terms, match.Distance(target, take.Features, report.Weights)); err != nil {
			return bank{}, fmt.Errorf("%s: %w", take.Path, err)
		}

		names = append(names, strings.TrimSuffix(filepath.Base(take.Path), ".wav"))
		read.pitch += pitchTerm(target, take.Features) / count
		read.tooLow += tooLowTerm(target, take.Features) / count
	}

	read.half = strings.Join(names, " ")

	return read, nil
}

// sameTerms holds that the stored features are the ones the stored score is of.
func sameTerms(stored, again match.Terms) error {
	const slack = 1e-6

	for _, pair := range [][2]float64{
		{stored.PartialFrequency, again.PartialFrequency},
		{stored.PartialLevel, again.PartialLevel},
		{stored.PartialDecay, again.PartialDecay},
		{stored.SpectralEnvelope, again.SpectralEnvelope},
		{stored.Envelope, again.Envelope},
		{stored.Glide, again.Glide},
		{stored.AttackBalance, again.AttackBalance},
		{stored.Unmatched, again.Unmatched},
		{stored.Spurious, again.Spurious},
		{stored.Total, again.Total},
	} {
		if math.Abs(pair[0]-pair[1]) > slack {
			return fmt.Errorf("%w: %v, stored %v", errStored, again, stored)
		}
	}

	return nil
}

type verdict string

const (
	separated     verdict = "every bank in tune is ahead of every bank off pitch"
	mixed         verdict = "banks in tune and off pitch are mixed"
	nothingToTell verdict = "no half has both kinds"
)

// separates is rule 2, within each half of the takes.
func separates(banks []bank, score func(bank) float64) verdict {
	worstTuned, bestOff := map[string]float64{}, map[string]float64{}

	for _, fit := range banks {
		value := score(fit)

		if fit.off {
			if best, seen := bestOff[fit.half]; !seen || value < best {
				bestOff[fit.half] = value
			}
		} else if worst, seen := worstTuned[fit.half]; !seen || value > worst {
			worstTuned[fit.half] = value
		}
	}

	result := nothingToTell

	for half, worst := range worstTuned {
		best, both := bestOff[half]
		if !both {
			continue
		}

		if worst >= best {
			return mixed
		}

		result = separated
	}

	return result
}

func writeBanks(banks []bank, pitchGate, tooLowGate float64, out io.Writer) {
	slices.SortStableFunc(banks, func(a, b bank) int { return strings.Compare(a.half, b.half) })

	half := ""

	for _, fit := range banks {
		if fit.half != half {
			half = fit.half
			_, _ = fmt.Fprintf(out, "fitted to %s\n%-40s %8s %5s %8s %8s %8s %8s %8s %8s\n", half,
				"bank", "cents", "off", "total", "A", "spurious", "B", "with A", "with B")
		}

		_, _ = fmt.Fprintf(out, "%-40s %+8.0f %5v %8.3f %8.1f %8.3f %8.3f %8.3f %8.3f\n",
			fit.name, fit.cents, fit.off, fit.total, fit.pitch, fit.spurious, fit.tooLow,
			fit.withPitch(pitchGate), fit.withTooLow(tooLowGate))
	}

	_, _ = fmt.Fprintf(out, "\nas it is: %s\nwith A:   %s\nwith B:   %s\n",
		separates(banks, func(b bank) float64 { return b.total }),
		separates(banks, func(b bank) float64 { return b.withPitch(pitchGate) }),
		separates(banks, func(b bank) float64 { return b.withTooLow(tooLowGate) }))
}
