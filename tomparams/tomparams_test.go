package tomparams

import (
	"errors"
	"math"
	"math/rand"
	"reflect"
	"testing"

	"github.com/cwbudde/algo-tom/physical"
)

func TestSpecsWellFormed(t *testing.T) {
	t.Parallel()

	if len(specs) != ParamAttackTone+1 {
		t.Fatalf("physical Tom has %d specs, want %d", len(specs), ParamAttackTone+1)
	}

	seen := make(map[string]bool, len(specs))

	for index, spec := range specs {
		if spec.ID == "" || spec.Label == "" || spec.Name == "" {
			t.Errorf("param %d has empty metadata: %+v", index, spec)
		}

		if seen[spec.ID] {
			t.Errorf("duplicate param ID %q", spec.ID)
		}

		seen[spec.ID] = true

		if spec.Min >= spec.Max {
			t.Errorf("%s: invalid range [%v, %v]", spec.ID, spec.Min, spec.Max)
		}

		if spec.Kind == KindExp && spec.Min <= 0 {
			t.Errorf("%s: exponential params need a positive Min, got %v", spec.ID, spec.Min)
		}

		if spec.Default < 0 || spec.Default > 1 {
			t.Errorf("%s: default %v outside [0, 1]", spec.ID, spec.Default)
		}

		if spec.Digits < 0 {
			t.Errorf("%s: negative Digits %d", spec.ID, spec.Digits)
		}

		if got := spec.Map(spec.Default); got != spec.Shipped {
			t.Errorf("%s: Map(Default) = %v, want %v", spec.ID, got, spec.Shipped)
		}
	}
}

// TestParamIDsAreStable pins the persistence addresses. Parameter values travel
// in share links as indexed byte slots, so reordering or renaming an entry
// silently reinterprets every link already in the wild — append only.
func TestParamIDsAreStable(t *testing.T) {
	t.Parallel()

	want := []string{
		"physicalTom.diameter",
		"physicalTom.batterTension",
		"physicalTom.resonantTension",
		"physicalTom.damping",
		"physicalTom.strikeRadius",
		"physicalTom.strikeAngle",
		"physicalTom.hardness",
		"physicalTom.shellDepth",
		"physicalTom.cavityCoupling",
		"physicalTom.nonlinearity",
		"physicalTom.pickupRadius",
		"physicalTom.pickupAngle",
		"physicalTom.quality",
		"physicalTom.asymmetry",
		"physicalTom.asymmetryAxis",
		"physicalTom.dampingTilt",
		"physicalTom.attackLevel",
		"physicalTom.attackTone",
	}

	// Covering every index matters: the list had fallen one entry behind, so the
	// damping tilt added at index 15 was outside the guard that exists to stop a
	// slot's meaning changing under links already in the wild.
	if len(want) != len(specs) {
		t.Fatalf("pinned %d IDs for %d specs; every index must be pinned", len(want), len(specs))
	}

	for index, id := range want {
		if got := specs[index].ID; got != id {
			t.Errorf("param %d ID = %q, want %q", index, got, id)
		}
	}
}

// TestSnapSurvivesByteQuantisation covers the actual failure the snap in Map
// exists for: persistence stores every scalar as one byte, so a default
// round-trips as a slightly different float.
func TestSnapSurvivesByteQuantisation(t *testing.T) {
	t.Parallel()

	for _, spec := range specs {
		quantised := math.Round(spec.Default*255) / 255
		if got := spec.Map(quantised); got != spec.Shipped {
			t.Errorf("%s: Map(%v) = %v after byte round-trip, want Shipped %v",
				spec.ID, quantised, got, spec.Shipped)
		}
	}
}

func TestMapEndpointsAndMonotonicity(t *testing.T) {
	t.Parallel()

	for _, spec := range specs {
		// The snap only covers a ±half-byte window, so unless a default sits at
		// an endpoint the endpoints map to Min/Max exactly.
		if got := spec.Map(0); got != spec.Min {
			t.Errorf("%s: Map(0) = %v, want Min %v", spec.ID, got, spec.Min)
		}

		if got := spec.Map(1); got != spec.Max {
			t.Errorf("%s: Map(1) = %v, want Max %v", spec.ID, got, spec.Max)
		}

		prev := spec.Map(0)

		for step := 1; step <= 100; step++ {
			got := spec.Map(float64(step) / 100)
			if got < prev {
				t.Fatalf("%s: Map is not monotonic at %d/100: %v after %v",
					spec.ID, step, got, prev)
			}

			prev = got
		}
	}
}

// TestUnmapInvertsMap is what lets a caller state a value in the unit the thing
// is measured in — cmd/fit-physical's -set pins an 8" tom's head at 0.2032 m
// through it — and an inversion that is wrong for one curve kind would be wrong
// silently, producing a plausible number for the wrong drum.
func TestUnmapInvertsMap(t *testing.T) {
	t.Parallel()

	for _, spec := range specs {
		for step := range 101 {
			position := float64(step) / 100

			value := spec.Map(position)

			// Map's default snap makes it non-injective inside a half-byte
			// window: every position in there returns Shipped, so only one of
			// them can come back. Unmap(Shipped) is Default by construction,
			// which is the direction -set relies on.
			if math.Abs(position-spec.Default) < ByteStep/2 {
				if got := spec.Unmap(value); got != spec.Default {
					t.Errorf("%s: Unmap(Shipped) = %v, want Default %v",
						spec.ID, got, spec.Default)
				}

				continue
			}

			if len(spec.Choices) > 0 {
				continue
			}

			if got := spec.Unmap(value); math.Abs(got-position) > 1e-9 {
				t.Errorf("%s: Unmap(Map(%v)) = %v, off by %g",
					spec.ID, position, got, got-position)
			}
		}
	}
}

// TestUnmapClampsBadInput keeps the inverse total. Callers are expected to
// range-check first — cmd/fit-physical refuses an out-of-range -set rather than
// clamping it — but Unmap itself must not return NaN or an infinity into a
// position that then indexes the search space.
func TestUnmapClampsBadInput(t *testing.T) {
	t.Parallel()

	for _, spec := range specs {
		for name, in := range map[string]float64{
			"far below Min": spec.Min - 1e6,
			"far above Max": spec.Max + 1e6,
			"zero":          0,
			"negative":      -1,
			"NaN":           math.NaN(),
			"+Inf":          math.Inf(1),
			"-Inf":          math.Inf(-1),
		} {
			got := spec.Unmap(in)
			if math.IsNaN(got) || got < 0 || got > 1 {
				t.Errorf("%s: %s input: Unmap(%v) = %v, outside [0, 1]",
					spec.ID, name, in, got)
			}
		}
	}
}

// TestMapClampsBadInput pins the contract clamp01 implements, and the infinity
// rows are the point: the drum engine *rejects* a non-finite input to zero
// rather than clamping it, so Map(+Inf) is Map(0) and not Map(1). A clamping
// spelling would read "the knob is at maximum" where the engine reads "this is
// not a number", and the two are different drums.
func TestMapClampsBadInput(t *testing.T) {
	t.Parallel()

	spec := specs[ParamDiameter]

	for name, in := range map[string]float64{
		"negative":  -1,
		"above one": 2,
		"NaN":       math.NaN(),
		"+Inf":      math.Inf(1),
		"-Inf":      math.Inf(-1),
	} {
		got := spec.Map(in)
		if got < spec.Min || got > spec.Max {
			t.Errorf("%s input: Map(%v) = %v, outside [%v, %v]",
				name, in, got, spec.Min, spec.Max)
		}
	}

	for _, in := range []float64{math.Inf(1), math.Inf(-1), math.NaN()} {
		if got, want := spec.Map(in), spec.Map(0); got != want {
			t.Errorf("Map(%v) = %v, want Map(0) = %v: non-finite input is rejected, not clamped",
				in, got, want)
		}
	}
}

// TestConfigAtDefaultsIsTheShippedModel pins the one property that makes the
// exported mapping trustworthy to an offline fitter: an untouched bank, at the
// strip's neutral DEC position, reproduces DefaultPhysicalDrum() exactly. Every
// knob's Shipped constant is supposed to be the model default it was read from,
// and the multiplicative knobs (DAMP, D.TILT, NLIN) are supposed to be neutral
// at 1. If either drifts, a fit run offline would be measuring a different
// instrument than the one the app ships, and nothing else would say so.
func TestConfigAtDefaultsIsTheShippedModel(t *testing.T) {
	t.Parallel()

	const sampleRate = 48_000

	got, err := Config(Defaults(), NeutralDecayAmount, sampleRate)
	if err != nil {
		t.Fatal(err)
	}

	want := physical.DefaultPhysicalDrum()
	want.SampleRateHz = sampleRate

	// One departure exists and is stated here rather than tolerated by a loose
	// comparison, so that a second one fails this test.
	//
	// MIC.A: the knob is in degrees, so the shipped 0.6 rad round-trips through
	// a division and a multiplication by 180/π and lands one ulp away.
	want.Pickup.AngleRad = specs[ParamPickupAngle].Shipped * math.Pi / 180

	if !reflect.DeepEqual(got, want) {
		t.Errorf("Config at defaults = %+v, want %+v", got, want)
	}
}

func TestConfigRejectsTheWrongBankWidth(t *testing.T) {
	t.Parallel()

	if _, err := Config(make([]float64, len(specs)-1), 0.5, 48_000); !errors.Is(err, ErrParamCount) {
		t.Errorf("error = %v, want ErrParamCount", err)
	}
}

// TestConfigIsValid keeps the mapping inside the model's own admissible set
// across the whole bank, not just at the defaults: every knob at each end of its
// travel, and a spread of interior positions, must still describe a drum the
// model will accept.
func TestConfigIsValid(t *testing.T) {
	t.Parallel()

	banks := map[string][]float64{
		"defaults": Defaults(),
		"all zero": make([]float64, len(specs)),
		"all one":  slicesRepeat(1, len(specs)),
		"spread":   spreadBank(),
	}

	for name, bank := range banks {
		for _, decay := range []float64{0, NeutralDecayAmount, 1} {
			config, err := Config(bank, decay, 48_000)
			if err != nil {
				t.Fatalf("%s at decay %v: %v", name, decay, err)
			}

			if err := config.Validate(); err != nil {
				t.Errorf("%s at decay %v is not a valid drum: %v", name, decay, err)
			}
		}
	}
}

func slicesRepeat(value float64, count int) []float64 {
	out := make([]float64, count)
	for i := range out {
		out[i] = value
	}

	return out
}

// spreadBank walks every knob to a different interior position, so no two
// parameters sit at the same normalized point and every branch of the mapping
// is exercised away from its detent.
func spreadBank() []float64 {
	out := make([]float64, len(specs))
	for i := range out {
		out[i] = math.Mod(0.17+0.23*float64(i), 1)
	}

	return out
}

// TestTensionCoefficientFollowsTheHeadArea holds Berger's 1/A: a head of two
// thirds the diameter stretches 2.25 times as much for the same deflection.
func TestTensionCoefficientFollowsTheHeadArea(t *testing.T) {
	t.Parallel()

	shipped := physical.DefaultPhysicalDrum()
	values := Defaults()
	values[ParamDiameter] = specs[ParamDiameter].Unmap(shipped.Batter.RadiusM * 2 * 2 / 3)

	config, err := Config(values, NeutralDecayAmount, 48_000)
	if err != nil {
		t.Fatal(err)
	}

	sizeRatio := shipped.Batter.RadiusM / config.Batter.RadiusM
	ratio := sizeRatio * sizeRatio
	if math.Abs(ratio-2.25) > 0.01 {
		t.Fatalf("the test drum's area ratio is %.3f, want 2.25", ratio)
	}

	for _, head := range []struct {
		name      string
		got, want float64
	}{
		{
			"batter", config.Nonlinearity.BatterTensionCoefficientNPerM3,
			ratio * shipped.Nonlinearity.BatterTensionCoefficientNPerM3,
		},
		{
			"resonant", config.Nonlinearity.ResonantTensionCoefficientNPerM3,
			ratio * shipped.Nonlinearity.ResonantTensionCoefficientNPerM3,
		},
	} {
		if math.Abs(head.got-head.want) > 1e-9*head.want {
			t.Errorf("%s coefficient = %.4g N/m3, want %.4g", head.name, head.got, head.want)
		}
	}
}

// TestDecayKnobScalesTheRingItself holds the strip DEC to what it promises on every
// voice: 0.5 to 1.5 times the ring of its base sound. Most of what the lowest modes lose
// goes into the air, so a DEC that reached the film alone moved the fundamental by 0.70
// to 1.16. The drum is linear here because a bend
// moves the partial off the frequency it is read at.
func TestDecayKnobScalesTheRingItself(t *testing.T) {
	t.Parallel()

	for _, order := range []int{0, 1} {
		neutral := ringSeconds(t, NeutralDecayAmount, order)

		for _, decay := range []float64{0, 1} {
			want := DecayScaleMin + decay
			if got := ringSeconds(t, decay, order) / neutral; math.Abs(got-want) > 0.02*want {
				t.Errorf("order %d at DEC %v rings %.3f times as long, want %.1f", order, decay, got, want)
			}
		}
	}
}

// ringSeconds is the T60 of the default drum's lowest mode of one azimuthal order, from
// its level in two windows 0.1 s apart.
func ringSeconds(t *testing.T, decay float64, order int) float64 {
	t.Helper()

	const (
		sampleRate = 48_000
		window     = 14_400
		apart      = 4800
	)

	config, err := Config(Defaults(), decay, sampleRate)
	if err != nil {
		t.Fatal(err)
	}

	config.Nonlinearity.Enabled = false
	config.Attack.Enabled = false
	// One line per pair: two would beat.
	config.Batter.TensionAsymmetry.SplitRatio = 0
	config.Resonant.TensionAsymmetry.SplitRatio = 0

	modes, err := physical.CoupledModes(config, order)
	if err != nil {
		t.Fatal(err)
	}

	model, err := physical.NewDoubleHead(config)
	if err != nil {
		t.Fatal(err)
	}

	if err := model.Trigger(1); err != nil {
		t.Fatal(err)
	}

	samples := make([]float64, 2*apart+window)
	model.Render(samples)

	level := func(from int) float64 {
		var real, imaginary float64

		for index := range window {
			hann := 0.5 - 0.5*math.Cos(2*math.Pi*float64(index)/window)
			phase := 2 * math.Pi * modes[0].FrequencyHz * float64(index) / sampleRate
			real += hann * samples[from+index] * math.Cos(phase)
			imaginary += hann * samples[from+index] * math.Sin(phase)
		}

		return 20 * math.Log10(math.Hypot(real, imaginary))
	}

	return 60 * apart / sampleRate / (level(apart) - level(2*apart))
}

// TestDampingKnobIsTheFilms separates DAMP from DEC: a pad on the head changes what the
// film loses and leaves the air as the geometry says.
func TestDampingKnobIsTheFilms(t *testing.T) {
	t.Parallel()

	values := Defaults()
	values[ParamDamping] = 1

	got, err := Config(values, NeutralDecayAmount, 48_000)
	if err != nil {
		t.Fatal(err)
	}

	want := physical.DefaultPhysicalDrum()
	if got.Batter.Loss1MPerSecond != 4*want.Batter.Loss1MPerSecond {
		t.Errorf("batter loss %v at full DAMP, want four times %v",
			got.Batter.Loss1MPerSecond, want.Batter.Loss1MPerSecond)
	}

	if got.AirLoad != want.AirLoad || got.Cavity.LossPerSecond != want.Cavity.LossPerSecond {
		t.Errorf("DAMP moved the air: %+v, cavity %v /s", got.AirLoad, got.Cavity.LossPerSecond)
	}
}

// TestTuningLeavesTheFilmsLossesAlone: what a film loses at a given wavenumber does
// not depend on its tension. What does, radiation, the model computes itself.
func TestTuningLeavesTheFilmsLossesAlone(t *testing.T) {
	t.Parallel()

	shipped := physical.DefaultPhysicalDrum()

	for _, position := range []float64{0, 1} {
		values := Defaults()
		values[ParamBatterTension] = position
		values[ParamResonantTension] = position

		config, err := Config(values, NeutralDecayAmount, 48_000)
		if err != nil {
			t.Fatal(err)
		}

		if want := specs[ParamBatterTension].Map(position); config.Batter.TensionNPerM != want {
			t.Errorf("B.TUNE at %v gives %v N/m, want %v", position, config.Batter.TensionNPerM, want)
		}

		for name, heads := range map[string][2]physical.Head{
			"batter":   {config.Batter, shipped.Batter},
			"resonant": {config.Resonant, shipped.Resonant},
		} {
			got, want := heads[0], heads[1]
			if got.Loss0PerSecond != want.Loss0PerSecond ||
				got.Loss1MPerSecond != want.Loss1MPerSecond ||
				got.Loss2M2PerSecond != want.Loss2M2PerSecond {
				t.Errorf("%s at %v N/m: losses %v, %v, %v, want %v, %v, %v",
					name, got.TensionNPerM,
					got.Loss0PerSecond, got.Loss1MPerSecond, got.Loss2M2PerSecond,
					want.Loss0PerSecond, want.Loss1MPerSecond, want.Loss2M2PerSecond)
			}
		}
	}
}

// peakOf renders one full strike and returns its largest sample, or NaN if any sample
// is not finite.
func peakOf(t *testing.T, bank []float64, decay, seconds float64) float64 {
	t.Helper()

	config, err := Config(bank, decay, 48_000)
	if err != nil {
		t.Fatal(err)
	}

	model, err := physical.NewDoubleHead(config)
	if err != nil {
		t.Fatal(err)
	}

	if err := model.Trigger(1); err != nil {
		t.Fatal(err)
	}

	peak := 0.0

	for range int(seconds * config.SampleRateHz) {
		sample := math.Abs(model.Tick().Radiated)
		if math.IsNaN(sample) || math.IsInf(sample, 0) {
			return math.NaN()
		}

		peak = max(peak, sample)
	}

	return peak
}

// TestTheLoudestKnobPositionsAreBounded holds the level over all knobs at once. The
// combination below is the loudest that twelve searches over all eighteen knobs and DEC
// found: a big slack head without tension nonlinearity, struck and heard at its centre
// with hardly any loss, and the attack layer at its end. It peaks at +17.2 dBFS.
//
// This is ahead of the mix headroom and the limiter, so being above 0 dBFS is no fault.
// The bound leaves a factor of 1.2.
func TestTheLoudestKnobPositionsAreBounded(t *testing.T) {
	t.Parallel()

	const boundDBFS = 18.8

	loudest := Defaults()
	for index, value := range map[int]float64{
		ParamDiameter:        0.48566,
		ParamBatterTension:   470,
		ParamResonantTension: 5470,
		ParamDamping:         0.25,
		ParamStrikeRadius:    0,
		ParamStrikeAngle:     88.38,
		ParamHardness:        1,
		ParamShellDepth:      0.05874,
		ParamCavityCoupling:  0.66476,
		ParamNonlinearity:    0,
		ParamPickupRadius:    0,
		ParamPickupAngle:     25.12,
		ParamAsymmetry:       1.7789,
		ParamAsymmetryAxis:   -73.81,
		ParamDampingTilt:     0,
		ParamAttackLevel:     0.04,
		ParamAttackTone:      8000,
	} {
		loudest[index] = specs[index].Unmap(value)
	}

	level := 20 * math.Log10(peakOf(t, loudest, 1, 2))
	t.Logf("loudest combination %+.2f dBFS", level)

	if !(level <= boundDBFS) {
		t.Errorf("loudest combination peaks at %+.2f dBFS, want at most %+.1f", level, boundDBFS)
	}

	// Corners of the knob space, where a drum is most likely to misbehave.
	random := rand.New(rand.NewSource(1))

	for range 60 {
		bank := make([]float64, len(specs))
		for index := range bank {
			bank[index] = float64(random.Intn(2))
		}

		decay := float64(random.Intn(2))
		if level := 20 * math.Log10(peakOf(t, bank, decay, 0.15)); !(level <= boundDBFS) {
			t.Errorf("knobs %v, DEC %v: %+.2f dBFS, want at most %+.1f", bank, decay, level, boundDBFS)
		}
	}
}
