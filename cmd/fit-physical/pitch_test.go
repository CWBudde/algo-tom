package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cwbudde/algo-tom/physical"
	"github.com/cwbudde/algo-tom/physical/match"
)

// takesOf gives every take of a drum sounding at fittedHz the pitch error it needs.
func takesOf(fittedHz float64, cents ...float64) []TakeResult {
	takes := make([]TakeResult, len(cents))
	for index, value := range cents {
		takes[index].Pitch = TakePitch{
			Measured: true, ReferenceHz: fittedHz * math.Exp2(-value/1200), FittedHz: fittedHz, Cents: value,
		}
	}

	return takes
}

// TestThePitchVerdictSeparatesTheTwoKindsOfWrong uses the two kinds the archived
// fits show: a (1,1) sitting on the recording's fundamental, and a drum that is
// simply out of tune.
func TestThePitchVerdictSeparatesTheTwoKindsOfWrong(t *testing.T) {
	t.Parallel()

	drum := physical.DefaultPhysicalDrum()

	fundamental, err := physical.PitchHz(drum, 20)
	if err != nil {
		t.Fatal(err)
	}

	overtone, err := physical.LowestHeardHz(drum, 1, 20)
	if err != nil {
		t.Fatal(err)
	}

	ratio := 1200 * math.Log2(overtone/fundamental)

	cases := map[string]struct {
		cents []float64
		off   bool
		swap  string
	}{
		"in tune":                        {[]float64{-12, 4, 9}, false, ""},
		"flat, inside the tolerance":     {[]float64{-73, -73, -73}, false, ""},
		"one stray reading":              {[]float64{3, -ratio, 5}, false, ""},
		"the (1,1) on the fundamental":   {[]float64{-ratio, -ratio + 90, -ratio}, true, swapLow},
		"the fundamental on the (1,1)":   {[]float64{ratio, ratio, ratio - 90}, true, swapHigh},
		"far off and nothing lines up":   {[]float64{-480, -480, -480}, true, ""},
		"an octave off is not that swap": {[]float64{1200, 1200, 1200}, true, ""},
	}

	for name, test := range cases {
		got, err := summarizePitch(takesOf(fundamental, test.cents...), drum, match.DefaultOptions())
		if err != nil {
			t.Fatal(err)
		}

		if !got.Measured || got.Off != test.off || got.Swap != test.swap {
			t.Errorf("%s: got %+v, want off %v and swap %q", name, got, test.off, test.swap)
		}
	}

	// The render's own (0,1) can be too quiet to read. Its (1,1) then reads as the
	// recording's note, zero cents off, and the drum is still a fifth too low.
	got, err := summarizePitch(takesOf(overtone, 0, 0), drum, match.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	if !got.Off || got.Swap != swapLow {
		t.Errorf("a swap hidden by a quiet fundamental passes: %+v", got)
	}

	var out strings.Builder
	writePitch(&out, Candidate{Pitch: got})

	if !strings.Contains(out.String(), "WARNING: the pitch is off") || !strings.Contains(out.String(), swapLow) {
		t.Errorf("the summary does not say so:\n%s", out.String())
	}

	// Every take reads in tune here, and a count of none would contradict the verdict.
	if got.TakesOff != 0 || strings.Contains(out.String(), "0 of 2") {
		t.Errorf("the verdict comes with a count of none:\n%s", out.String())
	}
}

// TestStrokesOffBothWaysDoNotCancel uses readings of Result 34b. The median of the
// first fit is one cent, and seven of its eight strokes are off.
func TestStrokesOffBothWaysDoNotCancel(t *testing.T) {
	t.Parallel()

	drum := physical.DefaultPhysicalDrum()

	fundamental, err := physical.PitchHz(drum, 20)
	if err != nil {
		t.Fatal(err)
	}

	cases := map[string]struct {
		cents    []float64
		takesOff int
		off      bool
		says     string
	}{
		"anchored, even, 8": {
			[]float64{-121, 1, 3323, 816, 3323, 3325, -274, -279},
			7, true,
			"WARNING: the pitch is off on 7 of 8 takes",
		},
		"anchored, odd, 7": {
			[]float64{4, 0, -1, -1, -2, -121, -124, -129},
			3, false,
			"WARNING: 3 of 8 takes are off pitch",
		},
		"anchored, odd, 3": {
			[]float64{3, -1, -2, -2, -3, 6, 3090, -5},
			1, false,
			"WARNING: 1 of 8 takes is off pitch",
		},
		"half of them high":    {[]float64{0, 0, 400, 400}, 2, true, "on 2 of 4 takes"},
		"half of them low":     {[]float64{0, 0, -400, -400}, 2, true, "on 2 of 4 takes"},
		"at the tolerance":     {[]float64{100, -100}, 0, false, ""},
		"every stroke in tune": {[]float64{-12, 4, 9}, 0, false, ""},
	}

	for name, test := range cases {
		// The recorded note stays and the render strays: it is one drum.
		takes := takesOf(fundamental, test.cents...)
		for index := range takes {
			takes[index].Pitch.ReferenceHz = fundamental
			takes[index].Pitch.FittedHz = fundamental * math.Exp2(test.cents[index]/1200)
		}

		// A stroke nobody could read is neither in tune nor off.
		takes = append(takes, TakeResult{})

		got, err := summarizePitch(takes, drum, match.DefaultOptions())
		if err != nil {
			t.Fatal(err)
		}

		if got.TakesOff != test.takesOff || got.TakesMeasured != len(test.cents) || got.Off != test.off {
			t.Errorf("%s: got %+v, want %d of %d off and the verdict %v",
				name, got, test.takesOff, len(test.cents), test.off)
		}

		var out strings.Builder
		writePitch(&out, Candidate{Pitch: got, Takes: takes})

		if warned := strings.Contains(out.String(), "WARNING"); warned != (test.says != "") ||
			!strings.Contains(out.String(), test.says) {
			t.Errorf("%s: want %q in\n%s", name, test.says, out.String())
		}
	}
}

// TestWithheldStrokesOffPitchAreStated: half the strokes that were off in Result 34b
// were withheld ones, which the table of the fitted takes does not show.
func TestWithheldStrokesOffPitchAreStated(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		pitch PitchSummary
		want  string
	}{
		{PitchSummary{Measured: true, TakesMeasured: 8, TakesOff: 3, ToleranceCents: 100}, "WARNING: 3 of 8 withheld takes are off pitch"},
		{PitchSummary{Measured: true, TakesMeasured: 8, ToleranceCents: 100}, ""},
	} {
		var out strings.Builder
		writeHoldout(&out, &Holdout{Fitted: Candidate{Pitch: test.pitch}}, "")

		if strings.Contains(out.String(), "WARNING") != (test.want != "") || !strings.Contains(out.String(), test.want) {
			t.Errorf("want %q in\n%s", test.want, out.String())
		}
	}
}

// TestAnUnreadPitchIsNotAPitchThatAgrees keeps the zero apart from the absence.
func TestAnUnreadPitchIsNotAPitchThatAgrees(t *testing.T) {
	t.Parallel()

	got := comparePitch(match.Features{}, match.Features{
		Partials: []match.Partial{{FrequencyHz: 240}},
	}, 20)
	if got.Measured {
		t.Errorf("a reference without partials reads %+v", got)
	}

	summary, err := summarizePitch([]TakeResult{{Pitch: got}},
		physical.DefaultPhysicalDrum(), match.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	if summary.Measured || summary.Off {
		t.Errorf("no take was read, and the summary says %+v", summary)
	}

	var out strings.Builder
	writePitch(&out, Candidate{Pitch: summary, Takes: []TakeResult{{Path: "a.wav", Pitch: got}}})

	if !strings.Contains(out.String(), "could not be read") {
		t.Errorf("the summary does not say so:\n%s", out.String())
	}
}

// TestTheReportStatesThePitchOfEveryTake runs the command on a target 118 Hz low
// and checks that both outputs carry the reading.
func TestTheReportStatesThePitchOfEveryTake(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "report.json")

	var stdout, stderr strings.Builder

	err := run([]string{
		"-reference", writeNamedSyntheticReference(t, "one.wav"),
		"-reference", writeNamedSyntheticReference(t, "two.wav"),
		"-report-only", "-set", "B.TUNE=2400", "-o", path,
	}, &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var report Report
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}

	for index, take := range report.Baseline.Takes {
		if !take.Pitch.Measured || math.Abs(take.Pitch.ReferenceHz-118) > 1 || take.Pitch.FittedHz <= 118 {
			t.Errorf("take %d: %+v, want 118 Hz against a higher drum", index+1, take.Pitch)
		}
	}

	if !report.Baseline.Pitch.Off {
		t.Errorf("a drum at 2400 N/m passes for one at 118 Hz: %+v", report.Baseline.Pitch)
	}

	for _, want := range []string{"lowest strong partial", "one.wav", "two.wav", "WARNING: the pitch is off"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("the text output does not contain %q:\n%s", want, stdout.String())
		}
	}
}
