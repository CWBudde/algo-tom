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

	for name, config := range map[string]PhysicalDrum{
		"default": DefaultPhysicalDrum(),
		"v0.2.0":  earlierDrum(),
	} {
		report, err := MeasureStrike(config, 1)
		if err != nil {
			t.Fatal(err)
		}

		// The stick arrives with m*v and leaves with a part of it.
		wantNS := config.Strike.MalletMassKg * config.Strike.VelocityMPerS *
			(1 + config.Strike.Restitution01)
		if math.Abs(report.Contact.ImpulseNS/wantNS-1) > 1e-9 {
			t.Errorf("%s: impulse = %v N·s, want %v", name, report.Contact.ImpulseNS, wantNS)
		}

		wantSeconds := float64(report.PulseSamples) / config.SampleRateHz
		if math.Abs(report.Contact.DwellSeconds-wantSeconds) > 1e-12 ||
			report.Contact.FirstLobeSeconds != report.Contact.DwellSeconds {
			t.Errorf(
				"%s: first lobe %v s and dwell %v s, want both %v",
				name, report.Contact.FirstLobeSeconds, report.Contact.DwellSeconds, wantSeconds,
			)
		}

		if report.Contact.TouchCount != 1 {
			t.Errorf("%s: touch count = %d, want 1", name, report.Contact.TouchCount)
		}

		// A half sine's peak is pi/2 times its mean. The measured pulse's peak is
		// checked against Wagner's in TestTheFullStrikeIsWagnersForte.
		wantPeakN := wantNS / wantSeconds * math.Pi / 2
		if config.Strike.Contact.Pulse == ContactPulseHalfSine &&
			math.Abs(report.Contact.PeakForceN/wantPeakN-1) > 0.01 {
			t.Errorf("%s: peak = %v N, want about %v", name, report.Contact.PeakForceN, wantPeakN)
		}

		if report.CouplingDivergedSteps != 0 {
			t.Errorf("%s: diverged %d times", name, report.CouplingDivergedSteps)
		}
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

// TestDynamicLevelsCarryMeasuredImpulses holds two points of the velocity range to
// measured strokes. The seven of Dahl & Altenmueller 2008, Table 1, carry 0.114 to
// 0.172 Ns. They were taken for full strikes (objective-validation Result 24), but
// Dahl's slides call them mezzo-forte. Wagner 2006 has a forte at 0.228 Ns.
func TestDynamicLevelsCarryMeasuredImpulses(t *testing.T) {
	t.Parallel()

	for _, level := range []struct {
		name                 string
		velocity01, low, top float64
	}{
		{"mezzo-forte", 0.6, 0.114, 0.172},
		{"forte", 1, 0.95 * wagnerForteImpulseNS, 1.05 * wagnerForteImpulseNS},
	} {
		report, err := MeasureStrike(DefaultPhysicalDrum(), level.velocity01)
		if err != nil {
			t.Fatal(err)
		}

		if got := report.Contact.ImpulseNS; got < level.low || got > level.top {
			t.Errorf("%s: impulse = %.3f Ns, want %.3f to %.3f", level.name, got, level.low, level.top)
		}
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
