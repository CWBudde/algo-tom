package main

import (
	"errors"
	"fmt"
	"math"

	"github.com/cwbudde/algo-tom/physical"
)

// tom is one recorded drum and what this command read off its hardest take.
type tom struct {
	inches, hertz float64
	recorded      curve
}

// toms are the head strikes of the 8"x8", 10"x8" and 12"x8" packs. Only the 8" low
// tuning is committed; docs/physical-objective-validation.md, Result 27b.
var toms = []tom{
	{12, 118.5, curve{118.5, [...]float64{452, 365, 306, 217, 156}, 2.83}},
	{12, 136.9, curve{136.9, [...]float64{341, 270, 187, 125, 104}, 2.80}},
	{12, 177.0, curve{177.0, [...]float64{149, 160, 111, 52, 21}, 1.11}},
	{10, 141.2, curve{141.2, [...]float64{506, 439, 319, 164, 94}, 2.68}},
	{10, 187.8, curve{187.8, [...]float64{279, 196, 160, 64, 35}, 1.06}},
	{10, 270.6, curve{270.6, [...]float64{42, 70, 58, 27, -4}, 0.64}},
	{8, 240.6, curve{240.6, [...]float64{141, 209, 118, 37, 30}, 1.16}},
}

const (
	modelRateHz      = 48_000.0
	modelSeconds     = 3.0
	recordedDepthM   = 0.2032
	pitchWindowDB    = 20
	metresPerInch    = 0.0254
	defaultHeadInch  = 12
	leastTensionNPM  = 100.0
	largestTensionNM = 12_000.0
)

var errPitch = errors.New("no tension gives this pitch")

// shippedAs is the shipped drum at another size and pitch. The two heads keep the
// ratio of their tensions, and nothing else moves.
func shippedAs(inches, hertz float64) (physical.PhysicalDrum, error) {
	drum := physical.DefaultPhysicalDrum()
	drum.Batter.RadiusM = inches * metresPerInch / 2
	drum.Resonant.RadiusM = drum.Batter.RadiusM
	drum.Cavity.DepthM = recordedDepthM

	area := (defaultHeadInch / inches) * (defaultHeadInch / inches)
	drum.Nonlinearity.BatterTensionCoefficientNPerM3 *= area
	drum.Nonlinearity.ResonantTensionCoefficientNPerM3 *= area
	// The attack layer is noise around the pitch that is being read.
	drum.Attack.Enabled = false

	ratio := drum.Resonant.TensionNPerM / drum.Batter.TensionNPerM
	low, high := leastTensionNPM, largestTensionNM

	for range 30 {
		drum.Batter.TensionNPerM = math.Sqrt(low * high)
		drum.Resonant.TensionNPerM = ratio * drum.Batter.TensionNPerM

		pitch, err := physical.PitchHz(drum, pitchWindowDB)
		if err != nil {
			return drum, err
		}

		if pitch < hertz {
			low = drum.Batter.TensionNPerM
		} else {
			high = drum.Batter.TensionNPerM
		}
	}

	pitch, err := physical.PitchHz(drum, pitchWindowDB)
	if err != nil {
		return drum, err
	}

	if math.Abs(pitch/hertz-1) > 1e-3 {
		return drum, fmt.Errorf("%w: %.0f\" at %.1f Hz", errPitch, inches, hertz)
	}

	return drum, nil
}

// strikeShipped reads a full strike of that drum the way a recording is read.
func strikeShipped(inches, hertz float64) (curve, error) {
	drum, err := shippedAs(inches, hertz)
	if err != nil {
		return curve{}, err
	}

	model, err := physical.NewDoubleHead(drum)
	if err != nil {
		return curve{}, err
	}

	samples := make([]float64, int(modelSeconds*modelRateHz))

	if err := model.Trigger(1); err != nil {
		return curve{}, err
	}

	model.Render(samples)

	return readCurve(samples, modelRateHz, hertz)
}

// reportShipped prints every recorded drum above the shipped one tuned to it.
func reportShipped() error {
	printHeader("drum")

	for _, drum := range toms {
		name := fmt.Sprintf("%.0f\" at %.1f Hz", drum.inches, drum.hertz)
		printRow(name+", recorded", drum.recorded)

		shipped, err := strikeShipped(drum.inches, drum.hertz)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}

		printRow(name+", model", shipped)
	}

	return nil
}
