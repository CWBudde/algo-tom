package main

import (
	"errors"
	"math"
)

// The reading of objective-validation Result 17: heterodyne at the drum's
// fundamental, smooth with a Gaussian, and take the frequency as the slope of
// the phase in an early and a late window after the onset.
const (
	carrierHz        = 240
	smoothingSeconds = 0.012
)

type window struct{ from, to float64 }

var (
	earlyWindow = window{0.05, 0.12}
	lateWindow  = window{0.40, 0.60}

	errTooShort = errors.New("take ends before the late window does")
)

// glide is how far the fundamental fell between the two windows, in pitch and in
// level. Positive means that it fell.
type glide struct {
	EarlyHz, LateHz, Cents float64
	FallDB                 float64
}

func readGlide(samples []float64, sampleRateHz float64) (glide, error) {
	onset := onsetSample(samples)

	earlyHz, earlyDB, err := readWindow(samples, sampleRateHz, onset, earlyWindow)
	if err != nil {
		return glide{}, err
	}

	lateHz, lateDB, err := readWindow(samples, sampleRateHz, onset, lateWindow)
	if err != nil {
		return glide{}, err
	}

	return glide{
		EarlyHz: earlyHz, LateHz: lateHz,
		Cents:  1200 * math.Log2(earlyHz/lateHz),
		FallDB: earlyDB - lateDB,
	}, nil
}

// onsetFraction is where on the way to its peak a take counts as begun.
const onsetFraction = 0.1

func onsetSample(samples []float64) int {
	peak := 0.0
	for _, sample := range samples {
		peak = max(peak, math.Abs(sample))
	}

	for index, sample := range samples {
		if math.Abs(sample) >= onsetFraction*peak {
			return index
		}
	}

	return 0
}

// readWindow is the least-squares slope of the smoothed baseband phase across one
// window, as an absolute frequency, and the mean level across it in decibels.
func readWindow(samples []float64, sampleRateHz float64, onset int, span window) (hz, levelDB float64, err error) {
	const step = 48 // samples between phase readings, a millisecond at 48 kHz

	first := onset + int(span.from*sampleRateHz)
	last := onset + int(span.to*sampleRateHz)
	reach := int(4 * smoothingSeconds * sampleRateHz)

	if last+reach >= len(samples) {
		return 0, 0, errTooShort
	}

	weights := make([]float64, 2*reach+1)
	for index := range weights {
		distance := float64(index-reach) / (smoothingSeconds * sampleRateHz)
		weights[index] = math.Exp(-distance * distance / 2)
	}

	var (
		count, sumT, sumP, sumTT, sumTP float64
		previous, unwrapped, sumDB      float64
	)

	for centre := first; centre <= last; centre += step {
		var inPhase, quadrature float64

		for index, weight := range weights {
			sample := centre + index - reach
			if sample < 0 {
				continue
			}

			sin, cos := math.Sincos(2 * math.Pi * carrierHz * float64(sample) / sampleRateHz)
			inPhase += weight * samples[sample] * cos
			quadrature -= weight * samples[sample] * sin
		}

		phase := math.Atan2(quadrature, inPhase)
		if count > 0 {
			unwrapped += math.Remainder(phase-previous, 2*math.Pi)
		}

		previous = phase
		sumDB += 20 * math.Log10(math.Hypot(inPhase, quadrature))
		seconds := float64(centre-first) / sampleRateHz
		count++
		sumT += seconds
		sumP += unwrapped
		sumTT += seconds * seconds
		sumTP += seconds * unwrapped
	}

	slope := (count*sumTP - sumT*sumP) / (count*sumTT - sumT*sumT)

	return carrierHz + slope/(2*math.Pi), sumDB / count, nil
}
