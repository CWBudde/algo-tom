// Command pitch-anchor holds the pitch anchor of cmd/fit-physical against drums
// whose batter tension is known, and reads the pitch of fits that were made before
// their reports stated one. It is the tool of
// docs/physical-objective-validation.md, Result 26.
//
//	go run ./scripts/pitch-anchor drums <directory of scripts/known-drum>...
//	go run ./scripts/pitch-anchor reports <report of cmd/fit-physical>...
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-tom/physical"
	"github.com/cwbudde/algo-tom/physical/match"
	"github.com/cwbudde/algo-tom/tomparams"
)

const (
	// closeEnough is the error, in knob travel, up to which a tension counts as found.
	closeEnough = 0.05
	// otherBanks is how many random settings of the other parameters each drum is
	// solved under, which is what a search asks of the anchor at its start.
	otherBanks = 50
)

var errUsage = errors.New("usage: pitch-anchor <drums|reports> <path ...>")

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "pitch-anchor: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) < 2 {
		return errUsage
	}

	switch args[0] {
	case "drums":
		return validate(args[1:], out)
	case "reports":
		return readReports(args[1:], out)
	}

	return errUsage
}

// knownDrum is one directory: the bank it was rendered from and what was measured.
type knownDrum struct {
	name  string
	bank  []float64
	takes []match.Features
	rate  float64
}

func (d knownDrum) config(bank []float64) (physical.PhysicalDrum, error) {
	return tomparams.Config(bank, tomparams.NeutralDecayAmount, d.rate)
}

func load(directory string) (knownDrum, error) {
	drum := knownDrum{name: filepath.Base(directory), bank: tomparams.Defaults()}
	drum.bank[tomparams.ParamQuality] = 0 // draft, as the takes were rendered

	arguments, err := os.ReadFile(filepath.Join(directory, "bank.args"))
	if err != nil {
		return drum, err
	}

	for _, line := range strings.Fields(string(arguments)) {
		name, text, _ := strings.Cut(strings.TrimPrefix(line, "-fix="), "=")
		index := slices.IndexFunc(tomparams.Specs(), func(spec tomparams.Spec) bool { return spec.ID == name })

		value, err := strconv.ParseFloat(text, 64)
		if err != nil || index < 0 {
			return drum, fmt.Errorf("%s: %q is not a parameter", directory, line)
		}

		drum.bank[index] = value
	}

	paths, err := filepath.Glob(filepath.Join(directory, "v*.wav"))
	if err != nil {
		return drum, err
	}

	for _, path := range paths {
		take, err := match.LoadReference(path, match.ChannelMono)
		if err != nil {
			return drum, err
		}

		features, err := match.Extract(take.Samples, take.SampleRateHz, match.DefaultOptions())
		if err != nil {
			return drum, err
		}

		drum.rate = take.SampleRateHz
		drum.takes = append(drum.takes, features)
	}

	return drum, nil
}

// tension solves the anchor under the given bank, as a knob position.
func (d knownDrum) tension(bank []float64, pitchHz, windowDB float64) (float64, error) {
	config, err := d.config(bank)
	if err != nil {
		return 0, err
	}

	spec := tomparams.Specs()[tomparams.ParamBatterTension]

	solved, err := physical.TensionForPitch(config, pitchHz, windowDB, spec.Min, spec.Max)
	if err != nil {
		return 0, err
	}

	return spec.Unmap(solved), nil
}

func validate(directories []string, out io.Writer) error {
	drums := make([]knownDrum, 0, len(directories))

	for _, directory := range directories {
		drum, err := load(directory)
		if err != nil {
			return err
		}

		drums = append(drums, drum)
	}

	model := match.DefaultOptions().GlidePartialWindowDB

	_, _ = fmt.Fprintf(out, "%-12s %8s %8s %8s %8s  %s\n", "drum", "true", "(0,1) Hz", "read Hz", "error", "note")

	kept, err := countFound(drums, model, model, out)
	if err != nil {
		return err
	}

	_, _ = fmt.Fprintf(out, "\nwindow of the reading, everything but the tension given:\n")

	for _, window := range []float64{6, 10, 12, 15, 20, 25} {
		_, _ = fmt.Fprintf(out, "%3.0f dB: ", window)

		if _, err := countFound(drums, window, model, nil); err != nil {
			return err
		}
	}

	return withOthersUnknown(kept, model, out)
}

// readDrum is a drum the anchor accepted, with the pitch it read.
type readDrum struct {
	knownDrum

	pitchHz float64
	found   bool
}

// countFound reads every drum's pitch and solves the tension with all else given. It
// prints one line per drum to table, or the counts alone to stdout without one.
func countFound(drums []knownDrum, windowDB, modelDB float64, table io.Writer) ([]readDrum, error) {
	var kept []readDrum

	found, wrong, refused, unreachable := 0, 0, 0, 0

	for _, drum := range drums {
		config, err := drum.config(drum.bank)
		if err != nil {
			return nil, err
		}

		truth := drum.bank[tomparams.ParamBatterTension]

		actual, err := physical.PitchHz(config, modelDB)
		if err != nil {
			return nil, err
		}

		row := func(format string, values ...any) {
			if table != nil {
				_, _ = fmt.Fprintf(table, "%-12s %8.3f %8.1f ", drum.name, truth, actual)
				_, _ = fmt.Fprintf(table, format+"\n", values...)
			}
		}

		pitch, err := match.SharedPitchHz(drum.takes, windowDB)
		if err != nil {
			refused++

			row("%8s %8s  refused", "-", "-")

			continue
		}

		solved, err := drum.tension(drum.bank, pitch, modelDB)
		if errors.Is(err, physical.ErrPitchUnreachable) {
			unreachable++

			row("%8.1f %8s  unreachable", pitch, "-")

			continue
		} else if err != nil {
			return nil, err
		}

		hit := math.Abs(solved-truth) <= closeEnough
		note := ""

		if hit {
			found++
		} else {
			wrong++
			note = "MISS"
		}

		row("%8.1f %+8.3f  %s", pitch, solved-truth, note)

		kept = append(kept, readDrum{knownDrum: drum, pitchHz: pitch, found: hit})
	}

	if table == nil {
		table = os.Stdout
	}

	_, _ = fmt.Fprintf(table, "%d of %d within %g, %d further off, %d refused, %d unreachable\n",
		found, len(drums), closeEnough, wrong, refused, unreachable)

	return kept, nil
}

// withOthersUnknown repeats the solve where every other searched parameter is
// random, on the drums whose pitch was read right. It shows what the pitch says about
// the tension by itself.
func withOthersUnknown(drums []readDrum, windowDB float64, out io.Writer) error {
	random := rand.New(rand.NewSource(1))
	pinned := []int{
		tomparams.ParamDiameter, tomparams.ParamShellDepth, tomparams.ParamQuality, tomparams.ParamBatterTension,
	}

	var errorsSeen []float64

	unreachable, near := 0, 0

	for _, drum := range drums {
		if !drum.found {
			continue
		}

		for range otherBanks {
			bank := slices.Clone(drum.bank)
			for index := range bank {
				if !slices.Contains(pinned, index) {
					bank[index] = random.Float64()
				}
			}

			solved, err := drum.tension(bank, drum.pitchHz, windowDB)
			if errors.Is(err, physical.ErrPitchUnreachable) {
				unreachable++

				continue
			} else if err != nil {
				return err
			}

			off := math.Abs(solved - drum.bank[tomparams.ParamBatterTension])
			errorsSeen = append(errorsSeen, off)

			if off <= closeEnough {
				near++
			}
		}
	}

	total := len(errorsSeen) + unreachable
	if len(errorsSeen) == 0 {
		return nil
	}

	slices.Sort(errorsSeen)

	_, _ = fmt.Fprintf(out,
		"\nevery other parameter random, on the drums found above, %d banks each:\n"+
			"%.0f %% within %g, %.0f %% further off, %.0f %% unreachable; error median %.3f, p90 %.3f, largest %.3f\n",
		otherBanks, 100*float64(near)/float64(total), closeEnough,
		100*float64(len(errorsSeen)-near)/float64(total), 100*float64(unreachable)/float64(total),
		errorsSeen[len(errorsSeen)/2], errorsSeen[len(errorsSeen)*9/10], errorsSeen[len(errorsSeen)-1])

	return nil
}

// archived is the part of a report this reads. The drum is kept raw because its
// format is older than today's and has a migration of its own.
type archived struct {
	Targets []match.Features `json:"targets"`
	Best    struct {
		Terms  match.Terms     `json:"terms"`
		Config json.RawMessage `json:"config"`
		Takes  []struct {
			Features match.Features `json:"features"`
		} `json:"takes"`
	} `json:"best"`
}

func readReports(paths []string, out io.Writer) error {
	window := match.DefaultOptions().GlidePartialWindowDB

	_, _ = fmt.Fprintf(out, "%-52s %8s %8s %8s %8s %8s %8s %12s %12s\n",
		"report", "total", "N/m", "recorded", "rendered", "(0,1)", "(1,1)", "(0,1) cents", "(1,1) cents")

	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		var report archived
		if err := json.Unmarshal(raw, &report); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}

		drum, err := physical.DecodeConfig(report.Best.Config)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}

		fundamental, err := physical.PitchHz(drum, window)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}

		overtone, err := physical.LowestHeardHz(drum, 1, window)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}

		rendered := make([]match.Features, 0, len(report.Best.Takes))
		for _, take := range report.Best.Takes {
			rendered = append(rendered, take.Features)
		}

		recorded := median(report.Targets, window)

		_, _ = fmt.Fprintf(out, "%-52s %8.3f %8.0f %8.1f %8.1f %8.1f %8.1f %+12.0f %+12.0f\n",
			strings.TrimSuffix(filepath.Base(path), ".json"), report.Best.Terms.Total, drum.Batter.TensionNPerM,
			recorded, median(rendered, window), fundamental, overtone,
			1200*math.Log2(fundamental/recorded), 1200*math.Log2(overtone/recorded))
	}

	return nil
}

func median(takes []match.Features, windowDB float64) float64 {
	readings := make([]float64, 0, len(takes))

	for _, take := range takes {
		if partial, found := match.LowestStrongPartial(take.Partials, windowDB); found {
			readings = append(readings, partial.FrequencyHz)
		}
	}

	if len(readings) == 0 {
		return math.NaN()
	}

	slices.Sort(readings)

	return readings[(len(readings)-1)/2]
}
