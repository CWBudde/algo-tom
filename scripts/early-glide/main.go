// Command early-glide reads how far the fundamental of a take bends in the first
// 150 ms, and how long it rings. It is the measurement of
// docs/physical-objective-validation.md, Result 27.
//
//	go run ./scripts/early-glide -hz 177 reference/tt12x08/hp/hdc/v*.wav
//	go run ./scripts/early-glide -model
//
// The second form strikes the shipped drum at the size and pitch of seven recorded
// toms and reads it the same way (Result 28).
//
// scripts/glide-curve starts at 50 ms, when most of the bend is over. This one
// times zero crossings of the low-passed take instead of fitting a phase, so the
// two agree only if the bend is in the recording.
package main

import (
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"slices"

	"github.com/cwbudde/algo-tom/physical/match"
)

const (
	onsetFraction = 0.05
	// The low-pass keeps the bent fundamental, up to 5 semitones, and is five
	// periods long, so it also smears the bend over about two of them.
	cutoffRatio     = 1.35
	filterPeriods   = 5
	probeWidth      = 1.2 // periods averaged around each probe
	lateFrom        = 0.35
	lateTo          = 0.50
	ringFromSeconds = 0.15
	ringStepSeconds = 0.06
	ringRangeDB     = 40

	ringFloorSteps      = 5
	ringFloorLeastSteps = 2
	ringFloorMarginDB   = 10
	ringLeastFallDB     = 20
)

var (
	probeSeconds = [...]float64{0.02, 0.03, 0.05, 0.10, 0.15}

	errTooShort   = errors.New("take ends before the late window")
	errNoCrossing = errors.New("no zero crossings where the pitch is read")
	errNoPitch    = errors.New("give the fundamental with -hz")
)

type curve struct {
	lateHz     float64
	cents      [len(probeSeconds)]float64
	t60Seconds float64
}

func main() {
	hertz := flag.Float64("hz", 0, "the drum's late fundamental in Hz, within a few percent")

	model := flag.Bool("model", false, "read the shipped drum instead of recordings")

	flag.Parse()

	var err error
	if *model {
		err = reportShipped()
	} else {
		err = run(*hertz, flag.Args())
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "early-glide: %v\n", err)
		os.Exit(1)
	}
}

func run(hertz float64, paths []string) error {
	if hertz <= 0 {
		return errNoPitch
	}

	printHeader("take")

	for _, path := range paths {
		take, err := match.LoadReference(path, match.ChannelMono)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}

		read, err := readCurve(take.Samples, take.SampleRateHz, hertz)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}

		printRow(path, read)
	}

	return nil
}

func printHeader(subject string) {
	fmt.Printf("| %s | late Hz |", subject)

	for _, seconds := range probeSeconds {
		fmt.Printf(" %.0f ms |", 1000*seconds)
	}

	fmt.Printf(" T60 s |\n| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n")
}

func printRow(name string, read curve) {
	fmt.Printf("| %s | %.1f |", name, read.lateHz)

	for _, cents := range read.cents {
		fmt.Printf(" %.0f |", cents)
	}

	fmt.Printf(" %.2f |\n", read.t60Seconds)
}

// readCurve reads one take whose fundamental settles near hertz.
func readCurve(samples []float64, sampleRateHz, hertz float64) (curve, error) {
	filter := lowPass(cutoffRatio*hertz/sampleRateHz, int(filterPeriods*sampleRateHz/hertz/2))

	start := onset(samples)
	if start+int(lateTo*sampleRateHz)+len(filter) > len(samples) {
		return curve{}, errTooShort
	}

	smooth := convolve(samples[start:], filter, samples[:start])
	crossings := zeroCrossings(smooth[:int(lateTo*sampleRateHz)])

	var (
		read curve
		err  error
	)

	read.lateHz, err = pitchBetween(crossings, sampleRateHz, lateFrom, lateTo)
	if err != nil {
		return curve{}, err
	}

	half := probeWidth / 2 / hertz

	for index, seconds := range probeSeconds {
		early, err := pitchBetween(crossings, sampleRateHz, seconds-half, seconds+half)
		if err != nil {
			return curve{}, err
		}

		read.cents[index] = 1200 * math.Log2(early/read.lateHz)
	}

	read.t60Seconds = ringTime(smooth, sampleRateHz)

	return read, nil
}

func onset(samples []float64) int {
	peak := 0.0
	for _, sample := range samples {
		peak = max(peak, math.Abs(sample))
	}

	for index, sample := range samples {
		if math.Abs(sample) > onsetFraction*peak {
			return index
		}
	}

	return 0
}

// lowPass is a Hann-windowed sinc with unit gain at zero.
func lowPass(cutoff float64, half int) []float64 {
	filter := make([]float64, 2*half+1)
	sum := 0.0

	for index := range filter {
		offset := float64(index - half)

		value := 2 * cutoff
		if offset != 0 {
			value = math.Sin(2*math.Pi*cutoff*offset) / (math.Pi * offset)
		}

		value *= 0.5 + 0.5*math.Cos(math.Pi*offset/float64(half+1))
		filter[index] = value
		sum += value
	}

	for index := range filter {
		filter[index] /= sum
	}

	return filter
}

// convolve centres the filter on every sample, so nothing is delayed. before is
// what the take holds ahead of samples[0].
func convolve(samples, filter, before []float64) []float64 {
	half := len(filter) / 2
	smooth := make([]float64, max(0, len(samples)-half))

	for index := range smooth {
		sum := 0.0

		for tap, weight := range filter {
			at := index + tap - half
			switch {
			case at >= 0:
				sum += weight * samples[at]
			case len(before)+at >= 0:
				sum += weight * before[len(before)+at]
			}
		}

		smooth[index] = sum
	}

	return smooth
}

func zeroCrossings(samples []float64) []float64 {
	var crossings []float64

	for index := 1; index < len(samples); index++ {
		previous, current := samples[index-1], samples[index]
		if (previous < 0) != (current < 0) {
			crossings = append(crossings, float64(index-1)+previous/(previous-current))
		}
	}

	return crossings
}

// pitchBetween averages one over the full period around every crossing in the span.
func pitchBetween(crossings []float64, sampleRateHz, from, to float64) (float64, error) {
	sum, count := 0.0, 0

	for index := 1; index+1 < len(crossings); index++ {
		seconds := crossings[index] / sampleRateHz
		if seconds >= from && seconds < to {
			sum += sampleRateHz / (crossings[index+1] - crossings[index-1])
			count++
		}
	}

	if count == 0 {
		return 0, errNoCrossing
	}

	return sum / float64(count), nil
}

// ringTime fits a line to the level from 150 ms on, down to 40 dB lower or to 10 dB
// above the noise floor, whichever comes first. Less than 20 dB of fall is no evidence
// of a ring time, and NaN.
func ringTime(smooth []float64, sampleRateHz float64) float64 {
	step := int(ringStepSeconds * sampleRateHz)

	var levels []float64

	for from := int(ringFromSeconds * sampleRateHz); from+step <= len(smooth); from += step {
		energy := 0.0
		for _, sample := range smooth[from : from+step] {
			energy += sample * sample
		}

		levels = append(levels, 10*math.Log10(energy/float64(step)+1e-30))
	}

	if len(levels) == 0 {
		return math.NaN()
	}

	lowest := max(levels[0]-ringRangeDB, noiseFloor(levels)+ringFloorMarginDB)

	var count, sumX, sumY, sumXX, sumXY float64

	for index, level := range levels {
		if level < lowest {
			break
		}

		seconds := float64(index) * ringStepSeconds
		count++
		sumX += seconds
		sumY += level
		sumXX += seconds * seconds
		sumXY += seconds * level
	}

	slope := (count*sumXY - sumX*sumY) / (count*sumXX - sumX*sumX)
	if fall := -slope * (count - 1) * ringStepSeconds; !(fall >= ringLeastFallDB) {
		return math.NaN()
	}

	return -60 / slope
}

// noiseFloor returns the level at which a decay ends in noise, or minus infinity if it
// does not: the first stretch that falls by less than a third of what the decay up to
// there would. The end of the take does not tell, because many are faded out and some
// end in silence. It only cuts the last stretches short.
func noiseFloor(levels []float64) float64 {
	for from := ringFloorSteps; from+ringFloorLeastSteps < len(levels); from++ {
		stretch := levels[from:min(from+ringFloorSteps+1, len(levels))]
		steps := len(stretch) - 1
		expected := (levels[0] - levels[from]) / float64(from) * float64(steps)

		if stretch[0]-stretch[steps] < expected/3 {
			// The loudest step, because noise this narrow fluctuates.
			return slices.Max(stretch)
		}
	}

	return math.Inf(-1)
}
