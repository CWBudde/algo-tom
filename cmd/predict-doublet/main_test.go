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
