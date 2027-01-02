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
		{"attack layer off", func(drum *physical.PhysicalDrum) { drum.Attack.Enabled = false }},
		{"film loss doubled", film(2)},
	}
}

// scored is the spectral envelope of one variant and its total, as the objective has
// them, and the spectral envelope with the noise added to the render.
type scored struct {
	total, spectral, withNoise float64
	// terms are all nine with the noise, each over its gate, so that they add up to
	// the total of today's objective.
	terms match.Terms
	// noisy counts renders in which a band was taken for noise.
	noisy int
	// rings are the ring times of the (0,1), of the takes in which it was found.
	rings []float64
	err   error
}

// strike renders one stroke and measures it.
func strike(drum physical.PhysicalDrum, velocity01 float64, options match.Options) (match.Features, error) {
	model, err := physical.NewDoubleHead(drum)
	if err != nil {
		return match.Features{}, fmt.Errorf("build the drum: %w", err)
	}

	if err := model.Trigger(velocity01); err != nil {
		return match.Features{}, fmt.Errorf("strike: %w", err)
	}

	samples := make([]float64, int(renderSeconds*drum.SampleRateHz))
	model.Render(samples)

	features, err := match.Extract(samples, drum.SampleRateHz, options)
	if err != nil {
		return match.Features{}, fmt.Errorf("measure the render: %w", err)
	}

	return features, nil
}

func scoreVariant(read report, take match.Features, index int, drum physical.PhysicalDrum) scored {
	options := read.Options
	options.Noise = match.RecordedNoise()

	features, err := strike(drum, read.Best.Takes[index].Velocity01, options)
	if err != nil {
		return scored{err: err}
	}

	with := match.Distance(take, features, read.Weights)
	take.NoisePower = nil
	terms := match.Distance(take, features, read.Weights)

	result := scored{total: terms.Total, spectral: terms.SpectralEnvelope, withNoise: with.SpectralEnvelope}
	result.terms = match.OverGates(with, read.Weights)

	if ring := ringTime(features, read.Best.Pitch.ModelHz); ring > 0 {
		result.rings = []float64{ring}
	}

	if features.NoisePower != nil {
		result.noisy = 1
	}

	return result
}

// scoreVariants scores every change in every fit, as means over the takes.
func scoreVariants(reports []report, recordings []match.Features, changes []variant) ([][]scored, error) {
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
		mean.rings = append(mean.rings, result.rings...)
		addTerms(&mean.terms, result.terms, share)
	}

	return means, failed
}

func writeVariants(reports []report, recordings []match.Features, out io.Writer) error {
	changes := variants()

	means, err := scoreVariants(reports, recordings, changes)
	if err != nil {
		return err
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

	writeTerms(means, changes, out)

	return nil
}

// addTerms adds a share of one take's terms to the mean over the takes.
func addTerms(mean *match.Terms, terms match.Terms, share float64) {
	mean.PartialFrequency += terms.PartialFrequency * share
	mean.PartialLevel += terms.PartialLevel * share
	mean.PartialDecay += terms.PartialDecay * share
	mean.SpectralEnvelope += terms.SpectralEnvelope * share
	mean.Envelope += terms.Envelope * share
	mean.Glide += terms.Glide * share
	mean.AttackBalance += terms.AttackBalance * share
	mean.Unmatched += terms.Unmatched * share
	mean.Spurious += terms.Spurious * share
	mean.Pitch += terms.Pitch * share
	mean.Total += terms.Total * share
}

// writeTerms says which terms of today's objective pay for a change: the spectral
// envelope alone does not decide what a search prefers. The pitch is zero unless the
// report was scored with -pitch-term.
func writeTerms(means [][]scored, changes []variant, out io.Writer) {
	_, _ = fmt.Fprintln(out, "\nall terms over their gates, with the noise added; after the fit, the change from it")
	_, _ = fmt.Fprintf(out, "  %-32s %7s %7s %7s %7s %7s %7s %7s %7s %7s %7s %7s\n", "",
		"total", "freq", "level", "decay", "spectr", "envel", "glide", "attack", "unmatch", "spurio", "pitch")

	for change, one := range changes {
		_, _ = fmt.Fprintf(out, "  %s\n", one.name)

		for fit := range means {
			terms := means[fit][change].terms
			if change > 0 {
				addTerms(&terms, means[fit][0].terms, -1)
			}

			_, _ = fmt.Fprintf(out, "    fit %-26d %+7.2f %+7.2f %+7.2f %+7.2f %+7.2f %+7.2f %+7.2f %+7.2f %+7.2f %+7.2f %+7.2f\n",
				fit+1, terms.Total, terms.PartialFrequency, terms.PartialLevel, terms.PartialDecay,
				terms.SpectralEnvelope, terms.Envelope, terms.Glide, terms.AttackBalance,
				terms.Unmatched, terms.Spurious, terms.Pitch)
		}
	}
}

// writeLayer gives the attack layer a ring time of its own, which the model does not
// have, and its level with it: a layer that only gets shorter also gets quieter in the
// attack, and that is not its ring time's fault. Everything else stays as fitted, so a
// gain here is less than a search could reach and no gain is not proof of none.
func writeLayer(reports []report, recordings []match.Features, out io.Writer) error {
	rings := []float64{2, 1, 0.5, 0.25, 0.125, 0.0625}
	levels := []float64{0.5, 0.71, 1, 1.41, 2, 2.83, 4}

	var changes []variant

	for _, ring := range rings {
		for _, level := range levels {
			changes = append(changes, variant{
				fmt.Sprintf("ring x%-6g level x%-4g", ring, level),
				func(drum *physical.PhysicalDrum) {
					drum.Attack.DecayScale *= ring
					drum.Attack.LevelRelative *= level
				},
			})
		}
	}

	means, err := scoreVariants(reports, recordings, changes)
	if err != nil {
		return err
	}

	_, _ = fmt.Fprintln(out, "\nlowest total at each ring time of the attack layer, its level free; the level in brackets")
	_, _ = fmt.Fprintf(out, "  %-8s", "ring")

	for fit := range reports {
		_, _ = fmt.Fprintf(out, "%15s", fmt.Sprintf("fit %d", fit+1))
	}

	_, _ = fmt.Fprintln(out)

	for row, ring := range rings {
		_, _ = fmt.Fprintf(out, "  x%-7g", ring)

		for fit := range reports {
			best := 0

			for column := range levels {
				if means[fit][row*len(levels)+column].terms.Total < means[fit][row*len(levels)+best].terms.Total {
					best = column
				}
			}

			_, _ = fmt.Fprintf(out, "%15s", fmt.Sprintf("%.3f (%.2f)",
				means[fit][row*len(levels)+best].terms.Total, levels[best]))
		}

		_, _ = fmt.Fprintln(out)
	}

	return nil
}
