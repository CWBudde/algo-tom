package match

import (
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"testing"
)

func partialsAt(levelByHz ...float64) []Partial {
	partials := make([]Partial, 0, len(levelByHz)/2)
	for index := 0; index < len(levelByHz); index += 2 {
		partials = append(partials, Partial{FrequencyHz: levelByHz[index], LevelDB: levelByHz[index+1]})
	}

	return partials
}

func TestLowestStrongPartialPassesOverWhatIsFarBelowTheLoudest(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		partials []Partial
		want     float64
	}{
		"a quiet one below the note": {partialsAt(206, -26, 239, 0, 357, -13), 239},
		"the note under a louder overtone": {
			partialsAt(120, -8, 213, 0), 120,
		},
		"exactly on the window": {partialsAt(100, -20, 200, 0), 100},
	}

	for name, test := range cases {
		got, found := LowestStrongPartial(test.partials, 20)
		if !found || got.FrequencyHz != test.want {
			t.Errorf("%s: got %v Hz (%v), want %v Hz", name, got.FrequencyHz, found, test.want)
		}
	}

	if _, found := LowestStrongPartial(nil, 20); found {
		t.Error("found a partial among none")
	}
}

// TestTheCommittedTakesAgreeOnTheirPitch is the check the definition has to pass
// before anything is anchored to it: sixteen strikes of one drum, one pitch. The
// window is not tuned to get there. Anything from 3 to 25 dB gives the same answer.
func TestTheCommittedTakesAgreeOnTheirPitch(t *testing.T) {
	t.Parallel()

	options := DefaultOptions()
	takes := make([]Features, 0, 16)

	for take := 1; take <= 16; take++ {
		path := filepath.Join("..", "..", "reference", "tt08x08", "lp", "hd", fmt.Sprintf("v%02d.wav", take))

		reference, err := LoadReference(path, ChannelMono)
		if err != nil {
			t.Fatal(err)
		}

		features, err := Extract(reference.Samples, reference.SampleRateHz, options)
		if err != nil {
			t.Fatal(err)
		}

		takes = append(takes, features)

		for _, window := range []float64{3, options.GlidePartialWindowDB, 25} {
			partial, found := LowestStrongPartial(features.Partials, window)
			if !found || partial.FrequencyHz < 238 || partial.FrequencyHz > 242 {
				t.Errorf("take %d within %g dB: %.1f Hz, want about 240 Hz",
					take, window, partial.FrequencyHz)
			}
		}
	}

	pitch, err := SharedPitchHz(takes, options.GlidePartialWindowDB)
	if err != nil {
		t.Fatal(err)
	}

	if math.Abs(pitch-239) > 0.5 {
		t.Errorf("shared pitch %.2f Hz, want the softest take's 239.0 Hz", pitch)
	}
}

func TestSharedPitchIsTheLowestReadingOfTheMajority(t *testing.T) {
	t.Parallel()

	take := func(frequencyHz float64) Features {
		return Features{Partials: partialsAt(frequencyHz, 0)}
	}

	// Hard strikes read sharp, one take reads a noise peak below the drum.
	pitch, err := SharedPitchHz([]Features{
		take(134), take(155), take(130), take(80), take(128), take(131),
	}, 20)
	if err != nil {
		t.Fatal(err)
	}

	if pitch != 128 {
		t.Errorf("got %v Hz, want 128 Hz", pitch)
	}
}

func TestSharedPitchRefusesTakesThatDisagree(t *testing.T) {
	t.Parallel()

	take := func(frequencyHz float64) Features {
		return Features{Partials: partialsAt(frequencyHz, 0)}
	}

	cases := map[string][]Features{
		"no takes":            nil,
		"no partials":         {{}},
		"most takes silent":   {take(240), {}, {}},
		"two that differ":     {take(150), take(240)},
		"half of them differ": {take(150), take(151), take(240), take(300)},
	}

	for name, takes := range cases {
		if pitch, err := SharedPitchHz(takes, 20); !errors.Is(err, ErrNoSharedPitch) {
			t.Errorf("%s: got %v Hz and %v, want ErrNoSharedPitch", name, pitch, err)
		}
	}
}
