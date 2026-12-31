package main

import (
	"math"
	"math/rand"
	"testing"
)

const (
	testRateHz  = 44_100.0
	testSeconds = 0.8
)

var testModes = []struct{ hz, level, t60 float64 }{
	{115, 1, 1.7}, {191.7, 0.4, 1.2}, {287.3, 0.3, 1}, {472.8, 0.06, 0.7},
}

// strikes makes takes of the test modes whose frequencies all move by common cents
// and each by own cents on top, over noise at noiseLevel.
func strikes(count int, common, own, noiseLevel float64) [][]float64 {
	random := rand.New(rand.NewSource(1))
	takes := make([][]float64, count)

	for take := range takes {
		samples := make([]float64, int(testSeconds*testRateHz))
		shift := common * random.NormFloat64()

		for _, mode := range testModes {
			hz := mode.hz * math.Exp2((shift+own*random.NormFloat64())/1200)

			for index := range samples {
				seconds := float64(index) / testRateHz
				samples[index] += mode.level * math.Exp(-6.9078*seconds/mode.t60) * math.Sin(2*math.Pi*hz*seconds)
			}
		}

		for index := range samples {
			samples[index] += noiseLevel * random.NormFloat64()
		}

		takes[take] = samples
	}

	return takes
}

func measure(t *testing.T, takes [][]float64) spread {
	t.Helper()

	var modes []float64
	for _, mode := range testModes {
		modes = append(modes, mode.hz)
	}

	got, err := spreadOf(takes, testRateHz, modes, window{0.1, 0.5})
	if err != nil {
		t.Fatal(err)
	}

	return got
}

func TestSpreadRecoversPlantedJitter(t *testing.T) {
	t.Parallel()

	const common, own = 2, 1.5

	got := measure(t, strikes(30, common, own, 1e-4))
	if got.common < 1 || got.common > 3.5 {
		t.Errorf("common shift = %.2f cents, want about %d", got.common, common)
	}

	if median := quantile(got.residual, 0.5); median < 1 || median > 2 {
		t.Errorf("residual = %.2f cents, want about %.1f", median, own)
	}
}

// TestSpreadIgnoresACommonShift is the control: a drum that only drifts has no
// jitter of its own. The noise is the 55 dB of the dataset.
func TestSpreadIgnoresACommonShift(t *testing.T) {
	t.Parallel()

	got := measure(t, strikes(30, 2, 0, 3e-4))
	for mode, residual := range got.residual {
		t.Logf("%.1f Hz: %.3f cents", testModes[mode].hz, residual)

		if residual > 0.2 {
			t.Errorf("%.1f Hz varies by %.2f cents on its own, want under 0.2", testModes[mode].hz, residual)
		}
	}
}

func TestSpreadRefusesATakeThatIsTooShort(t *testing.T) {
	t.Parallel()

	if _, err := spreadOf([][]float64{make([]float64, 1000)}, testRateHz, []float64{115}, window{0.1, 0.5}); err == nil {
		t.Error("a take of 23 ms was read")
	}
}

// TestModesInCommonIgnoresWhereAFrequencyFalls puts a mode on either side of a
// multiple of the grouping width, where rounding would split it in two.
func TestModesInCommonIgnoresWhereAFrequencyFalls(t *testing.T) {
	t.Parallel()

	takes := make([][]float64, 30)
	for take := range takes {
		drift := 0.1
		if take%2 == 0 {
			drift = -0.1
		}

		takes[take] = []float64{114 + drift, 191.7, 210.8 + drift}
		if take < 5 {
			takes[take] = append(takes[take], 400) // in too few takes
		}
	}

	got := modesInCommon(takes)

	want := []float64{114, 191.7, 210.8}
	if len(got) != len(want) {
		t.Fatalf("modes = %.1f, want %.1f", got, want)
	}

	for mode := range want {
		if math.Abs(got[mode]-want[mode]) > 0.01 {
			t.Errorf("mode %d = %.2f Hz, want %.2f", mode, got[mode], want[mode])
		}
	}
}

// TestModesInCommonCountsATakeOnce keeps two close partials of the same takes from
// passing for one that is in all of them.
func TestModesInCommonCountsATakeOnce(t *testing.T) {
	t.Parallel()

	takes := make([][]float64, 30)
	for take := range 16 {
		takes[take] = []float64{300, 301}
	}

	if got := modesInCommon(takes); len(got) != 0 {
		t.Errorf("modes = %.1f, want none: only 16 takes of 30 have it", got)
	}
}
