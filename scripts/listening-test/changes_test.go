package main

import (
	"math"
	"reflect"
	"testing"

	"github.com/cwbudde/algo-tom/physical"
)

const oldDrumFromHere = "../glide-curve/drum-v0.2.0.json"

func bothDrums(t *testing.T) (shipped, old physical.PhysicalDrum) {
	t.Helper()

	shipped, old, err := loadDrums(oldDrumFromHere)
	if err != nil {
		t.Fatal(err)
	}

	return shipped, old
}

// Taking back all five changes has to give the old drum, field by field. A setting
// that moved with Result 28 and is in none of the five would be tested by nobody.
func TestTheFiveChangesAreAllThatChanged(t *testing.T) {
	shipped, old := bothDrums(t)

	got := shipped
	for _, change := range changes {
		change.takeBack(&got, old)
	}

	// The gain is what the loudness match replaces.
	got.Pickup.OutputGain = old.Pickup.OutputGain

	if !reflect.DeepEqual(got, old) {
		t.Errorf("all changes taken back:\n%+v\nwant the drum of v0.2.0:\n%+v", got, old)
	}
}

func TestEveryChangeTakesSomethingBack(t *testing.T) {
	shipped, old := bothDrums(t)

	for _, change := range changes {
		got := shipped
		change.takeBack(&got, old)

		if reflect.DeepEqual(got, shipped) {
			t.Errorf("%s changes nothing", change.ID)
		}
	}
}

// A listener who can hear a difference in pitch or level hears that and not the change.
func TestAPairDiffersInTheChangeAlone(t *testing.T) {
	t.Parallel()

	shipped, old := bothDrums(t)

	for _, change := range changes {
		t.Run(change.ID, func(t *testing.T) {
			t.Parallel()

			before, err := variant(shipped, old, change)
			if err != nil {
				t.Fatal(err)
			}

			want, got := pitchOf(t, shipped), pitchOf(t, before)
			if cents := 1200 * math.Log2(got/want); math.Abs(cents) > 1 {
				t.Errorf("the old version sounds at %.2f Hz and the new one at %.2f, %.1f cents apart", got, want, cents)
			}

			pair, err := renderPair(shipped, before)
			if err != nil {
				t.Fatal(err)
			}

			if len(pair.after) != len(pair.before) {
				t.Errorf("%d and %d samples; the length would give them away", len(pair.after), len(pair.before))
			}

			first, second := lufs(t, pair.after), lufs(t, pair.before)
			if math.Abs(first-second) > 0.05 {
				t.Errorf("%.2f and %.2f LUFS", first, second)
			}

			loudest := max(peak(pair.after), peak(pair.before))
			if math.Abs(loudest-clipPeak) > 1e-6 {
				t.Errorf("the pair peaks at %.4f, want %.2f", loudest, clipPeak)
			}

			if reflect.DeepEqual(pair.after, pair.before) {
				t.Error("both sides are the same sound")
			}
		})
	}
}

func pitchOf(t *testing.T, drum physical.PhysicalDrum) float64 {
	t.Helper()

	hz, err := physical.PitchHz(drum, pitchWindowDB)
	if err != nil {
		t.Fatal(err)
	}

	return hz
}

func lufs(t *testing.T, samples []float64) float64 {
	t.Helper()

	got, err := integratedLoudness(samples)
	if err != nil {
		t.Fatal(err)
	}

	return got
}
