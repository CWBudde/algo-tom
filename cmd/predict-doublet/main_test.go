package main

import (
	"bytes"
	"encoding/json"
	"io"
	"math"
	"strings"
	"testing"
)

func TestPredictionCLI(t *testing.T) {
	// Illustrative geometry, not an N14 capture.
	args := strings.Fields("-radius-m .102 -depth-m .203 -batter-kg-per-m2 .24 -batter-n-per-m 650 -resonant-kg-per-m2 .19 -resonant-n-per-m 590 -air-kg-per-m3 1.2 -sound-m-per-s 343")
	var out bytes.Buffer
	if err := run(args, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	var r report
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	wantSingle := (2.404825557695773 / (2 * math.Pi * .102)) * math.Sqrt(650/.24)
	if math.Abs(r.BatterOnlyHz-wantSingle) > 1e-10 || r.ZeroCoupling.LowerHz != r.BatterOnlyHz ||
		r.ZeroCoupling.UpperHz != r.ResonantOnlyHz {
		t.Fatalf("incorrect uncoupled limits: %+v", r)
	}
	if len(r.Convergence) != 5 || r.Convergence[4].RadialModesPerHead != 16 {
		t.Fatalf("want full basis sweep, got %+v", r.Convergence)
	}
	last := r.Convergence[len(r.Convergence)-1]
	prev := r.Convergence[len(r.Convergence)-2]
	if last.LowerHz < r.ZeroCoupling.LowerHz || last.LowerHz > r.ZeroCoupling.UpperHz ||
		last.UpperHz < r.ZeroCoupling.UpperHz || math.Abs(last.UpperHz-prev.UpperHz) > .05 {
		t.Fatalf("unexpected interlacing/convergence: %+v", r)
	}

	if err := run(append(args, "-depth-m", "NaN"), io.Discard, io.Discard); err == nil {
		t.Fatal("invalid depth accepted")
	}
}

func TestLowestPair(t *testing.T) {
	for _, tc := range []struct {
		poles, gains []float64
		lower, upper float64
	}{
		{[]float64{10, 10}, []float64{3, 4}, 10, 35},
		{[]float64{15, 10}, []float64{0, 0}, 10, 15},
		{[]float64{1, 4}, []float64{1, 2}, (10 - math.Sqrt(52)) / 2, (10 + math.Sqrt(52)) / 2},
	} {
		a, b := lowestPair(tc.poles, tc.gains)
		if math.Abs(a-tc.lower) > 1e-12 || math.Abs(b-tc.upper) > 1e-12 {
			t.Fatalf("got %g, %g, want %g, %g", a, b, tc.lower, tc.upper)
		}
	}
}

// Published drums with the second head off and on. Tensions follow from the
// published (1,1) lines, 176/248 Hz for Gaerder's 14-inch tom and 349/407 Hz for
// Wagner's snare, through the same air-loaded membrane; the (0,1) frequencies are
// predictions. Without the air the single heads come out 23 % and 18 % high.
func TestAirLoadedPredictionOnPublishedDrums(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		input                geometry
		single, lower, upper float64
	}{
		{"Gaerder 2005, 14-inch tom", geometry{0.175, 0.25, 0.353, 1306, 0.353, 2600, 1.204, 343}, 90.3, 116, 0},
		{"Wagner 2006, 14-inch snare", geometry{0.175, 0.127, 0.353, 5990, 0.353, 6863, 1.204, 343}, 0, 240, 366},
	} {
		result, err := predict(tc.input)
		if err != nil {
			t.Fatal(err)
		}

		for _, check := range []struct{ got, want float64 }{
			{result.AirLoaded.SingleOpenShellHz, tc.single},
			{result.AirLoaded.LowerHz, tc.lower},
			{result.AirLoaded.UpperHz, tc.upper},
		} {
			if check.want != 0 && math.Abs(check.got/check.want-1) > 0.06 {
				t.Errorf("%s: %.1f Hz, measured %.1f", tc.name, check.got, check.want)
			}
		}

		if tc.single != 0 && result.BatterOnlyHz < 1.2*tc.single {
			t.Errorf("%s: the bare membrane reads %.1f Hz", tc.name, result.BatterOnlyHz)
		}
	}
}
