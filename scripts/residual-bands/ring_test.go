package main

import (
	"slices"
	"testing"

	"github.com/cwbudde/algo-tom/physical"
)

func fundamentalDecay(t *testing.T, drum physical.PhysicalDrum) float64 {
	t.Helper()

	model, err := physical.NewDoubleHead(drum)
	if err != nil {
		t.Fatal(err)
	}

	for index := range model.BatterModeCount() {
		if mode, ok := model.BatterMode(index); ok && mode.AzimuthalOrder == 0 && mode.RadialOrder == 1 {
			return mode.DecayRatePerSecond
		}
	}

	t.Fatal("the batter has no (0,1)")

	return 0
}

// A fit can carry corrections of its own. Slowing the (0,1) has to start from them, keep
// those of other modes, and leave the fit it was given as it was.
func TestSlowingTheFundamentalStartsFromTheCorrectionsOfTheFit(t *testing.T) {
	carried := []physical.ModeDecayCorrection{
		{AzimuthalOrder: 1, RadialOrder: 1, DecayRatePerSecond: 2},
		{RadialOrder: 1, DecayRatePerSecond: 10},
	}

	fit := physical.DefaultPhysicalDrum()
	fit.Batter.ModeDecayCorrections = slices.Clone(carried)

	slowed := fit
	slowFundamental(&slowed)

	near(t, "taken off the (0,1)", fundamentalDecay(t, fit)-fundamentalDecay(t, slowed), 6, 1e-9)

	if len(slowed.Batter.ModeDecayCorrections) != 2 || slowed.Batter.ModeDecayCorrections[0] != carried[0] {
		t.Errorf("the other corrections became %+v", slowed.Batter.ModeDecayCorrections)
	}

	if !slices.Equal(fit.Batter.ModeDecayCorrections, carried) {
		t.Errorf("the fit itself was changed to %+v", fit.Batter.ModeDecayCorrections)
	}
}
