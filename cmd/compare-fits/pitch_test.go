package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cwbudde/algo-tom/physical/match"
)

// TestThePitchOfEveryFitIsShownAndFlagged compares an old report with one in tune
// and one that is not. The old one must not read as agreement.
func TestThePitchOfEveryFitIsShownAndFlagged(t *testing.T) {
	dir := t.TempDir()
	velocities := []float64{0.2, 0.4}
	weights := match.DefaultWeights()

	pitched := func(cents, hertz float64, off bool, swap string) report {
		item := synthetic(velocities, weights, nil)
		item.Best.Pitch = &pitchSummary{
			Measured: true, ReferenceHz: 240, FittedHz: hertz, Cents: cents,
			Off: off, Swap: swap, ToleranceCents: 100,
		}

		for index := range item.Best.Takes {
			item.Best.Takes[index].Pitch = &takePitch{
				Measured: true, ReferenceHz: 240, FittedHz: hertz, Cents: cents,
			}
		}

		return item
	}

	swap := "the fit's (1,1) sits on the recording's (0,1)"
	paths := []string{
		writeReport(t, dir, "old.json", synthetic(velocities, weights, nil)),
		writeReport(t, dir, "tuned.json", pitched(-12, 238.3, false, "")),
		writeReport(t, dir, "swapped.json", pitched(-675, 162.5, true, swap)),
	}

	var stdout, stderr bytes.Buffer
	if err := run(paths, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}

	// The check ends where the terms begin, and the same names occur in both.
	section, _, found := strings.Cut(stdout.String(), "\nper-term")
	if !found {
		t.Fatalf("no terms after the pitch:\n%s", stdout.String())
	}

	lines := strings.Split(section, "\n")
	row := func(name string) string {
		found := ""

		for _, line := range lines {
			// The second mention: the header table comes first.
			if strings.Contains(line, name) {
				found = line
			}
		}

		return found
	}

	if got := row("old.json"); !strings.Contains(got, "not recorded") {
		t.Errorf("old report: %q", got)
	}

	if got := row("tuned.json"); !strings.Contains(got, "-12") || strings.Contains(got, "OFF") {
		t.Errorf("report in tune: %q", got)
	}

	if got := row("swapped.json"); !strings.Contains(got, "OFF PITCH") || !strings.Contains(got, swap) {
		t.Errorf("report off pitch: %q", got)
	}

	if got := strings.Fields(row(takeName(1))); len(got) != 4 ||
		got[1] != "-" || got[2] != "-12" || got[3] != "-675" {
		t.Errorf("per-take row: %q", got)
	}
}
