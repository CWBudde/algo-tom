// Command residual-bands asks of several fits to one series which bands their
// spectra are wrong in, in which direction, and whether all of them are wrong
// alike. It is the measurement of docs/physical-objective-validation.md, Result 37.
//
//	go run ./scripts/residual-bands [-vary] [-layer] [-losses] [-reach] <fit report>...
//
// -vary changes one loss at a time in every fit and scores it twice, as the objective
// does and with the noise of the recording added to the render.
//
// -layer scans the ring time and the level of the attack layer together in every fit,
// and is Result 39b.
//
// -losses takes the losses of the (0,1) out of every fit one at a time, and -reach asks
// how long that mode can ring at all at its pitch. Both are Result 40.
//
// Run it from the repository root: the noise is read off the recordings, which a
// report names by path.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"reflect"
	"slices"

	"github.com/cwbudde/algo-tom/physical"
	"github.com/cwbudde/algo-tom/physical/match"
)

const (
	spectralGateDB  = 3.0  // the gate of the spectral envelope
	decayGateLog2   = 0.55 // the gate of the partial decay, in octaves of ring time
	noiseShare      = 0.5
	modeWindowCents = 50
	// recordedOneOneHz is the (1,1) of tt08x08/lp/hd, 1.5 times its (0,1). The
	// (0,1) is the pitch each report holds.
	recordedOneOneHz = 358
)

var (
	errUsage  = errors.New("name at least one fit report")
	errLayout = errors.New("the reports were not made from the same takes and windows")
)

type report struct {
	References []reference      `json:"references"`
	Options    match.Options    `json:"options"`
	Weights    match.Weights    `json:"weights"`
	Targets    []match.Features `json:"targets"`
	Best       struct {
		Config physical.PhysicalDrum `json:"config"`
		Takes  []struct {
			Velocity01 float64        `json:"velocity01"`
			Features   match.Features `json:"features"`
			Pitch      struct {
				ReferenceHz float64 `json:"referenceHz"`
			} `json:"pitch"`
		} `json:"takes"`
		Pitch struct {
			ModelHz       float64 `json:"modelHz"`
			ModelOneOneHz float64 `json:"modelOneOneHz"`
		} `json:"pitch"`
	} `json:"best"`
}

type reference struct {
	Path    string        `json:"path"`
	Channel match.Channel `json:"channel"`
}

// grid is one value for each window and band.
type grid [][]float64

func main() {
	vary := flag.Bool("vary", false, "change one loss at a time and score it with and without the noise")
	layer := flag.Bool("layer", false, "give the attack layer its own ring time and scan it with its level")
	losses := flag.Bool("losses", false, "take the losses of the (0,1) out one at a time")
	reach := flag.Bool("reach", false, "scan how long the (0,1) can ring at its pitch")

	flag.Parse()

	if err := run(flag.Args(), options{*vary, *layer, *losses, *reach}, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "residual-bands: %v\n", err)
		os.Exit(1)
	}
}

// options are the measurements asked for beside the table of bands.
type options struct{ vary, layer, losses, reach bool }

func run(paths []string, asked options, out io.Writer) error {
	if len(paths) == 0 {
		return errUsage
	}

	reports := make([]report, 0, len(paths))

	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read the report: %w", err)
		}

		var read report
		if err := json.Unmarshal(data, &read); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}

		reports = append(reports, read)
		if !comparable(reports[0], read) {
			return fmt.Errorf("%s: %w", path, errLayout)
		}
	}

	recordings, err := readRecordings(reports[0])
	if err != nil {
		return err
	}

	writeBands(reports, noisyShares(recordings), out)
	writeModes(reports, out)

	if asked.vary {
		if err := writeVariants(reports, recordings, out); err != nil {
			return err
		}
	}

	if asked.layer {
		if err := writeLayer(reports, recordings, out); err != nil {
			return err
		}
	}

	if asked.losses {
		if err := writeLosses(reports, recordings, out); err != nil {
			return err
		}
	}

	if asked.reach {
		return writeReach(reports[0].Best.Takes[0].Pitch.ReferenceHz, out)
	}

	return nil
}

// comparable says whether a report was made from the same takes as the first, measured
// in the same way, and holds a target and a render with every window and band of each.
func comparable(first, read report) bool {
	takes := len(read.References)
	if takes == 0 || len(read.Targets) != takes || len(read.Best.Takes) != takes ||
		!slices.Equal(read.References, first.References) ||
		!reflect.DeepEqual(read.Options, first.Options) ||
		!reflect.DeepEqual(read.Weights, first.Weights) {
		return false
	}

	layout := first.Targets[0]

	for take, target := range read.Targets {
		if !sameLayout(layout, target) || !sameLayout(layout, read.Best.Takes[take].Features) {
			return false
		}
	}

	return len(layout.Windows) > 0
}

func sameLayout(first, other match.Features) bool {
	return slices.Equal(first.BandCentresHz, other.BandCentresHz) &&
		slices.EqualFunc(first.Windows, other.Windows, func(a, b match.WindowFeature) bool {
			return a.TimeWindow == b.TimeWindow &&
				len(a.BandDB) == len(first.BandCentresHz) && len(b.BandDB) == len(first.BandCentresHz)
		})
}

// signedErrors is render minus recording for every take, window and band, as the
// objective compares them.
func signedErrors(read report) []grid {
	takes := make([]grid, len(read.Targets))

	for take, target := range read.Targets {
		rendered := read.Best.Takes[take].Features
		takes[take] = make(grid, len(target.Windows))

		for window := range target.Windows {
			recorded := target.Windows[window].BandDB
			errors := make([]float64, len(recorded))

			for band := range recorded {
				errors[band] = rendered.Windows[window].BandDB[band] - recorded[band]
			}

			takes[take][window] = errors
		}
	}

	return takes
}

func meanGrid(grids []grid) grid {
	mean := make(grid, len(grids[0]))
	for window := range mean {
		mean[window] = make([]float64, len(grids[0][window]))

		for band := range mean[window] {
			for _, one := range grids {
				mean[window][band] += one[window][band] / float64(len(grids))
			}
		}
	}

	return mean
}

// sharedShare is how much of the mean squared error of a window lies in the pattern
// all fits have in common.
func sharedShare(fits [][]grid, common grid, windows ...int) float64 {
	shared, all := 0.0, 0.0

	for _, takes := range fits {
		for _, take := range takes {
			for _, window := range windows {
				for band, value := range take[window] {
					shared += common[window][band] * common[window][band]
					all += value * value
				}
			}
		}
	}

	return shared / all
}

func writeBands(reports []report, noisy grid, out io.Writer) {
	target := reports[0].Targets[0]
	fits, means := make([][]grid, len(reports)), make([]grid, len(reports))

	for i, read := range reports {
		fits[i] = signedErrors(read)
		means[i] = meanGrid(fits[i])
	}

	common := meanGrid(means)

	_, _ = fmt.Fprintf(out, "render minus recording, dB, mean over %d fits and %d takes; "+
		"* = all fits agree in sign and it reaches %.1f dB\n%8s", len(reports), len(fits[0]), spectralGateDB, "Hz")

	for _, window := range target.Windows {
		_, _ = fmt.Fprintf(out, "%9s", window.Name)
	}

	_, _ = fmt.Fprintf(out, "%18s%12s\n", "tail, fit by fit", "in noise")

	last := len(target.Windows) - 1

	for band, centre := range target.BandCentresHz {
		_, _ = fmt.Fprintf(out, "%8.0f", centre)

		lowest, highest := math.Inf(1), math.Inf(-1)

		for window := range target.Windows {
			low, high := math.Inf(1), math.Inf(-1)
			for _, mean := range means {
				low, high = min(low, mean[window][band]), max(high, mean[window][band])
			}

			mark := " "
			if low*high > 0 && math.Abs(common[window][band]) >= spectralGateDB {
				mark = "*"
			}

			_, _ = fmt.Fprintf(out, "%+8.1f%s", common[window][band], mark)

			if window == last {
				lowest, highest = low, high
			}
		}

		_, _ = fmt.Fprintf(out, "%+8.1f to %+6.1f%11.0f%%\n", lowest, highest, 100*noisy[last][band])
	}

	_, _ = fmt.Fprintln(out, "\nshare of the squared error that all fits have in common")

	for window, spec := range target.Windows {
		_, _ = fmt.Fprintf(out, "  %-14s %5.1f%%\n", spec.Name, 100*sharedShare(fits, common, window))
	}

	_, _ = fmt.Fprintf(out, "  %-14s %5.1f%%   (rule 1)\n", "body and tail",
		100*sharedShare(fits, common, last-1, last))

	inNoise, all := 0.0, 0.0

	for _, takes := range fits {
		for _, take := range takes {
			for band, value := range take[last] {
				all += value * value

				if noisy[last][band] >= noiseShare {
					inNoise += value * value
				}
			}
		}
	}

	_, _ = fmt.Fprintf(out, "share of the tail's squared error in noisy bands: %.1f%%   (rule 4)\n", 100*inNoise/all)
}

// ringTime is that of the strongest partial near a mode, or 0 if there is none.
func ringTime(features match.Features, modeHz float64) float64 {
	best, level := 0.0, math.Inf(-1)

	for _, partial := range features.Partials {
		if math.Abs(1200*math.Log2(partial.FrequencyHz/modeHz)) <= modeWindowCents &&
			partial.T60Seconds > 0 && partial.LevelDB > level {
			best, level = partial.T60Seconds, partial.LevelDB
		}
	}

	return best
}

// medianRing is the median ring time over the takes in which the mode was found.
func medianRing(takes []match.Features, hertz func(int) float64) (float64, int) {
	var found []float64

	for take, features := range takes {
		if ring := ringTime(features, hertz(take)); ring > 0 {
			found = append(found, ring)
		}
	}

	return median(found), len(found)
}

func median(values []float64) float64 {
	if len(values) == 0 {
		return math.NaN()
	}

	sorted := slices.Sorted(slices.Values(values))
	middle := len(sorted) / 2

	if len(sorted)%2 == 1 {
		return sorted[middle]
	}

	return (sorted[middle-1] + sorted[middle]) / 2
}

func writeModes(reports []report, out io.Writer) {
	_, _ = fmt.Fprintln(out, "\nring time, median over the takes")

	for _, mode := range []struct {
		name     string
		recorded func(int) float64
		rendered func(report) float64
	}{
		{
			"(0,1)",
			func(take int) float64 { return reports[0].Best.Takes[take].Pitch.ReferenceHz },
			func(read report) float64 { return read.Best.Pitch.ModelHz },
		},
		{
			"(1,1)",
			func(int) float64 { return recordedOneOneHz },
			func(read report) float64 { return read.Best.Pitch.ModelOneOneHz },
		},
	} {
		recorded, count := medianRing(reports[0].Targets, mode.recorded)
		_, _ = fmt.Fprintf(out, "  %s recorded %.2f s in %d takes; rendered", mode.name, recorded, count)

		var ratios []float64

		for _, read := range reports {
			takes := make([]match.Features, len(read.Best.Takes))
			for i, take := range read.Best.Takes {
				takes[i] = take.Features
			}

			ring, found := medianRing(takes, func(int) float64 { return mode.rendered(read) })
			_, _ = fmt.Fprintf(out, " %.2f (%d)", ring, found)

			ratios = append(ratios, math.Log2(ring/recorded))
		}

		verdict := "not wrong by rule 3"
		if slices.Min(ratios)*slices.Max(ratios) > 0 && math.Abs(median(ratios)) >= decayGateLog2 {
			verdict = "wrong by rule 3"
		}

		_, _ = fmt.Fprintf(out, "\n        median ratio %.2f, from %.2f to %.2f: %s\n",
			math.Exp2(median(ratios)), math.Exp2(slices.Min(ratios)), math.Exp2(slices.Max(ratios)), verdict)
	}
}
