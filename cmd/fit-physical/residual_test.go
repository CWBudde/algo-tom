package main

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-tom/physical/match"
)

func TestResidualAnalysisSeparatesStaticShapeFromTimeVariation(t *testing.T) {
	t.Parallel()

	centres := []float64{100, 200, 400}
	reference := match.Features{
		BandCentresHz: centres,
		Windows: []match.WindowFeature{
			{TimeWindow: match.TimeWindow{Name: "attack"}, BandDB: []float64{0, 0, 0}},
			{TimeWindow: match.TimeWindow{Name: "tail"}, BandDB: []float64{0, 0, 0}},
		},
	}

	t.Run("static shape is removable", func(t *testing.T) {
		t.Parallel()

		candidate := reference
		candidate.Windows = []match.WindowFeature{
			{TimeWindow: match.TimeWindow{Name: "attack"}, BandDB: []float64{1, 0, -1}},
			{TimeWindow: match.TimeWindow{Name: "tail"}, BandDB: []float64{1, 0, -1}},
		}

		analysis, err := analyzeResidual(
			[]match.Features{reference},
			[]TakeResult{{Features: candidate}},
		)
		if err != nil {
			t.Fatalf("analyzeResidual() error = %v", err)
		}

		last := analysis.StaticEQ[len(analysis.StaticEQ)-1]
		if math.Abs(last.MeanDB) > 1e-9 {
			t.Errorf("fully free static EQ residual = %g dB, want 0", last.MeanDB)
		}
	})

	t.Run("opposite windows are not removable", func(t *testing.T) {
		t.Parallel()

		candidate := reference
		candidate.Windows = []match.WindowFeature{
			{TimeWindow: match.TimeWindow{Name: "attack"}, BandDB: []float64{1, 0, -1}},
			{TimeWindow: match.TimeWindow{Name: "tail"}, BandDB: []float64{-1, 0, 1}},
		}

		analysis, err := analyzeResidual(
			[]match.Features{reference},
			[]TakeResult{{Features: candidate}},
		)
		if err != nil {
			t.Fatalf("analyzeResidual() error = %v", err)
		}

		want := math.Sqrt(2.0 / 3.0)
		last := analysis.StaticEQ[len(analysis.StaticEQ)-1]
		if math.Abs(last.MeanDB-want) > 1e-9 {
			t.Errorf("fully free static EQ residual = %g dB, want %g", last.MeanDB, want)
		}
	})
}

func TestResidualAnalysisRejectsMismatchedLayouts(t *testing.T) {
	t.Parallel()

	reference := match.Features{
		BandCentresHz: []float64{100, 200},
		Windows: []match.WindowFeature{
			{TimeWindow: match.TimeWindow{Name: "body"}, BandDB: []float64{0, 0}},
		},
	}
	candidate := match.Features{
		BandCentresHz: []float64{100, 250},
		Windows: []match.WindowFeature{
			{TimeWindow: match.TimeWindow{Name: "body"}, BandDB: []float64{0, 0}},
		},
	}

	if _, err := analyzeResidual(
		[]match.Features{reference},
		[]TakeResult{{Features: candidate}},
	); err == nil {
		t.Fatal("analyzeResidual() succeeded with mismatched bands")
	}
}
