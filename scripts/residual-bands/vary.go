package main

import (
	"errors"
	"fmt"
	"io"
	"runtime"

	"github.com/cwbudde/algo-tom/physical"
	"github.com/cwbudde/algo-tom/physical/match"
)

const renderSeconds = 2

var errNoTargets = errors.New("a variant could not be scored")

// variant is one change to a fitted drum. It leaves the tension alone: none of them
// moves the pitch.
type variant struct {
	name   string
	change func(*physical.PhysicalDrum)
}

func variants() []variant {
	attack := func(scale float64) func(*physical.PhysicalDrum) {
		return func(drum *physical.PhysicalDrum) { drum.Attack.DecayScale *= scale }
	}

	film := func(scale float64) func(*physical.PhysicalDrum) {
		return func(drum *physical.PhysicalDrum) {
			for _, head := range []*physical.Head{&drum.Batter, &drum.Resonant} {
				head.Loss0PerSecond *= scale
				head.Loss1MPerSecond *= scale
			}
			// The layer reads its own decay off the head, and is varied by itself.
			drum.Attack.DecayScale *= scale
		}
	}

	return []variant{
		{"the fit", func(*physical.PhysicalDrum) {}},
		{"attack layer rings 1/2 as long", attack(0.5)},
		{"attack layer rings 1/4 as long", attack(0.25)},
		{"film loss doubled", film(2)},
	}
}

// scored is the spectral envelope of one variant and its total, as the objective has
// them, and the spectral envelope with the noise added to the render.
type scored struct {
	total, spectral, withNoise float64
	// noisy counts renders in which a band was taken for noise.
	noisy int
	err   error
}

func scoreVariant(read report, take match.Features, index int, drum physical.PhysicalDrum) scored {
	model, err := physical.NewDoubleHead(drum)
	if err != nil {
		return scored{err: fmt.Errorf("build the drum: %w", err)}
	}

	if err := model.Trigger(read.Best.Takes[index].Velocity01); err != nil {
		return scored{err: fmt.Errorf("strike: %w", err)}
	}

	samples := make([]float64, int(renderSeconds*drum.SampleRateHz))
	model.Render(samples)

	options := read.Options
	options.Noise = match.RecordedNoise()

	features, err := match.Extract(samples, drum.SampleRateHz, options)
	if err != nil {
		return scored{err: fmt.Errorf("measure the render: %w", err)}
	}

	with := match.Distance(take, features, read.Weights)
	take.NoisePower = nil
	terms := match.Distance(take, features, read.Weights)

	result := scored{total: terms.Total, spectral: terms.SpectralEnvelope, withNoise: with.SpectralEnvelope}
	if features.NoisePower != nil {
		result.noisy = 1
	}

	return result
}

func writeVariants(reports []report, recordings []match.Features, out io.Writer) error {
	changes := variants()
	results := make(chan struct {
		fit, change int
		scored
	})
	slots := make(chan struct{}, max(1, runtime.NumCPU()-2))

	for fit, read := range reports {
		for change, one := range changes {
			drum := read.Best.Config
			one.change(&drum)

			for take := range recordings {
				go func() {
					slots <- struct{}{}

					defer func() { <-slots }()

					results <- struct {
						fit, change int
						scored
					}{fit, change, scoreVariant(read, recordings[take], take, drum)}
				}()
			}
		}
	}

	means := make([][]scored, len(reports))
	for fit := range means {
		means[fit] = make([]scored, len(changes))
	}

	var failed error

	for range len(reports) * len(changes) * len(recordings) {
		result := <-results
		if result.err != nil {
			failed = fmt.Errorf("%w: %w", errNoTargets, result.err)

			continue
		}

		mean, share := &means[result.fit][result.change], 1/float64(len(recordings))
		mean.total += result.total * share
		mean.spectral += result.spectral * share
		mean.withNoise += result.withNoise * share
		mean.noisy += result.noisy
	}

	if failed != nil {
		return failed
	}

	_, _ = fmt.Fprintln(out, "\none change at a time: total, spectral dB as scored, spectral dB with the noise added")

	for change, one := range changes {
		_, _ = fmt.Fprintf(out, "  %s\n", one.name)

		worse, better, noisy := 0, 0, 0

		for fit := range reports {
			mean, before := means[fit][change], means[fit][0]
			_, _ = fmt.Fprintf(out, "    fit %d: %7.3f %7.2f %7.2f\n", fit+1, mean.total, mean.spectral, mean.withNoise)

			noisy += mean.noisy

			if mean.spectral > before.spectral {
				worse++
			}

			if mean.withNoise < before.withNoise {
				better++
			}
		}

		_, _ = fmt.Fprintf(out, "    a band was taken for noise in %d of %d renders\n", noisy, len(reports)*len(recordings))

		if change > 0 {
			_, _ = fmt.Fprintf(out, "    worse as scored in %d of %d fits, better with the noise in %d\n",
				worse, len(reports), better)
		}
	}

	return nil
}
