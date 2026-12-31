package physical

import (
	"math"
	"testing"
)

// rollOf renders a roll of uneven strokes and returns it with the mean number of
// solver iterations a sample took.
func rollOf(t *testing.T, model *DoubleHead) ([]float64, float64) {
	t.Helper()

	var output []float64

	iterations := 0
	gap := int(0.125 * model.config.SampleRateHz)

	for _, velocity := range []float64{1, 0.3, 0.6, 0.9, 0.2, 1, 0.5, 0.8} {
		if err := model.Trigger(velocity); err != nil {
			t.Fatal(err)
		}

		for range gap {
			tick := model.Tick()
			output = append(output, tick.Radiated)
			iterations += tick.NonlinearSolveIterations
		}
	}

	if steps := model.CouplingDivergedSteps(); steps != 0 {
		t.Errorf("%d steps were not solved", steps)
	}

	return output, float64(iterations) / float64(len(output))
}

// plainModel starts each step from the state it is in, as every version up to v0.2.0 did.
func plainModel(t *testing.T, config PhysicalDrum) *DoubleHead {
	t.Helper()

	model, err := NewDoubleHead(config)
	if err != nil {
		t.Fatal(err)
	}

	model.start.disabled = true

	return model
}

// apartDB is the largest difference between two renders against the peak of the first.
func apartDB(want, got []float64) float64 {
	peak, apart := 0.0, 0.0

	for index := range want {
		peak = max(peak, math.Abs(want[index]))
		apart = max(apart, math.Abs(got[index]-want[index]))
	}

	return 20 * math.Log10(apart/peak)
}

// TestTheSolverStartsNearTheSolution holds both halves of the bargain: fewer
// iterations, and a sound nobody can tell from the one before. 24 bits end at -144 dB.
//
// The stress drums are held to it over the first stroke only. A slack head struck again
// and again is chaotic: there the plain start drifts as far from itself when it is solved
// more finely, up to -14 dB after eight strokes, so a difference late in the roll says
// nothing about the solver. The default drum loses 6 dB a stroke, and has room for it.
func TestTheSolverStartsNearTheSolution(t *testing.T) {
	t.Parallel()

	drums := vonKarmanStressDrums()
	drums["default"] = DefaultPhysicalDrum()

	for name, config := range drums {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			model, err := NewDoubleHead(config)
			if err != nil {
				t.Fatal(err)
			}

			plain, plainIterations := rollOf(t, plainModel(t, config))
			output, iterations := rollOf(t, model)
			stroke := len(plain) / 8
			first, roll := apartDB(plain[:stroke], output[:stroke]), apartDB(plain, output)

			t.Logf("%.2f iterations instead of %.2f; %.0f dB apart after one stroke, %.0f after eight",
				iterations, plainIterations, first, roll)

			if iterations > plainIterations || name == "default" && iterations > 0.95*plainIterations {
				t.Errorf("%.2f iterations a sample are too many against %.2f", iterations, plainIterations)
			}

			if first > -200 {
				t.Errorf("one stroke moved by %.0f dB of its peak", first)
			}

			if name == "default" && roll > -150 {
				t.Errorf("a roll moved by %.0f dB of its peak", roll)
			}
		})
	}
}

// TestResetForgetsTheSolverStart renders the same phrase twice. A start left over from
// the first one would show in the last bits of the second.
func TestResetForgetsTheSolverStart(t *testing.T) {
	t.Parallel()

	model, err := NewDoubleHead(DefaultPhysicalDrum())
	if err != nil {
		t.Fatal(err)
	}

	first, _ := rollOf(t, model)

	model.Reset()

	if model.start.steps != 0 {
		t.Errorf("%d steps are still remembered after Reset", model.start.steps)
	}

	second, _ := rollOf(t, model)

	for index := range first {
		if first[index] != second[index] {
			t.Fatalf("sample %d is %v and was %v", index, second[index], first[index])
		}
	}
}

// TestSolverStartFollowsAParabola is what the extrapolation promises.
func TestSolverStartFollowsAParabola(t *testing.T) {
	t.Parallel()

	batterAt := func(step float64) float64 { return 100 + 3*step + 0.5*step*step }
	channelAt := func(step float64) float64 { return -7 + 2*step - 0.25*step*step }

	channels := make([]float64, 2)
	start := newSolveStart(len(channels))

	for step := range 3 {
		if _, _, known := start.next(channels, true); known {
			t.Fatalf("a start was offered after %d steps", step)
		}

		at := float64(step)
		start.keep(batterAt(at), 2*batterAt(at), []float64{channelAt(at), 5}, true)
	}

	batter, resonant, known := start.next(channels, true)
	if !known {
		t.Fatal("no start after three steps")
	}

	for name, pair := range map[string][2]float64{
		"batter":         {batter, batterAt(3)},
		"resonant":       {resonant, 2 * batterAt(3)},
		"first channel":  {channels[0], channelAt(3)},
		"second channel": {channels[1], 5},
	} {
		if math.Abs(pair[0]-pair[1]) > 1e-9 {
			t.Errorf("%s starts at %v, want %v", name, pair[0], pair[1])
		}
	}

	// A step solved without the coupling has no channel tensions to go on from.
	if _, _, known := start.next(channels, false); known {
		t.Error("a start with the coupling was offered for a step without it")
	}

	start.keep(1, 1, channels, false)

	if start.steps != 1 {
		t.Errorf("%d steps are remembered across the switch, want 1", start.steps)
	}
}

// TestSolverStartIsNeverSlack covers a tension that falls to rest: the parabola
// through it goes below zero, and no head is slacker than it was tuned.
func TestSolverStartIsNeverSlack(t *testing.T) {
	t.Parallel()

	var start solveStart
	for _, tension := range []float64{100, 40, 1} {
		start.keep(tension, tension, nil, true)
	}

	batter, resonant, known := start.next(nil, true)
	if !known || batter < 0 || resonant < 0 {
		t.Errorf("the solve starts at %v and %v N/m, known %v", batter, resonant, known)
	}
}
