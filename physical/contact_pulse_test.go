package physical

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"
)

// Everything measured in this file is read off the vector paths of the figures in
// Wagner 2006 (MSc thesis, KTH): one 14-inch snare batter head at 138 Hz, no
// snares, no lower head, a 53 g stick with the force sensor in its tip. The
// curves carry 300 to 1000 points per stroke, so the reading error is that of the
// plot, not of an eye.

// wagnerCrescendo is one crescendo from piano to forte. speedRatio is the
// impulse of each stroke over that of the last (Fig. 4.4, centre), which for one
// stick is the ratio of the striking speeds; offCentreMs is the contact time of
// the same crescendo 5.5 cm from the centre, 0.31 of the radius (Fig. 4.7).
var wagnerCrescendo = []struct{ speedRatio, offCentreMs float64 }{
	{0.049, 6.64},
	{0.086, 6.23},
	{0.171, 5.87},
	{0.324, 5.57},
	{0.506, 4.95},
	{0.647, 4.55},
	{0.844, 4.28},
	{1.000, 4.25},
}

// wagnerForteSpectrum is the force of the forte stroke at 0.31 of the radius
// (Fig. 4.6), in dB relative to its own impulse.
var wagnerForteSpectrum = []struct{ frequencyHz, levelDB float64 }{
	{100, -1.4},
	{150, -3.1},
	{200, -5.8},
	{240, -8.8},
	{300, -15.4},
	{350, -24.9},
	{400, -26.4},
	{450, -22.2},
	{500, -21.3},
	{600, -22.8},
	{700, -25.5},
	{800, -31.4},
	{900, -33.9},
	{1000, -33.6},
	{1200, -38.0},
	{1500, -42.2},
}

const (
	wagnerForteImpulseNS = 0.228
	wagnerFortePeakN     = 89.2
)

// halfSineDrum strikes with 15 g at 10 m/s, no rebound and the plain half-sine. It says
// so, rather than trusting the default to stay that way.
func halfSineDrum() PhysicalDrum {
	config := DefaultPhysicalDrum()
	config.Strike.MalletMassKg = 0.015
	config.Strike.VelocityMPerS = 10
	config.Strike.Restitution01 = 0
	config.Strike.Contact.Pulse = ContactPulseHalfSine

	return config
}

func measuredPulseDrum() PhysicalDrum {
	config := halfSineDrum()
	config.Strike.Contact.Pulse = ContactPulseMeasured

	return config
}

// prescribedForce returns the force one strike writes, without a drum under it.
func prescribedForce(config PhysicalDrum, velocity01 float64) []float64 {
	built := newContact(config)
	built.trigger(velocity01, 0)

	force := make([]float64, built.pulseSamples())
	for index := range force {
		force[index] = built.nextForce(0, 0)
	}

	return force
}

func pulseSeconds(config PhysicalDrum, velocity01 float64) float64 {
	return float64(len(prescribedForce(config, velocity01))) / config.SampleRateHz
}

func peakAndSum(force []float64) (peak, sum float64) {
	for _, sample := range force {
		peak = max(peak, sample)
		sum += sample
	}

	return peak, sum
}

// levelReImpulseDB is a pulse's spectrum relative to its own impulse.
func levelReImpulseDB(force []float64, sampleRateHz, frequencyHz float64) float64 {
	var real, imaginary, sum float64

	for index, sample := range force {
		sine, cosine := math.Sincos(
			2 * math.Pi * frequencyHz * float64(index) / sampleRateHz,
		)
		real += sample * cosine
		imaginary += sample * sine
		sum += sample
	}

	return 20 * math.Log10(math.Hypot(real, imaginary)/sum)
}

// TestTheZeroValuePulseIsTheHalfSine pins the shipped pulse sample for sample
// against the formula, so that the measured one cannot leak into it.
func TestTheZeroValuePulseIsTheHalfSine(t *testing.T) {
	t.Parallel()

	config := halfSineDrum()

	for _, velocity01 := range []float64{0, 0.3, 1} {
		seconds := 0.008 - 0.0025*velocity01
		count := int(math.Round(seconds * config.SampleRateHz))
		force := prescribedForce(config, velocity01)

		if len(force) != count {
			t.Fatalf("velocity %v: %d samples, want %d", velocity01, len(force), count)
		}

		want := make([]float64, count)
		addContactPulse(
			want, 0, count,
			config.Strike.MalletMassKg*config.Strike.VelocityMPerS*velocity01*
				config.SampleRateHz,
		)

		for index := range force {
			if force[index] != want[index] {
				t.Fatalf("velocity %v sample %d: %v, want %v",
					velocity01, index, force[index], want[index])
			}
		}
	}
}

func TestTheNewStrikeFieldsAreAbsentFromADefaultDocument(t *testing.T) {
	t.Parallel()

	document, err := json.Marshal(DefaultPhysicalDrum())
	if err != nil {
		t.Fatal(err)
	}

	for _, key := range []string{`"pulse"`, `"restitution01"`} {
		if strings.Contains(string(document), key) {
			t.Errorf("a default document carries %s", key)
		}
	}
}

// TestMeasuredPulseFollowsWagnersCrescendo is the velocity law against eight
// strokes. The law has one exponent and one anchor; only the last stroke is the
// anchor.
func TestMeasuredPulseFollowsWagnersCrescendo(t *testing.T) {
	t.Parallel()

	const toleranceFraction = 0.10

	config := measuredPulseDrum()
	config.Strike.VelocityMPerS = forteSpeedMPerS

	for _, stroke := range wagnerCrescendo {
		gotMs := pulseSeconds(config, stroke.speedRatio) * 1e3
		t.Logf("%.3f of forte: %.2f ms, measured %.2f",
			stroke.speedRatio, gotMs, stroke.offCentreMs)

		if math.Abs(gotMs/stroke.offCentreMs-1) > toleranceFraction {
			t.Errorf("%.3f of forte: contact %.2f ms, Wagner measured %.2f",
				stroke.speedRatio, gotMs, stroke.offCentreMs)
		}
	}

	// How far the force concentrates over the same crescendo: peak over impulse
	// rises from 272 to 423 per second (Fig. 4.4).
	const measuredRise = 423.0 / 272.0

	rise := pulseSeconds(config, wagnerCrescendo[0].speedRatio) / pulseSeconds(config, 1)
	if math.Abs(rise/measuredRise-1) > 0.05 {
		t.Errorf("piano to forte the pulse narrows by %.2f, measured %.2f", rise, measuredRise)
	}
}

// TestMeasuredPulseHasWagnersForceSpectrum decides the shape. The shipped pulse is
// put through the same comparison, because a bound that both pass decides nothing.
func TestMeasuredPulseHasWagnersForceSpectrum(t *testing.T) {
	t.Parallel()

	const mostRMSDB = 3.5

	deviationDB := func(config PhysicalDrum) float64 {
		config.Strike.VelocityMPerS = forteSpeedMPerS
		force := prescribedForce(config, 1)
		sum := 0.0

		for _, point := range wagnerForteSpectrum {
			// A true zero is infinitely far off; 40 dB is far enough.
			difference := min(40, math.Abs(
				levelReImpulseDB(force, config.SampleRateHz, point.frequencyHz)-point.levelDB,
			))
			sum += difference * difference
		}

		return math.Sqrt(sum / float64(len(wagnerForteSpectrum)))
	}

	measured := deviationDB(measuredPulseDrum())
	shipped := deviationDB(halfSineDrum())
	t.Logf("rms deviation up to 1.5 kHz: measured pulse %.1f dB, half-sine %.1f dB",
		measured, shipped)

	if measured > mostRMSDB {
		t.Errorf("the measured pulse is %.1f dB from Wagner's force, want %.1f",
			measured, mostRMSDB)
	}

	if shipped < 2*mostRMSDB {
		t.Errorf("the half-sine is only %.1f dB off, so this test decides nothing", shipped)
	}
}

// TestMeasuredPulseNarrowsTowardTheRim holds the strike-radius factor between the
// two readings of the same four forte strokes, which do not agree: the contact time
// (Fig. 4.7, mean of the crescendo) and the width that the force's peak over impulse
// implies (Fig. 4.6).
func TestMeasuredPulseNarrowsTowardTheRim(t *testing.T) {
	t.Parallel()

	at := func(radius01 float64) float64 {
		config := measuredPulseDrum()
		config.SampleRateHz = 192_000
		config.Strike.Radius01 = radius01

		return pulseSeconds(config, 1)
	}

	reference := at(0.31)

	for _, position := range []struct{ radius01, low, high float64 }{
		{0, 0.91, 1.10},
		{0.62, 0.89, 0.94},
		{0.93, 0.68, 0.83},
	} {
		ratio := at(position.radius01) / reference
		if ratio < position.low || ratio > position.high {
			t.Errorf("at %.2f R the pulse is %.3f of the one at 0.31 R, measured %.2f to %.2f",
				position.radius01, ratio, position.low, position.high)
		}
	}

	if at(1) != at(0.95) {
		t.Error("the factor is extrapolated past the last measured radius")
	}
}

// TestRecommendedFullStrikeIsWagnersForte checks that mass, speed, rebound and
// impulse can be physical together: a quarter of a 52 g stick at 10 m/s.
func TestRecommendedFullStrikeIsWagnersForte(t *testing.T) {
	t.Parallel()

	config := measuredPulseDrum()
	config.Strike.MalletMassKg = 0.013
	config.Strike.VelocityMPerS = 10
	config.Strike.Restitution01 = 0.8

	report, err := MeasureStrike(config, 1)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("contact %.2f ms, peak %.1f N, impulse %.4f Ns",
		report.Contact.DwellSeconds*1e3, report.Contact.PeakForceN, report.Contact.ImpulseNS)

	if math.Abs(report.Contact.ImpulseNS/wagnerForteImpulseNS-1) > 0.05 {
		t.Errorf("impulse %.4f Ns, measured %.3f", report.Contact.ImpulseNS, wagnerForteImpulseNS)
	}

	if math.Abs(report.Contact.PeakForceN/wagnerFortePeakN-1) > 0.05 {
		t.Errorf("peak %.1f N, measured %.1f", report.Contact.PeakForceN, wagnerFortePeakN)
	}

	if report.CouplingDivergedSteps != 0 {
		t.Errorf("the coupling guard fired %d times", report.CouplingDivergedSteps)
	}
}

func TestRestitutionScalesThePrescribedImpulseOnly(t *testing.T) {
	t.Parallel()

	for _, pulse := range []ContactPulse{ContactPulseHalfSine, ContactPulseMeasured} {
		config := halfSineDrum()
		config.Strike.Contact.Pulse = pulse
		_, dead := peakAndSum(prescribedForce(config, 0.6))

		config.Strike.Restitution01 = 0.8
		_, live := peakAndSum(prescribedForce(config, 0.6))

		if math.Abs(live/dead-1.8) > 1e-12 {
			t.Errorf("pulse %q: a rebound of 0.8 scales the impulse by %v, want 1.8",
				pulse, live/dead)
		}
	}

	// The Hertzian stick finds its own rebound.
	config := hertzianDrum()
	config.Strike.Restitution01 = 0
	config.Strike.Contact.Pulse = ContactPulseHalfSine
	plain, _ := contactForceSequence(t, config, 1)
	config.Strike.Restitution01 = 0.8
	config.Strike.Contact.Pulse = ContactPulseMeasured
	set, _ := contactForceSequence(t, config, 1)

	for index := range plain {
		if plain[index] != set[index] {
			t.Fatalf("sample %d: the prescribed-pulse fields moved the Hertzian force", index)
		}
	}
}

// TestMeasuredPulseKeepsTheHardnessRange: HARD is a musical range, not a measured
// one, and it spans the same 1.62 to 0.81 as under the half-sine. Its hard end lands
// on the most concentrated strokes in the literature, 438 to 522 per second in
// Dahl & Altenmueller 2008, Table 1.
func TestMeasuredPulseKeepsTheHardnessRange(t *testing.T) {
	t.Parallel()

	const sharpestPerSecond, bluntestPerSecond = 522.0, 438.0

	config := measuredPulseDrum()
	concentration := func(hardness01 float64) float64 {
		config.Strike.Hardness01 = hardness01
		peak, sum := peakAndSum(prescribedForce(config, 1))

		return peak / sum * config.SampleRateHz
	}

	if got := concentration(1); got < bluntestPerSecond || got > sharpestPerSecond {
		t.Errorf("HARD 1 concentrates the force to %.0f per second, measured %.0f to %.0f",
			got, bluntestPerSecond, sharpestPerSecond)
	}

	if ratio := concentration(1) / concentration(0); math.Abs(ratio-2) > 0.02 {
		t.Errorf("HARD spans a factor of %.3f, want 2", ratio)
	}
}

// TestMeasuredPulseLeavesNoZeroOnTheSecondMode is the audible point of the change.
// The half-sine's zero at 1.5/tau crosses the (1,1) mode at velocity 0.69.
func TestMeasuredPulseLeavesNoZeroOnTheSecondMode(t *testing.T) {
	t.Parallel()

	worst := func(config PhysicalDrum) float64 {
		modes, err := generateHeadModes(config, config.Batter)
		if err != nil {
			t.Fatal(err)
		}

		var secondHz float64

		for _, mode := range modes {
			if mode.AzimuthalOrder == 1 && mode.RadialOrder == 1 {
				secondHz = mode.FrequencyHz
			}
		}

		lowest := 0.0
		for velocity01 := 0.2; velocity01 <= 1.0001; velocity01 += 0.01 {
			lowest = min(lowest, levelReImpulseDB(
				prescribedForce(config, velocity01), config.SampleRateHz, secondHz,
			))
		}

		return lowest
	}

	halfSine, measured := worst(halfSineDrum()), worst(measuredPulseDrum())
	t.Logf("worst (1,1) drive over velocity 0.2 to 1: half-sine %.1f dB, measured %.1f dB",
		halfSine, measured)

	if halfSine > -40 {
		t.Errorf("the half-sine's zero no longer crosses the (1,1): %.1f dB", halfSine)
	}

	if measured < -20 {
		t.Errorf("the measured pulse drives the (1,1) at %.1f dB, want above -20", measured)
	}
}

// TestPulseTransformMatchesThePulseThatIsPlayed keeps the pump ranking of the mode
// coupling on the force the head really receives.
func TestPulseTransformMatchesThePulseThatIsPlayed(t *testing.T) {
	t.Parallel()

	for _, pulse := range []ContactPulse{ContactPulseHalfSine, ContactPulseMeasured} {
		config := DefaultPhysicalDrum()
		config.SampleRateHz = 192_000
		config.Strike.Contact.Pulse = pulse
		law := newContactPulse(config)
		force := prescribedForce(config, 1)

		for _, frequencyHz := range []float64{50, 150, 239, 400, 700, 1500} {
			played := math.Pow(10, levelReImpulseDB(force, config.SampleRateHz, frequencyHz)/20)
			got := math.Abs(law.fullStrikeTransform(2 * math.Pi * frequencyHz))

			if math.Abs(got-played) > 2e-3 {
				t.Errorf("pulse %q at %.0f Hz: transform %.4f, played %.4f",
					pulse, frequencyHz, got, played)
			}
		}
	}
}

func TestMeasuredPulseIsExactAndAllocationFree(t *testing.T) {
	config := measuredPulseDrum()
	config.Strike.Hardness01 = 0

	model, err := NewDoubleHead(config)
	if err != nil {
		t.Fatal(err)
	}

	allocations := testing.AllocsPerRun(20, func() {
		for _, velocity01 := range []float64{0, 1e-6, 0.04, 1} {
			if triggerErr := model.Trigger(velocity01); triggerErr != nil {
				panic(triggerErr)
			}

			model.Tick()
		}
	})
	if allocations != 0 {
		t.Errorf("a strike allocated %v times", allocations)
	}

	for _, velocity01 := range []float64{0.04, 0.5, 1} {
		force := prescribedForce(config, velocity01)
		_, sum := peakAndSum(force)
		want := config.Strike.MalletMassKg * config.Strike.VelocityMPerS * velocity01 *
			config.SampleRateHz

		if math.Abs(sum/want-1) > 1e-12 {
			t.Errorf("velocity %v: impulse off by %v", velocity01, sum/want-1)
		}

		for index, sample := range force {
			if sample <= 0 {
				t.Fatalf("velocity %v sample %d pulls the head: %v", velocity01, index, sample)
			}
		}
	}
}

func TestStrikePulseFieldsAreValidated(t *testing.T) {
	t.Parallel()

	for name, spoil := range map[string]func(*Strike){
		"unknown pulse":        func(s *Strike) { s.Contact.Pulse = "square" },
		"negative restitution": func(s *Strike) { s.Restitution01 = -0.1 },
		"restitution above 1":  func(s *Strike) { s.Restitution01 = 1.1 },
		"NaN restitution":      func(s *Strike) { s.Restitution01 = math.NaN() },
	} {
		config := DefaultPhysicalDrum()
		spoil(&config.Strike)

		if err := config.Validate(); !errors.Is(err, ErrInvalidConfig) {
			t.Errorf("%s: error = %v, want ErrInvalidConfig", name, err)
		}
	}
}

// TestMeasuredFullStrikeEnergyOnlyFalls: once the force has ended nothing feeds the
// drum, at the largest impulse this file recommends and with every nonlinearity on.
func TestMeasuredFullStrikeEnergyOnlyFalls(t *testing.T) {
	t.Parallel()

	config := measuredPulseDrum()
	config.Strike.MalletMassKg = 0.013
	config.Strike.Restitution01 = 0.8

	model, err := NewDoubleHead(config)
	if err != nil {
		t.Fatal(err)
	}

	if err := model.Trigger(1); err != nil {
		t.Fatal(err)
	}

	var previousJ float64
	for range model.PulseSamples() {
		previousJ = model.Tick().TotalMechanicalEnergyJ
	}

	startJ := previousJ

	for index := range int(config.SampleRateHz / 5) {
		energyJ := model.Tick().TotalMechanicalEnergyJ
		if energyJ > previousJ+1e-12*startJ {
			t.Fatalf("sample %d after the contact: energy rose from %v to %v J",
				index, previousJ, energyJ)
		}

		previousJ = energyJ
	}

	if previousJ >= startJ/2 {
		t.Errorf("only %v of %v J decayed in 0.2 s", startJ-previousJ, startJ)
	}
}
