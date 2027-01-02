package match

import (
	"fmt"
	"math"
	"slices"
)

// NoiseOptions says how the noise a recording ends in is read, band by band. The zero
// value reads none, and the spectral envelope then compares every band as it is.
//
// It exists because a recording can say nothing below its own noise. Most bands of a
// close-microphone tom are down to it within half a second, and a render, which has
// none, was charged for that: the objective preferred a drum whose attack noise rang
// on and filled the gap. docs/physical-objective-validation.md, Results 37 and 38.
type NoiseOptions struct {
	// A band that falls by less than RestingDB from the first span to the second does
	// not ring any more, and its level in the second is its noise. The spans are
	// seconds after the onset. They have to end before a recording is faded out.
	EarlierStartSecs float64 `json:"earlierStartSecs"`
	EarlierEndSecs   float64 `json:"earlierEndSecs"`
	LaterStartSecs   float64 `json:"laterStartSecs"`
	LaterEndSecs     float64 `json:"laterEndSecs"`
	RestingDB        float64 `json:"restingDB"`
	// RestingShare is the share of the bands that has to be at rest before any of it is
	// believed. A render has none, but one slowly fading low band can look like it.
	RestingShare float64 `json:"restingShare"`
}

// RecordedNoise is how the noise of tt08x08/lp/hd can be read. Its takes are faded out
// from about 1.7 s, and its slowest mode falls by 10 dB from one span to the other.
func RecordedNoise() NoiseOptions {
	return NoiseOptions{
		EarlierStartSecs: 0.8,
		EarlierEndSecs:   1.2,
		LaterStartSecs:   1.2,
		LaterEndSecs:     1.6,
		RestingDB:        3,
		RestingShare:     1.0 / 3,
	}
}

// Active says whether noise is read at all.
func (n NoiseOptions) Active() bool { return n != NoiseOptions{} }

func (n NoiseOptions) validate() error {
	if !n.Active() {
		return nil
	}

	// Checked first: a NaN passes every comparison below, and would end as a slice bound.
	for _, value := range []float64{
		n.EarlierStartSecs, n.EarlierEndSecs, n.LaterStartSecs, n.LaterEndSecs, n.RestingDB, n.RestingShare,
	} {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("%w: noise options %+v", ErrInvalidOptions, n)
		}
	}

	if n.EarlierStartSecs < 0 || n.EarlierEndSecs <= n.EarlierStartSecs ||
		n.LaterStartSecs < n.EarlierEndSecs || n.LaterEndSecs <= n.LaterStartSecs ||
		!(n.RestingDB > 0) || !(n.RestingShare > 0 && n.RestingShare <= 1) {
		return fmt.Errorf("%w: noise read from %v..%v s and %v..%v s at %v dB in %v of the bands",
			ErrInvalidOptions, n.EarlierStartSecs, n.EarlierEndSecs, n.LaterStartSecs, n.LaterEndSecs,
			n.RestingDB, n.RestingShare)
	}

	return nil
}

// silentPower is far below anything a 24-bit file holds. A band down there is empty and
// has no noise, however steady it is.
const silentPower = 1e-20

// measureNoise returns the noise of each band as WindowFeature.BandPower has it, or nil
// if the hit is too short to read it or too few bands have come to rest. Where a mode still
// covers the noise it is taken to be the median of the bands at rest. An empty band has
// none.
func measureNoise(work *extractScratch, hit []float64, sampleRateHz float64, options Options, edges [][2]float64) ([]float64, error) {
	read := options.Noise
	if !read.Active() || int(read.LaterEndSecs*sampleRateHz) > len(hit) {
		return nil, nil
	}

	var spans [2][]float64

	for index, span := range [2][2]float64{
		{read.EarlierStartSecs, read.EarlierEndSecs},
		{read.LaterStartSecs, read.LaterEndSecs},
	} {
		segment := hit[int(span[0]*sampleRateHz):int(span[1]*sampleRateHz)]
		fftSize := transformSize(len(segment), options.WindowFFTSize)

		magnitude, err := work.spectrum(segment, fftSize)
		if err != nil {
			return nil, err
		}

		spans[index] = perSample(
			bandPowers(magnitude, sampleRateHz/float64(fftSize), edges), len(segment), fftSize,
		)
	}

	earlier, later := spans[0], spans[1]
	limit := math.Pow(10, read.RestingDB/10)
	noise := make([]float64, len(later))

	var resting []float64

	for band := range later {
		if later[band] > silentPower && earlier[band] < limit*later[band] {
			noise[band] = later[band]
			resting = append(resting, later[band])
		}
	}

	if len(resting) == 0 || float64(len(resting)) < read.RestingShare*float64(len(later)) {
		return nil, nil
	}

	slices.Sort(resting)
	middle := resting[len(resting)/2]

	for band := range noise {
		if noise[band] == 0 && later[band] > silentPower {
			noise[band] = middle
		}
	}

	return noise, nil
}

// perSample scales band powers of a Hann-windowed segment in place to the mean power of
// the signal in the band, so that segments and transforms of any length compare. The
// squares of a Hann window of n samples sum to 3n/8.
func perSample(powers []float64, samples, fftSize int) []float64 {
	scale := 1 / (0.375 * float64(samples) * float64(fftSize))
	for band := range powers {
		powers[band] *= scale
	}

	return powers
}

// BandErrors is candidate minus reference for each band of one window, as the spectral
// envelope compares them. ok is false if the candidate has no such window.
//
// Both sides are shapes, with their means removed. If noise was read off the reference
// it is first added to the candidate, less what the candidate has of its own: a second
// recording brings its noise with it, and a render brings none.
func BandErrors(reference, candidate Features, window int) (differences []float64, ok bool) {
	recorded := reference.Windows[window]

	index := slices.IndexFunc(candidate.Windows, func(w WindowFeature) bool {
		return w.Name == recorded.Name
	})
	if index < 0 {
		return nil, false
	}

	levels := levelsWithNoise(candidate.Windows[index], reference.NoisePower, candidate.NoisePower)

	overlap := min(len(recorded.BandDB), len(levels))
	differences = make([]float64, overlap)

	for band := range differences {
		differences[band] = levels[band] - recorded.BandDB[band]
	}

	return differences, true
}

// levelsWithNoise is the window's BandDB with noise added, less what the hit has of its
// own. With nothing to add it is BandDB itself, to the last bit.
func levelsWithNoise(window WindowFeature, noise, own []float64) []float64 {
	if len(noise) == 0 || len(window.BandPower) != len(noise) {
		return window.BandDB
	}

	raised, changed := slices.Clone(window.BandPower), false

	for band := range raised {
		missing := noise[band]
		if len(own) == len(noise) {
			missing -= own[band]
		}

		if missing > 0 {
			raised[band] += missing
			changed = true
		}
	}

	if !changed {
		return window.BandDB
	}

	return shapeDB(raised)
}
