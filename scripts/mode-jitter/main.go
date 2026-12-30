// Command mode-jitter asks how much the frequency of each mode varies between
// repeated strikes of one drum, beyond what all modes do together. It is the
// measurement of docs/physical-objective-validation.md, Result 25.
//
//	go run ./scripts/mode-jitter TR*.wav
package main

import (
	"errors"
	"fmt"
	"math"
	"os"
	"slices"

	"github.com/cwbudde/algo-tom/physical/match"
)

const (
	smoothingSeconds = 0.025
	onsetFraction    = 0.1
	readingSeconds   = 0.005
	kernelStep       = 2 // samples; the modes are far below a quarter of the rate
	groupingHz       = 4
	leastShare       = 0.8 // of the takes a mode must be found in
)

type window struct{ from, to float64 }

var (
	windows = []window{{0.1, 0.5}, {0.1, 0.3}, {0.3, 0.6}}

	errTooShort = errors.New("take ends before the window does")
	errRates    = errors.New("takes have different sample rates")
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "mode-jitter: %v\n", err)
		os.Exit(1)
	}
}

func run(paths []string) error {
	var (
		takes  [][]float64
		rateHz float64
	)

	found := map[int][]float64{}

	for _, path := range paths {
		take, err := match.LoadReference(path, match.ChannelMono)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}

		if rateHz != 0 && take.SampleRateHz != rateHz {
			return fmt.Errorf("%s: %w", path, errRates)
		}

		rateHz = take.SampleRateHz
		takes = append(takes, take.Samples)

		features, err := match.Extract(take.Samples, rateHz, match.DefaultOptions())
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}

		for _, partial := range features.Partials {
			group := int(math.Round(partial.FrequencyHz / groupingHz))
			found[group] = append(found[group], partial.FrequencyHz)
		}
	}

	var modes []float64

	for _, frequencies := range found {
		if float64(len(frequencies)) >= leastShare*float64(len(paths)) {
			modes = append(modes, mean(frequencies))
		}
	}

	slices.Sort(modes)

	for _, span := range windows {
		got, err := spreadOf(takes, rateHz, modes, span)
		if err != nil {
			return err
		}

		fmt.Printf("%.1f-%.1f s after the onset, %d takes: all modes together vary by %.2f cents (SD)\n",
			span.from, span.to, len(takes), got.common)

		for mode, hz := range modes {
			fmt.Printf("  %6.1f Hz: %.2f cents in all, %.2f of its own\n", hz, got.total[mode], got.residual[mode])
		}

		fmt.Printf("  median of its own: %.2f, largest %.2f\n", quantile(got.residual, 0.5), slices.Max(got.residual))
	}

	return nil
}

// spread is a set of standard deviations in cents: of the shift the modes share, of
// each mode, and of what is left of each once the shared shift is taken out.
type spread struct {
	common          float64
	total, residual []float64
}

func spreadOf(takes [][]float64, rateHz float64, modes []float64, span window) (spread, error) {
	cents := make([][]float64, len(modes))

	for mode, modeHz := range modes {
		for _, take := range takes {
			got, err := frequencyNear(take, rateHz, modeHz, span)
			if err != nil {
				return spread{}, err
			}

			cents[mode] = append(cents[mode], 1200*math.Log2(got/modeHz))
		}
	}

	// The median over the modes, so that one that jumps does not move the others.
	common := make([]float64, len(takes))

	for take := range takes {
		var shifts []float64
		for mode := range modes {
			shifts = append(shifts, cents[mode][take]-mean(cents[mode]))
		}

		common[take] = median(shifts)
	}

	got := spread{common: deviation(common)}

	for mode := range modes {
		own := make([]float64, len(takes))
		for take := range takes {
			own[take] = cents[mode][take] - common[take]
		}

		got.total = append(got.total, deviation(cents[mode]))
		got.residual = append(got.residual, deviation(own))
	}

	return got, nil
}

// frequencyNear heterodynes a take at carrierHz, smooths it with a Gaussian and
// reads the frequency off the slope of the phase across the window.
func frequencyNear(samples []float64, rateHz, carrierHz float64, span window) (float64, error) {
	onset := onsetSample(samples)
	first := onset + int(span.from*rateHz)
	last := onset + int(span.to*rateHz)
	sigma := smoothingSeconds * rateHz
	reach := int(4 * sigma)

	if last+reach >= len(samples) {
		return 0, errTooShort
	}

	var count, sumT, sumP, sumTT, sumTP, previous, unwrapped float64

	for centre := first; centre <= last; centre += int(readingSeconds * rateHz) {
		var inPhase, quadrature float64

		for offset := -reach; offset <= reach; offset += kernelStep {
			index := centre + offset
			if index < 0 {
				continue
			}

			distance := float64(offset) / sigma
			value := samples[index] * math.Exp(-distance*distance/2)
			sin, cos := math.Sincos(2 * math.Pi * carrierHz * float64(index) / rateHz)
			inPhase += value * cos
			quadrature -= value * sin
		}

		phase := math.Atan2(quadrature, inPhase)
		if count > 0 {
			unwrapped += math.Remainder(phase-previous, 2*math.Pi)
		}

		previous = phase
		seconds := float64(centre-first) / rateHz
		count++
		sumT += seconds
		sumP += unwrapped
		sumTT += seconds * seconds
		sumTP += seconds * unwrapped
	}

	slope := (count*sumTP - sumT*sumP) / (count*sumTT - sumT*sumT)

	return carrierHz + slope/(2*math.Pi), nil
}

func onsetSample(samples []float64) int {
	peak := 0.0
	for _, sample := range samples {
		peak = max(peak, math.Abs(sample))
	}

	return max(0, slices.IndexFunc(samples, func(sample float64) bool {
		return math.Abs(sample) >= onsetFraction*peak
	}))
}

func mean(values []float64) float64 {
	sum := 0.0
	for _, value := range values {
		sum += value
	}

	return sum / float64(len(values))
}

func deviation(values []float64) float64 {
	centre, sum := mean(values), 0.0
	for _, value := range values {
		sum += (value - centre) * (value - centre)
	}

	return math.Sqrt(sum / float64(len(values)-1))
}

func median(values []float64) float64 {
	sorted := slices.Sorted(slices.Values(values))
	middle := len(sorted) / 2

	if len(sorted)%2 == 1 {
		return sorted[middle]
	}

	return (sorted[middle-1] + sorted[middle]) / 2
}

// quantile is the nearest-rank one, so it is always a value that was measured.
func quantile(values []float64, share float64) float64 {
	sorted := slices.Sorted(slices.Values(values))

	return sorted[int(math.Round(share*float64(len(sorted)-1)))]
}
