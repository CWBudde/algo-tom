package main

import (
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// script draws the given sides in turn.
func script(sides ...bool) func() bool {
	next := 0

	return func() bool {
		side := sides[next%len(sides)]
		next++

		return side
	}
}

func newTestSession(t *testing.T, path string, draw func() bool) *session {
	t.Helper()

	subject, err := openSession(path, draw)
	if err != nil {
		t.Fatal(err)
	}

	return subject
}

func TestTheChanceOfGuessing(t *testing.T) {
	for _, test := range []struct {
		right int
		want  float64
	}{{0, 1}, {11, 0.10506}, {12, 0.03841}, {16, 1.0 / 65536}} {
		if got := chanceOfGuessing(test.right, trialsPerChange); math.Abs(got-test.want) > 1e-5 {
			t.Errorf("%d of 16 right by guessing: %.5f, want %.5f", test.right, got, test.want)
		}
	}
}

func TestTwelveOfSixteenIsAudibleAndElevenIsNot(t *testing.T) {
	for right, want := range map[int]bool{11: false, 12: true, 16: true, 0: false} {
		subject := newTestSession(t, filepath.Join(t.TempDir(), "s.json"), script(true, false, false))

		for trial := range trialsPerChange {
			xIsA := subject.xIsA
			if err := subject.answer(trial, xIsA == (trial < right)); err != nil {
				t.Fatal(err)
			}
		}

		results := subject.results()
		if len(results) != 1 || results[0].Right != right || results[0].Audible != want {
			t.Errorf("%d right: %+v, want audible %v", right, results, want)
		}
	}
}

func TestEveryChangeIsAskedOnce(t *testing.T) {
	subject := newTestSession(t, filepath.Join(t.TempDir(), "s.json"), coin)

	asked := slices.Clone(subject.Order)
	slices.Sort(asked)

	want := make([]string, 0, len(changes))
	for _, change := range changes {
		want = append(want, change.ID)
	}

	slices.Sort(want)

	if !slices.Equal(asked, want) {
		t.Errorf("asked %v, want %v", asked, want)
	}
}

// Sixteen fair and independent draws are what the 4 % rests on.
func TestXIsDrawnAfreshForEveryTrial(t *testing.T) {
	want := []bool{true, true, false, true, false, false, true, false}
	draws := append([]bool{false, false, false, false, false}, want...) // five A/B draws come first
	subject := newTestSession(t, filepath.Join(t.TempDir(), "s.json"), script(draws...))

	for trial, side := range want {
		if subject.xIsA != side {
			t.Errorf("trial %d: X is A = %v, want %v", trial, subject.xIsA, side)
		}

		if err := subject.answer(trial, true); err != nil {
			t.Fatal(err)
		}
	}
}

func TestATrialIsAnsweredOnce(t *testing.T) {
	subject := newTestSession(t, filepath.Join(t.TempDir(), "s.json"), coin)

	if err := subject.answer(0, true); err != nil {
		t.Fatal(err)
	}

	for _, trial := range []int{0, 2, -1} {
		if err := subject.answer(trial, true); err == nil {
			t.Errorf("trial %d was accepted while trial 1 was open", trial)
		}
	}

	if got := len(subject.Trials); got != 1 {
		t.Errorf("%d trials are recorded, want 1", got)
	}
}

func TestASessionIsTakenUpWhereItStopped(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "s.json")
	first := newTestSession(t, path, coin)

	for trial := range 20 {
		if err := first.answer(trial, trial%3 == 0); err != nil {
			t.Fatal(err)
		}
	}

	second := newTestSession(t, path, coin)
	if !slices.Equal(first.Order, second.Order) || !slices.Equal(first.Trials, second.Trials) {
		t.Errorf("reopened as\n%+v\nwant\n%+v", second.record, first.record)
	}

	if !slices.Equal(first.results(), second.results()) {
		t.Errorf("results %+v, want %+v", second.results(), first.results())
	}
}

// Starting over a file that cannot be read would throw somebody's answers away.
func TestADamagedSessionIsNotReplaced(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.json")

	for _, content := range []string{"{", "{}", `{"order":["N23"],"afterIsA":{},"trials":[]}`} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}

		if _, err := openSession(path, coin); err == nil {
			t.Errorf("%s was opened", content)
		}

		if got, _ := os.ReadFile(path); string(got) != content {
			t.Errorf("%s was overwritten with %s", content, got)
		}
	}
}
