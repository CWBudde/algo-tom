package match

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"strings"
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

// pitchOnly scores nothing but the note.
var pitchOnly = Weights{Pitch: 1, MatchToleranceCents: 120}

func TestThePitchTermReadsTheNote(t *testing.T) {
	t.Parallel()

	recorded := partialsAt(206, -26, 240, 0, 380, -8)

	cases := map[string]struct {
		reference, candidate []Partial
		want                 float64
	}{
		"in tune, other overtones": {recorded, partialsAt(240, -3, 431, 0), 0},
		"25 cents sharp":           {recorded, partialsAt(240*math.Exp2(25.0/1200), 0, 380, -8), 25},
		"25 cents flat":            {recorded, partialsAt(240*math.Exp2(-25.0/1200), 0, 380, -8), 25},
		"a fifth low":              {recorded, partialsAt(160, 0, 240, -3), 120},
		"a strong tone below":      {recorded, partialsAt(160, -15, 240, 0, 380, -8), 120},
		"a weak tone below":        {recorded, partialsAt(160, -25, 240, 0, 380, -8), 0},
		"nothing in the render":    {recorded, nil, 120},
		"nothing in the take":      {nil, partialsAt(240, 0), 0},
	}

	for name, test := range cases {
		terms := Distance(Features{Partials: test.reference}, Features{Partials: test.candidate}, pitchOnly)

		if math.Abs(terms.Pitch-test.want) > 1e-9 || terms.Total != terms.Pitch {
			t.Errorf("%s: %v cents and total %v, want %v", name, terms.Pitch, terms.Total, test.want)
		}
	}
}

// TestThePitchTermIsOffByDefault holds that every total recorded before the term
// existed still means what it did.
func TestThePitchTermIsOffByDefault(t *testing.T) {
	t.Parallel()

	reference := Features{Partials: partialsAt(240, 0, 380, -8)}
	flat := Features{Partials: partialsAt(160, 0, 380, -8)}

	without := Distance(reference, flat, DefaultWeights())
	if without.Pitch != 0 {
		t.Errorf("the default weights score a pitch of %v cents", without.Pitch)
	}

	weights := DefaultWeights()
	weights.Pitch = 1.0 / 25

	with := Distance(reference, flat, weights)
	if got, want := with.Total-without.Total, 120.0/25; math.Abs(got-want) > 1e-9 {
		t.Errorf("a drum a fifth flat pays %v more, want %v", got, want)
	}

	if ratios := OverGates(with, weights); math.Abs(ratios.Pitch-120.0/25) > 1e-9 {
		t.Errorf("over its gate the term is %v", ratios.Pitch)
	}

	with.Pitch, with.Total = 0, without.Total
	if with != without {
		t.Errorf("the term moved another one: %+v, without it %+v", with, without)
	}

	for name, value := range map[string]any{
		"weights": DefaultWeights(), "gates": AdoptionGates(), "terms": without,
	} {
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}

		if strings.Contains(string(encoded), "pitch") {
			t.Errorf("%s mention a term that is off: %s", name, encoded)
		}
	}
}

// TestThePitchTermReadsWhatTheReportReads: the score and the pitch check of a report
// must call the same partial the note.
func TestThePitchTermReadsWhatTheReportReads(t *testing.T) {
	t.Parallel()

	if got := DefaultOptions().GlidePartialWindowDB; got != pitchWindowDB {
		t.Errorf("the report reads the pitch through %v dB, the term through %v", got, pitchWindowDB)
	}
}
