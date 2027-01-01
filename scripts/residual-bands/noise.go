package main

import (
	"fmt"
	"math"
	"slices"

	algofft "github.com/cwbudde/algo-fft"
	"github.com/cwbudde/algo-tom/physical/match"
)

const (
	// A band that falls by less than this from the first of these spans to the second
	// does not ring any more: it would take 8 s to fall by 60 dB, three times as long
	// as the slowest mode of the drum. Both lie before the recordings are faded out.
	restingDB = 3.0
)

var earlierSpan, laterSpan = [2]float64{0.8, 1.2}, [2]float64{1.2, 1.6}

// recording is one take: its band powers in each window, and those of its noise,
// both relative to the take's peak.
type recording struct {
	powers grid
	noise  []float64
}

func readRecordings(read report) ([]recording, error) {
	recordings := make([]recording, len(read.References))

	for take, named := range read.References {
		loaded, err := match.LoadReference(named.Path, named.Channel)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", named.Path, err)
		}

		target := read.Targets[take]
		hit := normalized(loaded.Samples[target.OnsetSample:])

		recordings[take], err = measureRecording(hit, loaded.SampleRateHz, target, read.Options.WindowFFTSize)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", named.Path, err)
		}
	}

	return recordings, nil
}

func measureRecording(hit []float64, rate float64, target match.Features, leastSize int) (recording, error) {
	powers, err := windowPowers(hit, rate, target, leastSize)
	if err != nil {
		return recording{}, err
	}

	earlier, err := bandPowers(span(hit, rate, earlierSpan[0], earlierSpan[1]), rate, target.BandCentresHz, leastSize)
	if err != nil {
		return recording{}, err
	}

	later, err := bandPowers(span(hit, rate, laterSpan[0], laterSpan[1]), rate, target.BandCentresHz, leastSize)
	if err != nil {
		return recording{}, err
	}

	return recording{powers: powers, noise: restingPowers(earlier, later)}, nil
}

// restingPowers is the noise of each band: its later level where the band has come to
// rest, and the median of those where a mode still covers it.
func restingPowers(earlier, later []float64) []float64 {
	var resting []float64

	noise := make([]float64, len(later))

	for band := range later {
		if 10*math.Log10(earlier[band]/later[band]) < restingDB {
			noise[band] = later[band]
			resting = append(resting, later[band])
		}
	}

	if len(resting) == 0 {
		return noise
	}

	for band := range noise {
		if noise[band] == 0 {
			noise[band] = median(resting)
		}
	}

	return noise
}

// noisyShares is, for each window and band, the share of takes in which at least half
// of the energy is noise.
func noisyShares(recordings []recording) grid {
	shares := make(grid, len(recordings[0].powers))

	for window := range shares {
		shares[window] = make([]float64, len(recordings[0].noise))

		for _, take := range recordings {
			for band, noise := range take.noise {
				if noise >= noiseShare*take.powers[window][band] {
					shares[window][band] += 1 / float64(len(recordings))
				}
			}
		}
	}

	return shares
}

func normalized(samples []float64) []float64 {
	peak := 0.0
	for _, value := range samples {
		peak = max(peak, math.Abs(value))
	}

	scaled := slices.Clone(samples)
	if peak == 0 {
		return scaled
	}

	for i := range scaled {
		scaled[i] /= peak
	}

	return scaled
}

func span(hit []float64, rate, from, to float64) []float64 {
	return hit[min(int(from*rate), len(hit)):min(int(to*rate), len(hit))]
}

// windowPowers is bandPowers for each window the objective looks through.
func windowPowers(hit []float64, rate float64, target match.Features, leastSize int) (grid, error) {
	powers := make(grid, len(target.Windows))

	for index, window := range target.Windows {
		var err error

		powers[index], err = bandPowers(
			span(hit, rate, window.StartSeconds, window.EndSeconds), rate, target.BandCentresHz, leastSize,
		)
		if err != nil {
			return nil, err
		}
	}

	return powers, nil
}

// bandPowers is the mean power of a segment in third-octave bands, under the Hann
// window the objective uses, so that segments of different lengths compare. The
// transform is the objective's too, the first power of two from leastSize on that holds
// the segment, because its bins decide what falls into a band.
func bandPowers(segment []float64, rate float64, centres []float64, leastSize int) ([]float64, error) {
	size := max(leastSize, 1)
	for size < len(segment) {
		size *= 2
	}

	plan, err := algofft.NewPlanReal64(size)
	if err != nil {
		return nil, fmt.Errorf("plan the transform: %w", err)
	}

	input, weight := make([]float64, size), 0.0

	for i, value := range segment {
		hann := 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(len(segment)))
		input[i] = value * hann
		weight += hann * hann
	}

	bins := make([]complex128, plan.SpectrumLen())
	if err := plan.Forward(bins, input); err != nil {
		return nil, fmt.Errorf("transform: %w", err)
	}

	powers, half, binsPerHz := make([]float64, len(centres)), math.Exp2(1.0/6), float64(size)/rate

	for band, centre := range centres {
		low := int(math.Ceil(centre / half * binsPerHz))
		high := min(int(centre*half*binsPerHz), len(bins)-1)

		for _, bin := range bins[low : high+1] {
			powers[band] += (real(bin)*real(bin) + imag(bin)*imag(bin)) / (weight * float64(size))
		}
	}

	return powers, nil
}

// shapeError is the objective's error of one window, from band powers: the RMS
// difference in dB once each side has lost its mean. added is the noise of the
// recording, or nil to score as the objective does.
func shapeError(recorded, rendered, added []float64) float64 {
	differences, mean := make([]float64, len(recorded)), 0.0

	for band := range recorded {
		power := rendered[band]
		if added != nil {
			power += added[band]
		}

		differences[band] = 10 * math.Log10((power+1e-30)/(recorded[band]+1e-30))
		mean += differences[band] / float64(len(recorded))
	}

	sum := 0.0
	for _, difference := range differences {
		sum += (difference - mean) * (difference - mean)
	}

	return math.Sqrt(sum / float64(len(differences)))
}
