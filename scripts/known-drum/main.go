// Command known-drum renders takes of a drum whose parameters are written down
// here, so that a fit to them can be compared with the right answer. It is the
// target generator of docs/physical-objective-validation.md, Result 19.
//
//	go run ./scripts/known-drum <fitted|drawn|shipped|paper|random-N> <output directory>
//
// random-N is a drum drawn from seed N, for studies that need more than two.
//
// Beside the takes it writes the drum as fit-physical -fix arguments.
package main

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/cwbudde/algo-dsp/dsp/signal"
	"github.com/cwbudde/algo-tom/physical"
	"github.com/cwbudde/algo-tom/tomparams"
	"github.com/cwbudde/wav"
)

const (
	sampleRateHz = 48_000
	seconds      = 2.1
	velocities   = 12     // one take per point of the fitter's velocity grid
	headMetres   = 0.2032 // the 8" x 8" the fits pin

	// noiseDB is white noise relative to the take's peak. The recordings of
	// tt08x08/lp/hd end between -84 and -99 dB. A noiseless target would be
	// scored on how the model falls into silence, which no recording does.
	noiseDB = -90

	peakLevel = 0.9
)

var errUsage = errors.New("usage: known-drum <fitted|drawn|shipped|paper|random-N> <output directory>")

// drums are normalized bank positions. QUAL is the draft tier the fits search
// at, and ASYM stays at the default they hold.
var drums = map[string]map[string]float64{
	// What Result 18b's profiled run made of the odd takes under seed 1, rounded.
	// A search found this drum, so it is the easier of the two.
	"fitted": {
		"B.TUNE": 0.299, "R.TUNE": 0.419, "DAMP": 0, "HIT.R": 0.109, "HIT.A": 0.454,
		"HARD": 0.492, "AIR": 0.597, "NLIN": 0.633, "MIC.R": 0.683, "MIC.A": 0.342,
		"AXIS": 0.166, "D.TILT": 0.354, "ATK.L": 0.063, "ATK.T": 0.624,
	},
	// Drawn uniformly from [0.1, 0.9], so no search had a hand in it.
	"drawn": {
		"B.TUNE": 0.865, "R.TUNE": 0.858, "DAMP": 0.145, "HIT.R": 0.168, "HIT.A": 0.768,
		"HARD": 0.689, "AIR": 0.636, "NLIN": 0.347, "MIC.R": 0.585, "MIC.A": 0.585,
		"AXIS": 0.565, "D.TILT": 0.227, "ATK.L": 0.445, "ATK.T": 0.415,
	},
	// The default drum, and the fit of Result 36, rounded. Result 38 expects both to
	// sink into the noise, which the two above do not under today's model.
	"shipped": {},
	"paper": {
		"B.TUNE": 0.484, "R.TUNE": 0.824, "DAMP": 0, "HIT.R": 0.542, "HIT.A": 0.691,
		"HARD": 1, "AIR": 0.862, "NLIN": 0.761, "MIC.R": 0.618, "MIC.A": 0.263,
		"AXIS": 0.509, "D.TILT": 0.643, "ATK.L": 0.259, "ATK.T": 0.694,
	},
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "known-drum: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 2 {
		return errUsage
	}

	drum := drums[args[0]]
	if number, isRandom := strings.CutPrefix(args[0], "random-"); isRandom {
		seed, err := strconv.ParseInt(number, 10, 64)
		if err != nil {
			return errUsage
		}

		drum = randomDrum(seed)
	}

	if drum == nil {
		return errUsage
	}

	bank, arguments := position(drum)

	config, err := tomparams.Config(bank, tomparams.NeutralDecayAmount, sampleRateHz)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(args[1], 0o755); err != nil {
		return err
	}

	for take := 1; take <= velocities; take++ {
		path := filepath.Join(args[1], fmt.Sprintf("v%02d.wav", take))
		if err := write(path, config, take); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}

	return os.WriteFile(filepath.Join(args[1], "bank.args"),
		[]byte(strings.Join(arguments, "\n")+"\n"), 0o600)
}

// randomDrum draws every parameter a fit searches uniformly from [0.1, 0.9], as
// the drum above called drawn was.
func randomDrum(seed int64) map[string]float64 {
	random := rand.New(rand.NewSource(seed))
	drum := make(map[string]float64, len(drums["drawn"]))

	// In table order, because a map's order would draw a different drum each run.
	for _, spec := range tomparams.Specs() {
		if _, searched := drums["drawn"][spec.Label]; searched {
			drum[spec.Label] = 0.1 + 0.8*random.Float64()
		}
	}

	return drum
}

func position(drum map[string]float64) ([]float64, []string) {
	specs := tomparams.Specs()
	bank := make([]float64, len(specs))
	arguments := make([]string, 0, len(specs))

	for index, spec := range specs {
		if spec.Label == "QUAL" {
			continue // zero is draft, and fit-physical's -quality owns it
		}

		bank[index] = spec.Default

		if spec.Label == "SIZE" || spec.Label == "DEPTH" {
			bank[index] = spec.Unmap(headMetres)
		} else if value, given := drum[spec.Label]; given {
			bank[index] = value
		}

		arguments = append(arguments, fmt.Sprintf("-fix=%s=%.17g", spec.ID, bank[index]))
	}

	return bank, arguments
}

func write(path string, config physical.PhysicalDrum, take int) error {
	model, err := physical.NewDoubleHead(config)
	if err != nil {
		return err
	}

	if err := model.Trigger(float64(take) / velocities); err != nil {
		return err
	}

	samples := make([]float64, int(math.Round(seconds*sampleRateHz)))
	model.Render(samples)

	peak := max(slices.Max(samples), -slices.Min(samples))
	level := peak * math.Pow(10, noiseDB/20.0)
	noise := rand.New(rand.NewSource(int64(take)))

	for index := range samples {
		samples[index] += level * noise.NormFloat64()
	}

	normalized, err := signal.Normalize(samples, peakLevel)
	if err != nil {
		return err
	}

	output, err := os.Create(path)
	if err != nil {
		return err
	}

	// 24 bits, because these files are measured: 16-bit rounding removes most of
	// a decaying tail.
	writeErr := wav.EncodeSamples(output, normalized, sampleRateHz, 24, 1, 1)

	return errors.Join(writeErr, output.Close())
}
