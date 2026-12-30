package main

import (
	"errors"
	"fmt"
	"math"

	"github.com/cwbudde/algo-tom/physical"
)

// The measurements and constants of objective-validation Result 24.
const (
	besselZero01 = 2.404825557695773
	poissonPET   = 0.38
	densityPET   = 1390 // kg/m3

	rototomRadiusM  = 0.1778
	rototomStrikeM  = rototomRadiusM - 0.125 // 12.5 cm from the rim
	rototomDensity  = 0.35                   // kg/m2, the shipped batter head's
	fastestSpeed    = 20                     // m/s, the end of the validated range
	forceTolerance  = 1e-3
	impulseWithin   = 0.25
	impulsesToMatch = 5
)

// measuredStroke is one row of Table 1 in Dahl & Altenmueller 2008.
type measuredStroke struct{ milliseconds, newtons, newtonSeconds float64 }

var (
	measuredStrokes = []measuredStroke{
		{5.53, 56.13, 0.1207},
		{5.12, 55.58, 0.1190},
		{5.17, 89.76, 0.1719},
		{5.53, 50.03, 0.1143},
		{5.65, 81.17, 0.1678},
		{5.60, 67.90, 0.1415},
		{5.51, 75.20, 0.1542},
	}

	// dwellAt is Fig. 4 of Dahl, Grossbach & Altenmueller 2011, read by eye.
	dwellAt = []struct{ newtons, milliseconds float64 }{{5, 6.9}, {20, 6.4}, {45, 5.8}, {68, 5.4}}

	rototomHz   = []float64{100, 150, 200}
	stickMasses = []float64{0.005, 0.010, 0.015, 0.020}

	errTooSlow = errors.New("the fastest strike the model accepts is too soft")
)

// filmCoefficient is Berger's tension per unit of strain measure for a clamped
// film, in N/m3.
func filmCoefficient(youngPa, thicknessM, radiusM float64) float64 {
	return youngPa * thicknessM / (2 * (1 - poissonPET*poissonPET) * math.Pi * radiusM * radiusM)
}

// film is a head that moves in its lowest mode only.
type film struct{ radiusM, densityKgPerM2, coefficientNPerM3 float64 }

func (head film) tensionAt(hz float64) float64 {
	speed := 2 * math.Pi * hz * head.radiusM / besselZero01

	return head.densityKgPerM2 * speed * speed
}

// strainOf is the integral of the squared slope over the lowest mode with this
// deflection at its centre. The radius cancels.
func strainOf(deflectionM float64) float64 {
	shape := besselZero01 * math.J1(besselZero01) * deflectionM

	return math.Pi * shape * shape
}

// riseAt is the relative frequency rise while the centre swings to deflectionM.
// A mode whose stiffness grows with the square of its displacement sees three
// quarters of the growth at the peak.
func (head film) riseAt(hz, deflectionM float64) float64 {
	growth := head.coefficientNPerM3 * strainOf(deflectionM) / head.tensionAt(hz)

	return math.Sqrt(1+0.75*growth) - 1
}

// rototom is the single-headed drum of both Dahl papers, struck by an integrated
// stick rather than the prescribed pulse.
func rototom(tuningHz, massKg float64) physical.PhysicalDrum {
	drum := physical.DefaultPhysicalDrum()
	head := film{radiusM: rototomRadiusM, densityKgPerM2: rototomDensity}

	drum.Resonant.Enabled = false
	drum.Cavity.Enabled = false
	drum.Batter.RadiusM = rototomRadiusM
	drum.Resonant.RadiusM = rototomRadiusM
	drum.Batter.SurfaceDensityKgPerM2 = rototomDensity
	drum.Nonlinearity.BatterTensionCoefficientNPerM3 *= (0.1524 / rototomRadiusM) * (0.1524 / rototomRadiusM)
	drum.Strike.Radius01 = rototomStrikeM / rototomRadiusM
	drum.Strike.MalletMassKg = massKg
	drum.Strike.Contact.Model = physical.ContactHertzian
	physical.RetuneTension(&drum.Batter, head.tensionAt(tuningHz))

	return drum
}

// speedForForce finds how fast the stick must be for this peak force.
func speedForForce(drum physical.PhysicalDrum, newtons float64) (float64, physical.ContactMetrics, error) {
	strike := func(speed float64) (physical.ContactMetrics, error) {
		drum.Strike.VelocityMPerS = speed

		report, err := physical.MeasureStrike(drum, 1)

		return report.Contact, err
	}

	low, high := 0.0, float64(fastestSpeed)

	contact, err := strike(high)
	if err != nil {
		return 0, contact, err
	}

	if contact.PeakForceN < newtons {
		return 0, contact, fmt.Errorf("%w: %.0f N of %.0f", errTooSlow, contact.PeakForceN, newtons)
	}

	for range 40 {
		middle := (low + high) / 2

		if contact, err = strike(middle); err != nil {
			return 0, contact, err
		}

		if math.Abs(contact.PeakForceN-newtons) < forceTolerance*newtons {
			return middle, contact, nil
		}

		if contact.PeakForceN < newtons {
			low = middle
		} else {
			high = middle
		}
	}

	return (low + high) / 2, contact, nil
}
