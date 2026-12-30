package main

import (
	"math"
	"testing"

	"github.com/cwbudde/algo-tom/physical"
)

// TestFilmCoefficientFallsWithArea holds the formula to a value worked by hand
// and to the ratio of an 8 inch head to a 12 inch one.
func TestFilmCoefficientFallsWithArea(t *testing.T) {
	// 4.5e9 * 0.25e-3 / (2 * (1 - 0.38^2) * pi * 0.1524^2)
	if got := filmCoefficient(4.5e9, 0.25e-3, 0.1524); math.Abs(got-9.009e6) > 0.01e6 {
		t.Errorf("12 inch head = %.4g N/m3, want 9.009e6", got)
	}

	ratio := filmCoefficient(4.5e9, 0.25e-3, 0.1016) / filmCoefficient(4.5e9, 0.25e-3, 0.1524)
	if math.Abs(ratio-2.25) > 1e-9 {
		t.Errorf("8 inch over 12 inch = %.4f, want 2.25", ratio)
	}
}

// TestRiseMatchesTheModel compares the closed form for one mode with the energy
// the model's own potential implies: the shift of a cubic oscillator is three
// quarters of the relative tension rise at the peak, halved for the root.
func TestRiseMatchesTheModel(t *testing.T) {
	head := film{radiusM: 0.41, densityKgPerM2: 0.35, coefficientNPerM3: 1e6}

	const (
		hz         = 50.0
		deflection = 0.001
	)

	// Integrate q" = -w0^2 (1 + b q^2) q over one period from rest at the peak.
	tension := head.tensionAt(hz)
	peakRise := head.coefficientNPerM3 * strainOf(deflection) / tension
	omega := 2 * math.Pi * hz
	position, speed, seconds := 1.0, 0.0, 0.0

	const step = 1e-7

	for position > 0 {
		speed -= omega * omega * (1 + peakRise*position*position) * position * step
		position += speed * step
		seconds += step
	}

	want := 1/(4*seconds)/hz - 1
	if got := head.riseAt(hz, deflection); math.Abs(got-want) > 0.02*want {
		t.Errorf("rise = %.5f, want %.5f", got, want)
	}
}

func TestSpeedForForceFindsThatForce(t *testing.T) {
	drum := rototom(150, 0.015)

	speed, contact, err := speedForForce(drum, 50)
	if err != nil {
		t.Fatal(err)
	}

	if math.Abs(contact.PeakForceN-50) > 0.5 {
		t.Errorf("peak force = %.2f N at %.2f m/s, want 50", contact.PeakForceN, speed)
	}

	if ceiling := 2 * 0.015 * speed; contact.ImpulseNS <= 0 || contact.ImpulseNS > ceiling {
		t.Errorf("impulse = %.4f Ns, want within a full rebound's %.4f", contact.ImpulseNS, ceiling)
	}
}

// TestThePrescribedStrikeCarriesMassTimesSpeed pins the number Result 24 starts
// from, at the 3 m/s that shipped then.
func TestThePrescribedStrikeCarriesMassTimesSpeed(t *testing.T) {
	drum := physical.DefaultPhysicalDrum()
	drum.Strike.VelocityMPerS = 3

	report, err := physical.MeasureStrike(drum, 1)
	if err != nil {
		t.Fatal(err)
	}

	if math.Abs(report.Contact.ImpulseNS-0.045) > 1e-4 {
		t.Errorf("impulse = %.5f Ns, want 0.045", report.Contact.ImpulseNS)
	}
}
