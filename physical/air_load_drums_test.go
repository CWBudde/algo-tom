package physical

import (
	"math"
	"testing"
)

// openShellModes is the bank of one head on an open shell.
func openShellModes(t *testing.T, radiusM, depthM, density, tension, massScale float64) map[[2]int]Mode {
	t.Helper()

	config := bareDrum(radiusM, depthM, [2]float64{density, tension}, [2]float64{density, tension})
	config.AirLoad.MassScale = massScale
	config.Cavity.Enabled = false
	config.Resonant.Enabled = false

	bank, err := GenerateModes(config)
	if err != nil {
		t.Fatal(err)
	}

	modes := map[[2]int]Mode{}

	for _, mode := range bank {
		if mode.Orientation == OrientationCosine {
			modes[[2]int{mode.AzimuthalOrder, mode.RadialOrder}] = mode
		}
	}

	return modes
}

func centsBetween(got, want float64) float64 { return 1200 * math.Log2(got/want) }

// Eight published readings of drums with one head. The tension comes from the
// (1,1), so the (0,1) is a prediction with nothing fitted. A membrane without air
// misses by 240 to 440 cents, which is what makes this the test of the air mass:
// there is no cavity spring and no second head to trade it against.
//
// Richardson 2010, Table 6.2 (12x9 in tom); Gärder 2005, Tables C.1 and C.2 (14 and
// 15 in toms); Wagner 2006, Table 4.2 (14x5 in snare, three tensions). The film
// density of the first is nominal, the others are 10 mil film.
func TestSingleHeadsCarryTheirAir(t *testing.T) {
	for _, tc := range []struct {
		name                         string
		radiusM, depthM, density     float64
		fundamentalHz, firstDipoleHz float64
	}{
		{"Richardson 1", 0.1524, 0.2286, 0.55, 88.2, 165},
		{"Richardson 2", 0.1524, 0.2286, 0.55, 103.7, 196.2},
		{"Richardson 3", 0.1524, 0.2286, 0.55, 116.4, 219.8},
		{"Gärder 14", 0.175, 0.25, 0.353, 90.3, 177},
		{"Gärder 15", 0.1875, 0.30, 0.353, 94, 193},
		{"Wagner 1", 0.175, 0.127, 0.353, 138, 255},
		{"Wagner 2", 0.175, 0.127, 0.353, 170, 311},
		{"Wagner 3", 0.175, 0.127, 0.353, 188, 352},
	} {
		for _, variant := range []struct{ massScale, low, high float64 }{
			{1, -40, 40}, {0, 200, 500},
		} {
			ratio := openShellModes(t, tc.radiusM, tc.depthM, tc.density, 1000, variant.massScale)
			// Every membrane frequency goes as the root of the tension, so one bank
			// gives the ratio at any of them.
			predicted := tc.firstDipoleHz *
				ratio[[2]int{0, 1}].FrequencyHz / ratio[[2]int{1, 1}].FrequencyHz

			offset := centsBetween(predicted, tc.fundamentalHz)
			if offset < variant.low || offset > variant.high {
				t.Errorf("%s, mass scale %.0f: (0,1) at %.1f Hz, measured %.1f (%+.0f cents)",
					tc.name, variant.massScale, predicted, tc.fundamentalHz, offset)
			}
		}
	}
}

// A kettledrum with a measured tension, so the frequencies are absolute: Rhaouti et
// al. 1999, 0.3175 m, 0.262 kg/m², 3325 N/m, (1,1) to (5,1). And the radiation-only
// decay times Christian et al. 1984 calculate for 5360 N/m, quoted in Packer 1993,
// Table 6.1. The kettle is a cylinder of its volume here. The lowest orders are the
// ones that radiate; beyond (3,1) both are too long to be heard and the model's
// grow faster.
func TestKettledrumFrequenciesAndRadiation(t *testing.T) {
	kettle := func(radiusM, tension float64) *DoubleHead {
		const volumeM3 = 0.14

		film := [2]float64{0.262, tension}
		config := bareDrum(radiusM, volumeM3/(math.Pi*radiusM*radiusM), film, film)
		config.Resonant.Enabled = false

		return buildDrum(t, config)
	}

	tuned := kettle(0.3175, 3325)
	for order, want := range map[int]float64{1: 147, 2: 221, 3: 288, 4: 357, 5: 424} {
		if got := linearModes(t, tuned, order, 1)[0].hz; math.Abs(got/want-1) > 0.02 {
			t.Errorf("(%d,1) at %.0f Hz, measured %.0f", order, got, want)
		}
	}

	radiating := kettle(0.32, 5360)
	for order, want := range map[int]float64{1: 0.8, 2: 1.8, 3: 4.6} {
		if got := linearModes(t, radiating, order, 1)[0].t60(); got/want < 0.7 || got/want > 1.35 {
			t.Errorf("(%d,1) rings %.2f s by radiation, published %.2f", order, got, want)
		}
	}
}

// twoHeadsTuned finds the tensions that put the two (1,1) branches on the measured
// lines, the slacker head's below.
func twoHeadsTuned(
	t *testing.T,
	config PhysicalDrum,
	batterHz, resonantHz float64,
) *DoubleHead {
	t.Helper()

	config.Quality = QualityDraft
	guess := func(head Head, frequencyHz float64) float64 {
		speed := 2 * math.Pi * frequencyHz * head.RadiusM / 3.8317

		return 1.4 * head.SurfaceDensityKgPerM2 * speed * speed
	}
	config.Batter.TensionNPerM = guess(config.Batter, batterHz)
	config.Resonant.TensionNPerM = guess(config.Resonant, resonantHz)

	for range 60 {
		model := buildDrum(t, config)
		pair := linearModes(t, model, 1, 2)
		batter := batterHz / pair[0].hz
		resonant := resonantHz / pair[1].hz

		if batterHz > resonantHz {
			batter, resonant = batterHz/pair[1].hz, resonantHz/pair[0].hz
		}

		if math.Abs(batter-1)+math.Abs(resonant-1) < 1e-4 {
			return model
		}

		config.Batter.TensionNPerM *= batter
		config.Resonant.TensionNPerM *= resonant
	}

	t.Fatalf("no tensions give (1,1) lines at %.1f and %.1f Hz", batterHz, resonantHz)

	return nil
}

// Wagner 2006, Table 4.3: a 14x5 in snare with both heads on has its (1,1) lines at
// 349 and 407 Hz and its (0,1) at 240 and 366. Tuned to the first pair, the second
// is a prediction, and it is the only published set that has both branches.
func TestWagnerTwoHeadedDoublet(t *testing.T) {
	predict := func(stiffnessScale float64) []linearMode {
		config := bareDrum(0.175, 0.127, [2]float64{0.353, 1}, [2]float64{0.353, 1})
		config.Cavity.StiffnessScale = stiffnessScale

		return linearModes(t, twoHeadsTuned(t, config, 349, 407), 0, 2)
	}

	rigid := predict(1)
	if lower, upper := centsBetween(rigid[0].hz, 240), centsBetween(rigid[1].hz, 366); math.Abs(lower) > 40 || math.Abs(upper) > 40 {
		t.Errorf("rigid cavity: %.1f and %.1f Hz (%+.0f and %+.0f cents)", rigid[0].hz, rigid[1].hz, lower, upper)
	}

	soft := predict(0.083)
	if offset := centsBetween(soft[1].hz, 366); offset > -400 {
		t.Errorf("a scale of 0.083 puts the upper branch at %.1f Hz, %+.0f cents", soft[1].hz, offset)
	}
}

// Richardson 2010, Table 6.5: ten tunings of one 12x9 in tom. Tensions from the two
// (1,1) lines, (0,1) predicted. The scatter over the tunings is what tells stiffness
// scales apart; it is 0.8 % at the rigid value against 5 % at the shipped one.
//
// The mean is not zero. With the air mass the two-headed (0,1) comes out about 2 %
// low, here and on a public 12x10 in tuning grid, where single heads and the snare
// above do not. See docs/physical-cavity.md.
func TestRichardsonTuningSeries(t *testing.T) {
	tunings := [][3]float64{
		{147.2, 219.4, 279.9},
		{168.9, 275.4, 287.5},
		{152.0, 267.9, 232.2},
		{124.2, 191.5, 224.0},
		{99.9, 139.7, 206.5},
		{120.5, 165.4, 256.8},
		{137.3, 180.9, 302.3},
		{167.5, 259.9, 305.3},
		{189.8, 310.7, 327.2},
		{145.5, 218.3, 279.9},
	}

	series := func(stiffnessScale float64) (mean, scatter float64) {
		squares := 0.0

		for _, tuning := range tunings {
			config := bareDrum(0.1524, 0.2286, [2]float64{0.55, 1}, [2]float64{0.353, 1})
			config.Cavity.StiffnessScale = stiffnessScale
			model := twoHeadsTuned(t, config, tuning[1], tuning[2])
			offset := centsBetween(linearModes(t, model, 0, 1)[0].hz, tuning[0])
			mean += offset / float64(len(tunings))
			squares += offset * offset / float64(len(tunings))
		}

		return mean, math.Sqrt(squares - mean*mean)
	}

	if mean, scatter := series(1); math.Abs(mean) > 45 || scatter > 18 {
		t.Errorf("rigid cavity: mean %+.0f cents, scatter %.0f", mean, scatter)
	}

	if mean, scatter := series(0.083); mean > -100 || scatter < 60 {
		t.Errorf("a scale of 0.083 now fits the series: mean %+.0f cents, scatter %.0f", mean, scatter)
	}
}
