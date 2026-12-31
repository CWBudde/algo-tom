package physical

import (
	"math"
	"testing"
)

// The region the 630 Hz band and the enclosed air's (1,1) mode share. That mode sits at
// 659.5 Hz in a rigid shell of this size and at 705 Hz in the shipped drum, where the
// heads load it.
const (
	airModeRegionLowHz  = 560.0
	airModeRegionHighHz = 800.0
)

// TestTheAirModeNoLongerOutlastsTheHeads records how PLAN.md N19 ended for the shipped
// drum. The 630 Hz band used to ring 0.72 s between neighbours at 0.21 and 0.20,
// because the air mode in it was coupled too weakly to lose anything to the heads. With
// the full air spring it shares their motion and their radiation.
//
// The air reaches only m = 1 there, so the other orders of the same region are the
// heads by themselves, and the comparison needs no target for the air's own loss. That
// loss is still not measured.
func TestTheAirModeNoLongerOutlastsTheHeads(t *testing.T) {
	t.Parallel()

	longest := func(config PhysicalDrum) (air, heads float64) {
		model := buildDrum(t, config)

		for order := range 7 {
			if order == 0 {
				continue // these radiate far more and are no measure of the film
			}

			for _, mode := range linearModes(t, model, order, 8) {
				if mode.hz < airModeRegionLowHz || mode.hz > airModeRegionHighHz {
					continue
				}

				if order == 1 {
					air = math.Max(air, mode.t60())
				} else {
					heads = math.Max(heads, mode.t60())
				}
			}
		}

		return air, heads
	}

	air, heads := longest(DefaultPhysicalDrum())
	t.Logf("shipped: the air's m = 1 modes ring up to %.3f s, the heads' others %.3f s", air, heads)

	if air <= 0 || heads <= 0 {
		t.Fatal("the region holds nothing to compare")
	}

	if air > heads {
		t.Errorf("the air mode rings %.3f s, longer than every head mode beside it (%.3f s)", air, heads)
	}

	// The control: the drum the anomaly was found on still shows it.
	air, heads = longest(earlierDrum())
	t.Logf("earlier: %.3f s against %.3f s", air, heads)

	if air < 2*heads {
		t.Errorf("on the earlier drum the air mode rings %.3f s against %.3f, so this comparison sees nothing", air, heads)
	}
}
