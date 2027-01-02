package main

import (
	"errors"
	"fmt"
	"io"
	"math"
	"slices"

	"github.com/cwbudde/algo-tom/physical"
	"github.com/cwbudde/algo-tom/physical/match"
	"github.com/cwbudde/algo-tom/tomparams"
)

const (
	// reachSteps is how many settings of each knob the reach of the model is asked at.
	reachSteps = 11
	// reachVelocity01 is a stroke soft enough to leave the mode its own frequency.
	reachVelocity01 = 0.3
	// pitchWindowDB is what cmd/fit-physical calls strong enough to carry the pitch.
	pitchWindowDB = 20
	eightInches   = 0.2032
	// almostNone stands for a loss that is taken out: the attack layer divides by it.
	almostNone = 1e-6
)

// losses are the ways the fundamental loses energy, each taken out and each halved.
func losses() []variant {
	film := func(scale float64) func(*physical.PhysicalDrum) {
		return func(drum *physical.PhysicalDrum) {
			for _, head := range []*physical.Head{&drum.Batter, &drum.Resonant} {
				head.Loss0PerSecond *= scale
				head.Loss1MPerSecond *= scale
				head.Loss2M2PerSecond *= scale
			}

			drum.Attack.DecayScale *= scale
		}
	}
	cavity := func(scale float64) func(*physical.PhysicalDrum) {
		return func(drum *physical.PhysicalDrum) { drum.Cavity.LossPerSecond *= scale }
	}
	radiation := func(scale float64) func(*physical.PhysicalDrum) {
		return func(drum *physical.PhysicalDrum) { drum.AirLoad.RadiationScale *= scale }
	}

	return []variant{
		{"the fit", func(*physical.PhysicalDrum) {}},
		{"no film loss", film(almostNone)},
		{"no cavity loss", cavity(0)},
		{"no radiation", radiation(0)},
		{"no nonlinearity", func(drum *physical.PhysicalDrum) { drum.Nonlinearity.Enabled = false }},
		{"half the film loss", film(0.5)},
		{"half the cavity loss", cavity(0.5)},
		{"half the radiation", radiation(0.5)},
		{"the (0,1) alone slowed", slowFundamental},
	}
}

// slowFundamental takes up to the 6 /s off the (0,1) of each head that part the fits from
// the recordings, and leaves every other mode alone. A mode cannot lose less than nothing,
// so a head that has less to give gives what it has.
func slowFundamental(drum *physical.PhysicalDrum) {
	const excessPerSecond = 6

	model, err := physical.NewDoubleHead(*drum)
	if err != nil {
		return // and the variant reads like the fit, which the table shows
	}

	slow := func(head *physical.Head, count int, mode func(int) (physical.Mode, bool)) {
		for index := range count {
			if one, ok := mode(index); ok && one.AzimuthalOrder == 0 && one.RadialOrder == 1 {
				head.ModeDecayCorrections = correctFundamental(head.ModeDecayCorrections,
					-min(excessPerSecond, 0.999*one.DecayRatePerSecond))
			}
		}
	}

	slow(&drum.Batter, model.BatterModeCount(), model.BatterMode)
	slow(&drum.Resonant, model.ResonantModeCount(), model.ResonantMode)
}

// correctFundamental adds a rate to the (0,1) in a copy of a head's corrections, on top of
// what it has there.
func correctFundamental(corrections []physical.ModeDecayCorrection, perSecond float64) []physical.ModeDecayCorrection {
	corrected := slices.Clone(corrections)

	for index, one := range corrected {
		if one.AzimuthalOrder == 0 && one.RadialOrder == 1 {
			corrected[index].DecayRatePerSecond += perSecond

			return corrected
		}
	}

	return append(corrected, physical.ModeDecayCorrection{RadialOrder: 1, DecayRatePerSecond: perSecond})
}

// writeLosses is rules 1 to 3 of Result 40a.
func writeLosses(reports []report, recordings []match.Features, out io.Writer) error {
	changes := losses()

	means, err := scoreVariants(reports, recordings, changes)
	if err != nil {
		return err
	}

	_, _ = fmt.Fprintln(out, "\nthe (0,1) without one loss: ring time in s (takes), share of its decay rate, total")

	for change, one := range changes {
		_, _ = fmt.Fprintf(out, "  %s\n", one.name)

		for fit := range reports {
			mean, before := means[fit][change], means[fit][0]
			ring := median(mean.rings)
			share := 1 - median(before.rings)/ring

			_, _ = fmt.Fprintf(out, "    fit %d: %6.2f (%2d) %6.1f%% %8.3f\n",
				fit+1, ring, len(mean.rings), 100*share, mean.terms.Total)
		}
	}

	writeTerms(means, changes, out)

	return nil
}

// writeReach is rule 4 of Result 40a: how long the (0,1) of this size and pitch can ring
// over everything a search may change about its losses.
func writeReach(hertz float64, out io.Writer) error {
	specs := tomparams.Specs()
	_, _ = fmt.Fprintf(out, "\nring time in s of the (0,1) at %.1f Hz, 8\" x 8\"; down: resonant tension in N/m, across: AIR 0 to 1\n", hertz)

	for _, damp := range []float64{0, specs[tomparams.ParamDamping].Default} {
		_, _ = fmt.Fprintf(out, "  DAMP %.3g\n", specs[tomparams.ParamDamping].Map(damp))

		for row := range reachSteps {
			resonant := float64(row) / (reachSteps - 1)
			_, _ = fmt.Fprintf(out, "  %6.0f", specs[tomparams.ParamResonantTension].Map(resonant))

			for column := range reachSteps {
				ring, err := reachRing(hertz, damp, resonant, float64(column)/(reachSteps-1))
				if err != nil {
					return err
				}

				_, _ = fmt.Fprintf(out, " %5.2f", ring)
			}

			_, _ = fmt.Fprintln(out)
		}
	}

	return nil
}

// reachRing is NaN where the drum has no such pitch.
func reachRing(hertz, damp, resonant, air float64) (float64, error) {
	specs := tomparams.Specs()
	bank := tomparams.Defaults()
	bank[tomparams.ParamQuality] = 0
	bank[tomparams.ParamDiameter] = specs[tomparams.ParamDiameter].Unmap(eightInches)
	bank[tomparams.ParamShellDepth] = specs[tomparams.ParamShellDepth].Unmap(eightInches)
	bank[tomparams.ParamDamping] = damp
	bank[tomparams.ParamResonantTension] = resonant
	bank[tomparams.ParamCavityCoupling] = air

	const rate = 48_000

	drum, err := tomparams.Config(bank, tomparams.NeutralDecayAmount, rate)
	if err != nil {
		return 0, fmt.Errorf("the bank: %w", err)
	}

	tension := specs[tomparams.ParamBatterTension]

	drum.Batter.TensionNPerM, err = physical.TensionForPitch(drum, hertz, pitchWindowDB, tension.Min, tension.Max)
	if errors.Is(err, physical.ErrPitchUnreachable) {
		return math.NaN(), nil
	} else if err != nil {
		return 0, fmt.Errorf("hold the pitch: %w", err)
	}

	// The mode alone: no noise over it and no stroke that bends it.
	drum.Attack.Enabled = false

	features, err := strike(drum, reachVelocity01, match.DefaultOptions())
	if err != nil {
		return 0, err
	}

	if ring := ringTime(features, hertz); ring > 0 {
		return ring, nil
	}

	return math.NaN(), nil
}
