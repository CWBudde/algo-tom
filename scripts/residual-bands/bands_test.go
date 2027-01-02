package main

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-tom/physical/match"
)

func near(t *testing.T, what string, got, want, within float64) {
	t.Helper()

	if math.Abs(got-want) > within {
		t.Errorf("%s = %v, want %v within %v", what, got, want, within)
	}
}

func TestSharedShare(t *testing.T) {
	same := [][]grid{{{{3, -3}}}, {{{3, -3}}}}
	near(t, "fits that err alike", sharedShare(same, grid{{3, -3}}, 0), 1, 1e-12)

	opposed := [][]grid{{{{3, -3}}}, {{{-3, 3}}}}
	near(t, "fits that err against each other", sharedShare(opposed, grid{{0, 0}}, 0), 0, 1e-12)
}

func TestRingTimeTakesTheStrongestPartialNearTheMode(t *testing.T) {
	features := match.Features{Partials: []match.Partial{
		{FrequencyHz: 239, LevelDB: -20, T60Seconds: 9},
		{FrequencyHz: 241, LevelDB: 0, T60Seconds: 1.1},
		{FrequencyHz: 260, LevelDB: 6, T60Seconds: 5},
	}}

	near(t, "the (0,1)", ringTime(features, 240), 1.1, 0)
	near(t, "a mode that is not there", ringTime(features, 400), 0, 0)
}

func TestNoisyShares(t *testing.T) {
	take := func(power float64) match.Features {
		return match.Features{
			BandCentresHz: []float64{250, 4000},
			NoisePower:    []float64{1e-10, 1e-10},
			Windows:       []match.WindowFeature{{BandPower: []float64{1, power}}},
		}
	}

	shares := noisyShares([]match.Features{take(1.5e-10), take(1e-8)})
	near(t, "a band that rings", shares[0][0], 0, 0)
	near(t, "a band down to the noise in one take of two", shares[0][1], 0.5, 1e-12)
}

func TestReportsThatDoNotCompareAreRefused(t *testing.T) {
	one := func(change func(*report)) report {
		features := match.Features{
			BandCentresHz: []float64{250, 500},
			Windows:       []match.WindowFeature{{BandDB: []float64{1, -1}}},
		}

		read := report{
			References: []reference{{Path: "a.wav", Channel: match.ChannelMono}},
			Targets:    []match.Features{features},
			Options:    match.DefaultOptions(),
		}
		read.Best.Takes = append(read.Best.Takes, struct {
			Velocity01 float64        `json:"velocity01"`
			Features   match.Features `json:"features"`
			Pitch      struct {
				ReferenceHz float64 `json:"referenceHz"`
			} `json:"pitch"`
		}{Features: features})
		change(&read)

		return read
	}

	first := one(func(*report) {})
	if !comparable(first, first) {
		t.Fatal("a report does not compare with itself")
	}

	for name, change := range map[string]func(*report){
		"another channel":     func(r *report) { r.References[0].Channel = match.ChannelLeft },
		"no references":       func(r *report) { r.References = nil },
		"other options":       func(r *report) { r.Options.WindowFFTSize *= 2 },
		"a window too few":    func(r *report) { r.Targets[0].Windows = nil },
		"a band too few":      func(r *report) { r.Best.Takes[0].Features.BandCentresHz = []float64{250} },
		"a render is missing": func(r *report) { r.Best.Takes = nil },
	} {
		if comparable(first, one(change)) {
			t.Errorf("%s: accepted", name)
		}
	}
}
