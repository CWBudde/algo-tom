package physical

import (
	"errors"
	"math"
	"testing"
)

// The prescribed contact plays a pulse it computed at trigger time and used to
// report no metrics at all, so everything that displayed a strike of the shipped
// drum displayed zeros.
func TestMeasureStrikeReportsThePrescribedContact(t *testing.T) {
	t.Parallel()

	config := DefaultPhysicalDrum()

	report, err := MeasureStrike(config, 1)
	if err != nil {
		t.Fatal(err)
	}

	// The pulse is normalised to the stick's own momentum.
	wantNS := config.Strike.MalletMassKg * config.Strike.VelocityMPerS
	if math.Abs(report.Contact.ImpulseNS/wantNS-1) > 1e-9 {
		t.Errorf("impulse = %v N·s, want %v", report.Contact.ImpulseNS, wantNS)
	}

	wantSeconds := float64(report.PulseSamples) / config.SampleRateHz
	if math.Abs(report.Contact.DwellSeconds-wantSeconds) > 1e-12 ||
		report.Contact.FirstLobeSeconds != report.Contact.DwellSeconds {
		t.Errorf(
			"first lobe %v s and dwell %v s, want both %v",
			report.Contact.FirstLobeSeconds, report.Contact.DwellSeconds, wantSeconds,
		)
	}

	if report.Contact.TouchCount != 1 {
		t.Errorf("touch count = %d, want 1", report.Contact.TouchCount)
	}

	// A half sine's peak is pi/2 times its mean.
	wantPeakN := wantNS / wantSeconds * math.Pi / 2
	if math.Abs(report.Contact.PeakForceN/wantPeakN-1) > 0.01 {
		t.Errorf("peak = %v N, want about %v", report.Contact.PeakForceN, wantPeakN)
	}

	if report.CouplingDivergedSteps != 0 {
		t.Errorf("the shipped drum diverged %d times", report.CouplingDivergedSteps)
	}
}

func TestMeasureStrikeReportsTheHertzianContact(t *testing.T) {
	t.Parallel()

	config := DefaultPhysicalDrum()
	config.Strike.Contact.Model = ContactHertzian

	report, err := MeasureStrike(config, 1)
	if err != nil {
		t.Fatal(err)
	}

	if report.Contact.TouchCount < 1 || report.Contact.PeakForceN <= 0 ||
		report.Contact.ImpulseNS <= 0 || report.Contact.DwellSeconds <= 0 {
		t.Errorf("metrics = %#v, want a contact", report.Contact)
	}
}

// TestMeasureStrikeSeesNoGuardFiring runs the drum that tripped the guard before
// the coupling channels had a cap.
func TestMeasureStrikeSeesNoGuardFiring(t *testing.T) {
	t.Parallel()

	report, err := MeasureStrike(hardHitSmallDrumConfig(), 1)
	if err != nil {
		t.Fatal(err)
	}

	if report.CouplingDivergedSteps != 0 {
		t.Errorf("the guard fired %d times on a capped coupling", report.CouplingDivergedSteps)
	}
}

func TestMeasureStrikeRejectsWhatTheEngineRejects(t *testing.T) {
	t.Parallel()

	config := DefaultPhysicalDrum()
	if _, err := MeasureStrike(config, 2); !errors.Is(err, ErrInvalidVelocity) {
		t.Errorf("velocity 2: error = %v, want ErrInvalidVelocity", err)
	}

	config.Batter.RadiusM = 0
	if _, err := MeasureStrike(config, 1); !errors.Is(err, ErrInvalidConfig) {
		t.Errorf("zero radius: error = %v, want ErrInvalidConfig", err)
	}

	// A strike that never lands has nothing to measure.
	report, err := MeasureStrike(DefaultPhysicalDrum(), 0)
	if err != nil {
		t.Fatal(err)
	}

	if report.Contact != (ContactMetrics{}) {
		t.Errorf("velocity 0 reported %#v", report.Contact)
	}
}

// TestAFullStrikeCarriesAMeasuredImpulse holds the default to the seven strokes of
// Dahl & Altenmueller 2008, Table 1 (objective-validation Result 24).
func TestAFullStrikeCarriesAMeasuredImpulse(t *testing.T) {
	t.Parallel()

	const softestNS, hardestNS = 0.114, 0.172

	report, err := MeasureStrike(DefaultPhysicalDrum(), 1)
	if err != nil {
		t.Fatal(err)
	}

	if got := report.Contact.ImpulseNS; got < softestNS || got > hardestNS {
		t.Errorf("impulse = %.3f Ns, want %.3f to %.3f", got, softestNS, hardestNS)
	}
}

// A Hertzian stick cannot give more than it has, so the balance is checked there. A
// prescribed force can, which is why the report carries both numbers.
func TestMeasureStrikeReportsWhatTheHeadTook(t *testing.T) {
	t.Parallel()

	config := DefaultPhysicalDrum()
	config.Strike.MalletMassKg = 0.015
	config.Strike.VelocityMPerS = 10
	config.Strike.Contact.Model = ContactHertzian

	report, err := MeasureStrike(config, 0.5)
	if err != nil {
		t.Fatal(err)
	}

	// Half of 15 g at 5 m/s squared.
	if math.Abs(report.StickEnergyJ-0.1875) > 1e-12 {
		t.Errorf("stick energy = %v J, want 0.1875", report.StickEnergyJ)
	}

	if report.HeadPeakEnergyJ <= 0 || report.HeadPeakEnergyJ > report.StickEnergyJ {
		t.Errorf("the head took %.4f J of %.4f", report.HeadPeakEnergyJ, report.StickEnergyJ)
	}
}
