package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/cwbudde/algo-tom/physical/match"
)

// drum is a set of partials: frequency and level below the loudest.
func drum(partials ...[2]float64) match.Features {
	var features match.Features
	for _, partial := range partials {
		features.Partials = append(features.Partials,
			match.Partial{FrequencyHz: partial[0], LevelDB: partial[1]})
	}

	return features
}

func near(t *testing.T, what string, got, want float64) {
	t.Helper()

	if math.Abs(got-want) > 1e-6 {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func TestPitchTerm(t *testing.T) {
	recorded := drum([2]float64{240, 0}, [2]float64{380, -6})

	for name, test := range map[string]struct {
		candidate match.Features
		want      float64
	}{
		"in tune":                        {drum([2]float64{240, -3}, [2]float64{390, 0}), 0},
		"an eighth of a tone sharp":      {drum([2]float64{240 * math.Exp2(25.0/1200), 0}), 25},
		"flat counts like sharp":         {drum([2]float64{240 * math.Exp2(-25.0/1200), 0}), 25},
		"a fifth too low is capped":      {drum([2]float64{160, 0}, [2]float64{240, -3}), 120},
		"a faint partial below is noise": {drum([2]float64{160, -30}, [2]float64{240, 0}), 0},
		"nothing to read pays the cap":   {drum(), 120},
	} {
		t.Run(name, func(t *testing.T) {
			near(t, "pitch term", pitchTerm(recorded, test.candidate), test.want)
		})
	}

	// As for the glide: without a reading of the recording there is nothing to charge.
	near(t, "a silent recording", pitchTerm(drum(), recorded), 0)
}

func TestTooLowTermChargesWhatTheObjectiveLetsPass(t *testing.T) {
	recorded := drum([2]float64{240, 0}, [2]float64{380, -6}, [2]float64{500, -10})
	weights := match.DefaultWeights()

	for name, test := range map[string]struct {
		candidate match.Features
		today     float64
		want      float64
	}{
		"the same drum": {recorded, 0, 0},
		// Audibility counts from -42 dB, so 42 of 42+42+36+32 lies below the recording.
		"as loud a partial below": {
			drum([2]float64{160, 0}, [2]float64{240, 0}, [2]float64{380, -6}, [2]float64{500, -10}),
			0, 42.0 / 152,
		},
		// Above the recording's highest nothing is charged, before or after.
		"a partial above": {
			drum([2]float64{240, 0}, [2]float64{380, -6}, [2]float64{500, -10}, [2]float64{900, 0}),
			0, 0,
		},
		"one above does not dilute one below": {
			drum([2]float64{160, 0}, [2]float64{240, 0}, [2]float64{380, -6}, [2]float64{500, -10}, [2]float64{900, 0}),
			0, 42.0 / 152,
		},
		"one inside the span is charged already": {
			drum([2]float64{240, 0}, [2]float64{300, 0}, [2]float64{380, -6}, [2]float64{500, -10}),
			42.0 / 152, 42.0 / 152,
		},
	} {
		t.Run(name, func(t *testing.T) {
			near(t, "the term today",
				match.Distance(recorded, test.candidate, weights).Spurious, test.today)
			near(t, "the wider term", tooLowTerm(recorded, test.candidate), test.want)
		})
	}
}

func TestGateIsTheNinetiethPercentileRoundedUp(t *testing.T) {
	values := []float64{1, 2, 3, 4, 5, 6, 7, 8, 11, 100}
	near(t, "gate", gateOf(values, 5), 15)
	near(t, "gate of a term that never moves", gateOf([]float64{0, 0, 0}, 5), 5)
}

func TestSeparatesWithinEachHalf(t *testing.T) {
	tuned := func(half string, total float64) bank { return bank{half: half, total: total} }
	off := func(half string, total float64) bank { return bank{half: half, total: total, off: true} }
	total := func(b bank) float64 { return b.total }

	for name, test := range map[string]struct {
		banks []bank
		want  verdict
	}{
		"apart in both":      {[]bank{tuned("odd", 1), off("odd", 2), tuned("even", 5), off("even", 6)}, separated},
		"mixed in one":       {[]bank{tuned("odd", 1), off("odd", 2), tuned("even", 7), off("even", 6)}, mixed},
		"a tie is not apart": {[]bank{tuned("odd", 2), off("odd", 2)}, mixed},
		"halves never meet":  {[]bank{tuned("odd", 9), off("odd", 10), tuned("even", 1), off("even", 2)}, separated},
		"one half all tuned": {[]bank{tuned("odd", 1), off("odd", 2), tuned("even", 1)}, separated},
		"nothing off pitch":  {[]bank{tuned("odd", 1), tuned("even", 2)}, nothingToTell},
		"nothing in tune":    {[]bank{off("odd", 1), off("even", 2)}, nothingToTell},
	} {
		t.Run(name, func(t *testing.T) {
			if got := separates(test.banks, total); got != test.want {
				t.Errorf("got %v, want %v", got, test.want)
			}
		})
	}
}

func TestStoredScoresMustBeReproduced(t *testing.T) {
	recorded := drum([2]float64{240, 0}, [2]float64{380, -6})
	rendered := drum([2]float64{250, 0}, [2]float64{380, -3})
	stored := match.Distance(recorded, rendered, match.DefaultWeights())

	if err := sameTerms(stored, match.Distance(recorded, rendered, match.DefaultWeights())); err != nil {
		t.Errorf("the same score was refused: %v", err)
	}

	stored.PartialLevel += 0.01
	if sameTerms(stored, match.Distance(recorded, rendered, match.DefaultWeights())) == nil {
		t.Error("a score that no longer comes out was accepted")
	}
}

func TestReadBankAveragesOverTheTakesAndRefusesOtherScores(t *testing.T) {
	recorded := drum([2]float64{240, 0}, [2]float64{380, -6})
	flat := drum([2]float64{160, 0}, [2]float64{240, 0}, [2]float64{380, -6})
	weights := match.DefaultWeights()

	// The shape cmd/fit-physical writes, with one take in tune and one a fifth low.
	write := func(t *testing.T, weights match.Weights, rendered ...match.Features) string {
		t.Helper()

		takes := []map[string]any{}
		targets := []match.Features{}

		for index, features := range rendered {
			targets = append(targets, recorded)
			takes = append(takes, map[string]any{
				"path":  filepath.Join("somewhere", []string{"v01.wav", "v03.wav"}[index]),
				"terms": match.Distance(recorded, features, match.DefaultWeights()), "features": features,
			})
		}

		raw, err := json.Marshal(map[string]any{
			"weights": weights, "targets": targets,
			"best": map[string]any{
				"terms": match.Terms{Total: 7, Spurious: 0.1},
				"pitch": map[string]any{"measured": true, "off": true, "cents": -702.0},
				"takes": takes,
			},
		})
		if err != nil {
			t.Fatal(err)
		}

		path := filepath.Join(t.TempDir(), "fit.json")
		if err := os.WriteFile(path, raw, 0o600); err != nil {
			t.Fatal(err)
		}

		return path
	}

	read, err := readBank(write(t, weights, recorded, flat))
	if err != nil {
		t.Fatal(err)
	}

	if read.name != "fit" || read.half != "v01 v03" || !read.off {
		t.Errorf("read %+v", read)
	}

	near(t, "mean of term A", read.pitch, 60)
	near(t, "mean of term B", read.tooLow, 42.0/120/2)
	near(t, "total with A at a gate of 5", read.withPitch(5), 7+12)
	// B replaces the share of invented partials, 0.1 at a gate of 0.25.
	near(t, "total with B at a gate of 0.5", read.withTooLow(0.5), 7-0.4+42.0/120/2/0.5)

	weights.Glide *= 2
	if _, err := readBank(write(t, weights, recorded)); err == nil {
		t.Error("a report scored under other weights was accepted")
	}
}
