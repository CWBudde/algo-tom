// Package tomparams is the normalized knob bank for the physical Tom, and the
// mapping from it to the SI-valued configuration the model consumes.
//
// It exists as its own package because two very different callers need exactly
// the same mapping and must not each carry a copy: the shipped voice, which
// reads knob positions out of a UI and a share link, and the offline fitter,
// which searches over those same positions. A fit performed against a second
// spelling of the mapping measures a different instrument than the one that
// ships, and nothing downstream would say so — see Config.
//
// The Spec type here was the drum machine's per-voice parameter descriptor, and
// is shared with it by type alias rather than duplicated, for the same reason.
package tomparams

import "math"

// ByteStep is one step of the UI's 8-bit persistence quantisation. Map snaps
// to Shipped within half a step of Default; see Map.
const ByteStep = 1.0 / 255.0

// Kind selects a spec's curve.
type Kind uint8

// The two curves a Spec can take. Frequencies and times are always KindExp:
// the ear hears ratios, not differences.
const (
	KindLinear Kind = iota
	KindExp
)

func (k Kind) String() string {
	if k == KindExp {
		return "exp"
	}

	return "lin"
}

// Spec describes one tweakable synthesis parameter.
//
// Shipped is the constant the voice has always used and Default is its
// normalized position, derived by inverting the curve rather than typed by
// hand — so the table cannot drift from the sound it describes.
type Spec struct {
	ID      string // stable persistence key; append-only, never reordered
	Label   string // knob face, kept short
	Name    string // accessible-name fragment, e.g. "pitch sweep start"
	Unit    string // "Hz", "s", "" …
	Choices []string
	Kind    Kind
	Min     float64
	Max     float64
	Shipped float64
	Default float64
	Digits  int // display precision
}

// Map converts a normalized knob position to engineering units.
//
// Within half a persistence byte step of Default it returns Shipped exactly.
// Persistence quantises every scalar to one byte, so a default of 0.4648
// round-trips as 0.4667 — without this snap, saving and reloading would
// retune a 200 Hz body to 205 Hz on every untouched voice. The dead zone is
// ±0.2 %, i.e. sub-pixel on the Knob's 150 px full sweep, and reads as a
// detent at the default position.
func (s Spec) Map(value01 float64) float64 {
	val := clamp01(value01)

	if math.Abs(val-s.Default) < ByteStep/2 {
		return s.Shipped
	}

	if len(s.Choices) > 0 {
		return math.Round(val * float64(len(s.Choices)-1))
	}

	if s.Kind == KindExp {
		return s.Min * math.Pow(s.Max/s.Min, val)
	}

	return s.Min + (s.Max-s.Min)*val
}

// Unmap is Map's inverse: the normalized position at which this spec reads the
// given engineering value. Out-of-range values clamp to the ends of the range.
//
// It exists so that a caller who knows a value in the unit the instrument is
// actually described in — a head diameter in metres, a tension in N/m — can
// state it without hand-inverting the curve. cmd/fit-physical's -set does
// exactly that, and getting the exponential inversion wrong by hand is a silent
// error: 0.2032 m on SIZE is normalized 0.2098, and a plausible-looking 0.2032
// typed into -fix is 0.2027 m of *normalized position*, i.e. 0.203 m — which
// happens to be close enough to look right and is a coincidence of this one
// parameter's range.
//
// Round-tripping is exact except across Map's default snap: Map returns Shipped
// verbatim within half a persistence byte of Default, so Unmap(Map(x)) can
// differ from x inside that dead zone. Unmap(Shipped) is Default, which is the
// direction that matters here.
func (s Spec) Unmap(value float64) float64 {
	if math.IsNaN(value) {
		return s.Default
	}

	if value == s.Shipped {
		return s.Default
	}

	if len(s.Choices) > 0 {
		if len(s.Choices) == 1 {
			return 0
		}

		return clamp01(value / float64(len(s.Choices)-1))
	}

	if s.Kind == KindExp {
		// Min and Max are both positive on every exponential spec — a ratio
		// curve through zero has no meaning — but a caller can still ask for
		// zero or less, and log would return -Inf rather than an error.
		if value <= 0 {
			return 0
		}

		return clamp01(math.Log(value/s.Min) / math.Log(s.Max/s.Min))
	}

	if s.Max == s.Min {
		return 0
	}

	return clamp01((value - s.Min) / (s.Max - s.Min))
}

// Choice builds a discrete selector rendered by the same normalized knob
// as continuous parameters. shipped is the zero-based selected choice.
func Choice(id, label, name string, choices []string, shipped int) Spec {
	return Spec{
		ID: id, Label: label, Name: name, Choices: choices,
		Kind: KindLinear, Min: 0, Max: float64(len(choices) - 1),
		Shipped: float64(shipped), Default: float64(shipped) / float64(len(choices)-1),
	}
}

// Exp builds an exponentially mapped parameter. Frequencies and times are
// always exponential: the ear hears ratios, not differences.
func Exp(id, label, name, unit string, minVal, maxVal, shipped float64, digits int) Spec {
	return Spec{
		ID: id, Label: label, Name: name, Unit: unit,
		Kind: KindExp, Min: minVal, Max: maxVal, Shipped: shipped,
		Default: math.Log(shipped/minVal) / math.Log(maxVal/minVal),
		Digits:  digits,
	}
}

// Lin builds a linearly mapped parameter, used for levels and mixes.
func Lin(id, label, name, unit string, minVal, maxVal, shipped float64, digits int) Spec {
	return Spec{
		ID: id, Label: label, Name: name, Unit: unit,
		Kind: KindLinear, Min: minVal, Max: maxVal, Shipped: shipped,
		Default: (shipped - minVal) / (maxVal - minVal),
		Digits:  digits,
	}
}

// clamp01 is the drum engine's contract for every normalized setter, and must
// stay identical to it: a non-finite value is *rejected to zero* rather than
// clamped. Infinity is the case that matters — clamping +Inf to 1 would read as
// "the knob is at its maximum" where the engine reads it as "this input is not
// a number", and the two produce different drums.
func clamp01(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}

	if v < 0 {
		return 0
	}

	if v > 1 {
		return 1
	}

	return v
}
