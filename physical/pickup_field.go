package physical

import "math"

const (
	// farFieldRadii is the distance, in head radii, past which the far-field
	// closed form replaces the integral. What it leaves out there is of the order
	// of k*a²/(2d), under a tenth of a radian across the retained band.
	farFieldRadii = 30

	// evanescentReach sets how far into the evanescent spectrum the integral
	// runs: until exp(-y*d) has fallen by exp(-evanescentReach) past the mode's
	// own wavenumber, where the spectrum itself has also died away as a power.
	evanescentReach = 4

	// panelPhaseRad is the most phase the integrand may turn through in one
	// quadrature panel. Six points a panel keep the whole integral within 0.1 %.
	panelPhaseRad = 2 * math.Pi
)

// Six-point Gauss-Legendre on [0, 1].
var (
	gaussNodes = [6]float64{
		0.033765242898423986, 0.16939530676686775, 0.3806904069584015,
		0.6193095930415985, 0.8306046932331322, 0.966234757101576,
	}
	gaussWeights = [6]float64{
		0.08566224618958517, 0.18038078652406930, 0.23395696728634552,
		0.23395696728634552, 0.18038078652406930, 0.08566224618958517,
	}
)

// rayleighPickupM2 is what a pressure microphone at (pickupRadiusM, distanceM)
// hears of one mode, at any distance: the Rayleigh integral over the head, in the
// wavenumber form that needs one dimension instead of two (King's integral),
//
//	W = a * integral_0^inf G(q*a) * J_m(q*r) * exp(-g*d)/g * q dq,
//	g = sqrt(q² - k²),
//
// where G is radiatingMomentM2, already the closed-form spectrum of the mode, and
// k is the air wavenumber. Pressure is rho*W/(2*pi*a) times modal acceleration,
// which is the normalization the far-field term has always had.
//
// Both terms of the older sum are limits of this one expression, and neither has
// a free scale in it. Far away only q < k survives and W tends to G/(d/a). Close
// up the peak of G at q = z/a dominates and W tends to
//
//	2*pi*a² * exp(-z*d/a) * J_m(z*r/a) / z,
//
// which is the pressure rho*w²*|w|/k_z of a structural wave slower than sound
// (Williams, Fourier Acoustics, 1999, ch. 2). The older near-field term lacks the
// 1/z, so its fitted scale of 1 is 7.6 dB too strong at (0,1) and 20 dB at (6,1).
//
// The two limits cannot simply be added, however. Between them lies the field of
// the rim, which the sum counts wrongly wherever its terms nearly cancel: at the
// 0.32 radius the product uses, it puts the (1,2) mode 14 dB low. The integral
// stays within about 3 dB of a boundary-element solution at every position tested,
// see TestRayleighPickupMatchesBoundaryElements. What remains is the baffle this
// integral assumes and a drum does not have.
//
// Pressure has a phase and a modal weight has none. The magnitude is kept, since
// partials are heard separately, and the sign is taken after removing the travel
// time over the microphone's height, which every mode shares.
func rayleighPickupM2(
	azimuthalOrder int,
	besselZero, boundarySlope, radiusM, airWavenumberPerM,
	pickupRadiusM, distanceM float64,
) float64 {
	// Exactly zero rather than an integral of zeros: a mode with nodal diameters
	// is silent on the axis.
	if azimuthalOrder > 0 && pickupRadiusM == 0 {
		return 0
	}

	rangeM := math.Hypot(pickupRadiusM, distanceM)
	if distanceM >= farFieldRadii*radiusM {
		return radiusM / rangeM * radiatingMomentM2(
			azimuthalOrder, besselZero, boundarySlope, radiusM,
			airWavenumberPerM*radiusM*pickupRadiusM/rangeM,
		)
	}

	spectrum := func(wavenumberPerM float64) float64 {
		return radiatingMomentM2(
			azimuthalOrder, besselZero, boundarySlope, radiusM,
			wavenumberPerM*radiusM,
		) * math.Jn(azimuthalOrder, wavenumberPerM*pickupRadiusM)
	}

	inPhase, quadrature := 0.0, 0.0

	// Propagating part, q < k, with g = i*k*mu. Substituting mu removes the
	// singularity at q = k.
	panels := math.Ceil(airWavenumberPerM * (radiusM + pickupRadiusM + distanceM) / panelPhaseRad)
	for panel := range int(panels) {
		for node, offset := range gaussNodes {
			mu := (float64(panel) + offset) / panels
			value := gaussWeights[node] / panels * airWavenumberPerM *
				spectrum(airWavenumberPerM*math.Sqrt(1-mu*mu))
			sin, cos := math.Sincos(airWavenumberPerM * distanceM * mu)
			inPhase -= value * sin
			quadrature -= value * cos
		}
	}

	// Evanescent part, q > k, with g = y. The upper end covers the mode's own
	// wavenumber unless the distance has already removed it.
	reachPerM := min(
		besselZero/radiusM+evanescentReach/distanceM,
		5*evanescentReach/distanceM,
	)
	panels = math.Ceil(reachPerM * (radiusM + pickupRadiusM) / panelPhaseRad)

	for panel := range int(panels) {
		for node, offset := range gaussNodes {
			decayPerM := (float64(panel) + offset) / panels * reachPerM
			inPhase += gaussWeights[node] / panels * reachPerM *
				spectrum(math.Hypot(airWavenumberPerM, decayPerM)) *
				math.Exp(-decayPerM*distanceM)
		}
	}

	sin, cos := math.Sincos(airWavenumberPerM * distanceM)

	return math.Copysign(
		radiusM*math.Hypot(inPhase, quadrature),
		inPhase*cos-quadrature*sin,
	)
}
