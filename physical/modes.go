package physical

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"sync"
)

const (
	maxModeOrder = 28
	rootScanStep = math.Pi / 4
)

var ErrInvalidModeIndex = errors.New("invalid circular mode index")

// Orientation distinguishes the two degenerate members of an azimuthal mode.
type Orientation uint8

const (
	OrientationCosine Orientation = iota
	OrientationSine
)

func (o Orientation) String() string {
	if o == OrientationSine {
		return "sin"
	}

	return "cos"
}

// MarshalJSON writes the orientation as "cos" or "sin" rather than as the
// underlying 0 or 1.
//
// It follows analysis.ModeMetric, which has always rendered this field through
// String() into the committed reference fixture. Two spellings of one enum
// across two JSON surfaces would be a trap for anything reading both, and the
// numeric one carries no meaning to a reader.
func (o Orientation) MarshalJSON() ([]byte, error) {
	return []byte(`"` + o.String() + `"`), nil
}

// UnmarshalJSON accepts what MarshalJSON writes, and the bare number as well,
// so that anything written before this method existed still reads.
func (o *Orientation) UnmarshalJSON(data []byte) error {
	switch string(data) {
	case `"sin"`, "1":
		*o = OrientationSine
	case `"cos"`, "0":
		*o = OrientationCosine
	default:
		return fmt.Errorf("%w: orientation %s", ErrInvalidModeIndex, data)
	}

	return nil
}

type eigenmode struct {
	azimuthalOrder int
	radialOrder    int
	besselZero     float64
	wavenumber     float64
	angularFreq    float64
	// pickupFieldM2 is rayleighPickupM2, shared by both orientations of the mode.
	// Zero unless the configuration selects PickupRayleigh.
	pickupFieldM2 float64
}

// BesselZero returns the radialIndex-th positive zero of J_order.
func BesselZero(order, radialIndex int) (float64, error) {
	if order < 0 || order > maxModeOrder ||
		radialIndex < 1 || radialIndex > maxModeOrder {
		return 0, fmt.Errorf("%w: order=%d radial=%d", ErrInvalidModeIndex, order, radialIndex)
	}

	return besselZeros(order, radialIndex)[radialIndex-1], nil
}

// GenerateModes constructs a frequency-ordered modal basis for the batter
// head, truncated by both the quality budget and the anti-alias frequency.
func GenerateModes(config PhysicalDrum) ([]Mode, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}

	return generateHeadModes(config, config.Batter)
}

// GenerateDrumModes constructs the modal basis of the whole instrument: the
// batter head, and the resonant head when it is enabled, in the same order
// NewDoubleHead assembles them.
//
// GenerateModes returns the batter head alone, which is what the single-head
// reference model wants and what most of the calibration tests measure. Offline
// tools that reason about the spectrum a listener hears want this instead: on a
// double-headed tom the resonant head carries half the partials, and reading
// only the batter's bank silently makes R.TUNE look like a parameter that
// changes nothing.
func GenerateDrumModes(config PhysicalDrum) ([]Mode, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}

	modes, err := generateHeadModes(config, config.Batter)
	if err != nil {
		return nil, fmt.Errorf("batter modes: %w", err)
	}

	if !config.Resonant.Enabled {
		return modes, nil
	}

	resonant, err := generateHeadModes(config, config.Resonant)
	if err != nil {
		return nil, fmt.Errorf("resonant modes: %w", err)
	}

	return append(modes, resonant...), nil
}

func generateHeadModes(config PhysicalDrum, head Head) ([]Mode, error) {
	air, err := newHeadAirLoad(config, head)
	if err != nil {
		return nil, err
	}

	frequencyLimit := head.FrequencyLimitFraction * config.SampleRateHz
	candidates := make([]eigenmode, 0, maxModeOrder*maxModeOrder)

	for azimuthalOrder := 0; azimuthalOrder <= maxModeOrder; azimuthalOrder++ {
		zeros := besselZeros(azimuthalOrder, maxModeOrder)
		for radialOffset, zero := range zeros {
			wavenumber := zero / head.RadiusM

			angularFreq := naturalAngularFrequency(head, wavenumber)

			highestAngularFreq := angularFreq
			if azimuthalOrder > 0 {
				highestAngularFreq *= 1 + head.TensionAsymmetry.SplitRatio/2
			}

			if highestAngularFreq/(2*math.Pi) > frequencyLimit {
				break
			}

			candidates = append(candidates, eigenmode{
				azimuthalOrder: azimuthalOrder,
				radialOrder:    radialOffset + 1,
				besselZero:     zero,
				wavenumber:     wavenumber,
				angularFreq:    angularFreq,
			})
		}
	}

	sort.Slice(candidates, func(first, second int) bool {
		left := candidates[first]

		right := candidates[second]
		if left.angularFreq != right.angularFreq {
			return left.angularFreq < right.angularFreq
		}

		if left.azimuthalOrder != right.azimuthalOrder {
			return left.azimuthalOrder < right.azimuthalOrder
		}

		return left.radialOrder < right.radialOrder
	})

	limit := config.Quality.ModeLimit()
	modes := make([]Mode, 0, limit)

	for _, candidate := range candidates {
		orientations := [...]Orientation{OrientationCosine, OrientationSine}

		orientationCount := len(orientations)
		if candidate.azimuthalOrder == 0 {
			orientationCount = 1
		}

		if len(modes)+orientationCount > limit {
			continue
		}

		if config.Pickup.Model == PickupRayleigh {
			// At the frequency the mode sounds at, with the air it carries.
			loaded := candidate.angularFreq / math.Sqrt(1+air.massRatio(
				candidate.azimuthalOrder, candidate.radialOrder, candidate.besselZero,
			))
			candidate.pickupFieldM2 = rayleighPickupM2(
				candidate.azimuthalOrder,
				candidate.besselZero,
				math.Jn(candidate.azimuthalOrder+1, candidate.besselZero),
				head.RadiusM,
				loaded/config.Cavity.SoundSpeedMPerS,
				config.Pickup.Radius01*head.RadiusM,
				config.Pickup.DistanceM,
			)
		}

		for _, orientation := range orientations[:orientationCount] {
			mode, err := buildMode(config, head, air, candidate, orientation)
			if err != nil {
				return nil, err
			}

			modes = append(modes, mode)
		}

		if len(modes) == limit {
			break
		}
	}

	if len(modes) == 0 {
		return nil, fmt.Errorf("%w: no modes below frequency limit", ErrInvalidConfig)
	}

	// A large allowed split can move one member across a nearby mode. Preserve
	// the API's frequency-order guarantee; stable sorting keeps ideal
	// zero-split cosine/sine pairs in their original orientation order.
	sort.SliceStable(modes, func(first, second int) bool {
		return modes[first].FrequencyHz < modes[second].FrequencyHz
	})

	if head.AxisymmetricOnly {
		modes = retainCavityReachable(modes, cavityAzimuthalOrders(config))
		modes = truncateToResonantBudget(modes, config.ResonantModeLimit)
	}

	return modes, nil
}

// truncateToResonantBudget applies the reduced head's own oscillator budget, and
// applies it *after* the reachability filter rather than before it.
//
// Both halves of that are forced. Before the filter it could not mean anything:
// the filter's yield is a small and cavity-dependent fraction of what it is given
// — 6 of 96 with a lumped cavity, 28 of 96 with the shipped one — so a pre-filter
// count would be a budget on candidates rather than on oscillators, and the same
// number would size the bank differently for every cavity. The quantity the
// budget is chosen against, in DefaultResonantModeLimit, is how far up the
// reachable series the bank reaches, which is the number this sees.
//
// And it must be a truncation of the already-selected list, not a second
// selection pass with a smaller budget. retainCavityReachable's note explains why
// the filter runs after selection: a budget-filling loop that skipped unreachable
// candidates would refill their slots from further up the frequency-sorted list
// and produce a different instrument. Re-running the loop against this smaller
// budget would reintroduce exactly that. Truncating instead keeps the retained set
// a frequency-ordered prefix of what the unfiltered selection produced, so no mode
// is ever *substituted* for another; the bank only gets shorter from the top.
//
// Shorter from the top is a real change to the sound, unlike the reachability
// filter above it, which is exact. It is the cheap end of the change, though: the
// discarded modes are the highest and shortest-lived of a bank whose only
// excitation is a cavity basis that stops below them, which is the argument
// DefaultResonantModeLimit measures rather than asserts.
func truncateToResonantBudget(modes []Mode, limit int) []Mode {
	if len(modes) <= limit {
		return modes
	}

	return modes[:limit:limit]
}

// retainCavityReachable drops every mode the enclosed air cannot reach, after
// selection rather than during it.
//
// This is what Head.AxisymmetricOnly does, and the name says what the reduction
// actually rests on. The reduction is exact because a head that is never struck
// can only be driven through the cavity, and the cavity's azimuthal selection
// rule zeroes the coupling coefficient of every head mode whose azimuthal order
// appears in no cavity mode. Those modes therefore stay at zero displacement,
// zero strain and zero energy for all time.
//
// With a one-state cavity the reachable set is {0} and this is literally
// "axisymmetric only", the behaviour the field was named for. With transverse
// cavity modes enabled the set grows to the orders those modes carry, and the
// filter automatically widens to match — the field is overridden rather than
// obeyed literally, because obeying it literally would now drop modes that can
// move. The alternative, rejecting the combination, would force the resonant head
// onto the full 96-slot bank to gain a couple of dozen modes that can move and
// seventy that provably cannot; that is not a correctness improvement, it is a
// doubling of the audio budget spent on exact zeros.
//
// The selection loop above fills a slot budget, so skipping these candidates
// inside it would free their slots and the loop would keep walking up the
// frequency-sorted list admitting higher-order reachable modes instead — modes
// with non-zero coupling, which drive the cavity. That is a different instrument,
// not a cheaper one. Filtering afterwards reproduces exactly the subset the
// unfiltered selection would have produced, at any budget.
func retainCavityReachable(modes []Mode, orders map[int]struct{}) []Mode {
	retained := modes[:0]
	for _, mode := range modes {
		if _, reachable := orders[mode.AzimuthalOrder]; reachable {
			retained = append(retained, mode)
		}
	}

	return retained
}

// NaturalFrequencyHz evaluates the membrane/plate dispersion relation.
func NaturalFrequencyHz(head Head, besselZero float64) float64 {
	wavenumber := besselZero / head.RadiusM

	return naturalAngularFrequency(head, wavenumber) / (2 * math.Pi)
}

// naturalAngularFrequency evaluates ω² = (T/σ)k² + (D/σ)k⁴.
//
// The wavenumbers come from J_m(kR) = 0 and the shapes used everywhere downstream
// (modeShape, modalMass, sweptArea, radiatingMomentM2) are the J_m of that
// condition. A film with bending stiffness needs two edge conditions rather than
// one, and its eigenfunctions are J_m/I_m combinations with an edge layer of width
// sqrt(D/T), 1-5 mm. For the frequencies that costs almost nothing, whatever the
// size of D k²/T: against the exact tensioned plate the formula is within 1 cent for a
// hinged edge, and for a clamped one every mode is higher by the same factor
// 1 + sqrt(D/T)/R, which is a change of tension by another name. Checked for
// D = 0.0025 and 0.007 N·m from 300 to 2000 N/m, up to the (12,2), where D k²/T
// reaches 43 % on the slackest head. What is neglected is the shape in the edge layer.
//
// The size of D does matter. At 0.001 N·m the highest retained mode of the default
// is 13 cents above the ideal membrane; 10 mil polyester film has 0.006-0.008 and
// puts it at 86.
func naturalAngularFrequency(head Head, wavenumber float64) float64 {
	wavenumberSquared := wavenumber * wavenumber
	angularFreqSquared := head.TensionNPerM/head.SurfaceDensityKgPerM2*wavenumberSquared +
		head.BendingStiffnessNM/head.SurfaceDensityKgPerM2*wavenumberSquared*wavenumberSquared

	return math.Sqrt(angularFreqSquared)
}

func buildMode(
	config PhysicalDrum,
	head Head,
	air *headAirLoad,
	candidate eigenmode,
	orientation Orientation,
) (Mode, error) {
	azimuthalOrder := candidate.azimuthalOrder
	angularFrequency := splitAngularFrequency(
		candidate.angularFreq,
		azimuthalOrder,
		orientation,
		head.TensionAsymmetry.SplitRatio,
	)

	angularIntegral := math.Pi
	if azimuthalOrder == 0 {
		angularIntegral = 2 * math.Pi
	}

	boundarySlope := math.Jn(azimuthalOrder+1, candidate.besselZero)
	modalMass := head.SurfaceDensityKgPerM2 * angularIntegral * head.RadiusM * head.RadiusM *
		boundarySlope * boundarySlope / 2

	// The air a mode carries along adds to its mass and to nothing else, so it
	// lowers the frequency and every acceleration a force produces.
	addedMassRatio := air.massRatio(
		azimuthalOrder, candidate.radialOrder, candidate.besselZero,
	)
	modalMass *= 1 + addedMassRatio
	angularFrequency /= math.Sqrt(1 + addedMassRatio)

	strikeShape := modeShape(
		azimuthalOrder,
		candidate.besselZero,
		orientation,
		config.Strike.Radius01,
		config.Strike.AngleRad-head.TensionAsymmetry.PrincipalAxisAngleRad,
	)
	footprint := circularFootprint(
		candidate.wavenumber * config.Strike.ContactRadiusM,
	)
	pickupShape := modeShape(
		azimuthalOrder,
		candidate.besselZero,
		orientation,
		config.Pickup.Radius01,
		config.Pickup.AngleRad-head.TensionAsymmetry.PrincipalAxisAngleRad,
	)
	radiationAmplitude := modalRadiationAmplitude(
		angularFrequency,
		azimuthalOrder,
		head.RadiusM,
		config.Cavity.SoundSpeedMPerS,
	)
	// The observation direction, and with it how much non-axisymmetric content
	// reaches the microphone, follows from the microphone geometry already in
	// the configuration.
	traceArgument := angularFrequency * head.RadiusM /
		config.Cavity.SoundSpeedMPerS *
		observationPolarSine(config.Pickup, head.RadiusM)
	radiatingMoment := radiatingMomentM2(
		azimuthalOrder,
		candidate.besselZero,
		boundarySlope,
		head.RadiusM,
		traceArgument,
	)
	directivity := azimuthalDirectivity(
		azimuthalOrder,
		orientation,
		config.Pickup.AngleRad-head.TensionAsymmetry.PrincipalAxisAngleRad,
	)

	radiationWeight := 0.0
	if config.Pickup.Model == PickupRayleigh {
		radiationWeight = directivity * candidate.pickupFieldM2
	} else {
		distanceGain := 1 / (1 + config.Pickup.DistanceM/head.RadiusM)
		radiationWeight = radiatingMoment*directivity*distanceGain +
			evanescentNearFieldM2(
				config.Pickup,
				head.RadiusM,
				candidate.besselZero,
				pickupShape,
			)
	}

	// The loss law describes the film. The air a mode drags along stores energy
	// and loses none of it here, so it slows the decay by the same ratio.
	structuralDecay := ModalDecayRatePerSecond(head, candidate.wavenumber) /
		(1 + addedMassRatio)
	radiationDecay := head.RadiationLossPerSecond *
		radiationAmplitude * radiationAmplitude
	radiationDecay += air.decayRate(
		azimuthalOrder, candidate.besselZero, angularFrequency, addedMassRatio,
	)
	decayCorrection := modeDecayCorrection(
		head,
		candidate.azimuthalOrder,
		candidate.radialOrder,
	)

	decayRate := structuralDecay + radiationDecay + decayCorrection
	if decayRate < 0 {
		return Mode{}, fmt.Errorf(
			"%w: mode (%d,%d) decay rate %v is negative",
			ErrInvalidConfig,
			candidate.azimuthalOrder,
			candidate.radialOrder,
			decayRate,
		)
	}

	sweptArea := 0.0
	if azimuthalOrder == 0 {
		sweptArea = 2 * math.Pi * head.RadiusM * head.RadiusM *
			math.J1(candidate.besselZero) / candidate.besselZero
	}

	return Mode{
		AzimuthalOrder:           azimuthalOrder,
		RadialOrder:              candidate.radialOrder,
		Orientation:              orientation,
		BesselZero:               candidate.besselZero,
		WavenumberPerM:           candidate.wavenumber,
		FrequencyHz:              angularFrequency / (2 * math.Pi),
		AngularFrequency:         angularFrequency,
		StructuralDecayPerSecond: structuralDecay,
		RadiationDecayPerSecond:  radiationDecay,
		DecayCorrectionPerSecond: decayCorrection,
		DecayRatePerSecond:       decayRate,
		ModalMassKg:              modalMass,
		AddedMassRatio:           addedMassRatio,
		StrikeAccelerationPerN:   strikeShape * footprint / modalMass,
		PickupShape:              pickupShape,
		RadiationWeight:          radiationWeight,
		RadiatingMomentM2:        radiatingMoment,
		RadiationDirectivity:     directivity,
		SweptAreaM2:              sweptArea,
	}, nil
}

func splitAngularFrequency(
	idealAngularFrequency float64,
	azimuthalOrder int,
	orientation Orientation,
	splitRatio float64,
) float64 {
	if azimuthalOrder == 0 || splitRatio == 0 {
		return idealAngularFrequency
	}

	multiplier := 1 - splitRatio/2
	if orientation == OrientationSine {
		multiplier = 1 + splitRatio/2
	}

	return idealAngularFrequency * multiplier
}

// ModalDecayRatePerSecond evaluates the structural loss law
// d(k) = d0 + d1*k + d2*k². Radiation loss and optional measured residuals
// remain separate in Mode so calibration can distinguish their causes.
//
// The k¹ term carries constant Q. Without it the law cannot express a fixed
// fraction of critical damping at all: d0 alone gives T60 independent of
// frequency and d2 alone gives T60 ∝ 1/f², where the measured membrane
// behaviour is T60 ∝ 1/f.
func ModalDecayRatePerSecond(head Head, wavenumberPerM float64) float64 {
	return head.Loss0PerSecond +
		head.Loss1MPerSecond*wavenumberPerM +
		head.Loss2M2PerSecond*wavenumberPerM*wavenumberPerM
}

// modalRadiationAmplitude is the older, fitted way to apportion radiation loss, and
// against a field solution of the 12-inch default it has the wrong size for m = 0,
// 0.2 /s where one head alone loses 17. AirLoad computes the loss instead; use one or
// the other.
//
// It is a radiation *efficiency*, used only to apportion
// radiation damping across the mode series. It is deliberately not the output
// weight: as an amplitude ratio against modal velocity it already contains one
// factor of ka, so reusing it beside the volume-acceleration observable would
// count that factor twice, and raising it to m+1 stands in for a multipole
// cancellation whose true magnitude is 1/(2^m m!) — off by seven orders at the
// highest retained azimuthal order. radiatingMomentM2 is the output weight.
func modalRadiationAmplitude(
	angularFrequency float64,
	azimuthalOrder int,
	radiusM, soundSpeedMPerS float64,
) float64 {
	ka := angularFrequency * radiusM / soundSpeedMPerS
	base := ka / math.Sqrt(1+ka*ka)

	// Every azimuthal order adds one multipole cancellation. This tends to
	// zero for acoustically small heads and to one as ka grows.
	return math.Pow(base, float64(azimuthalOrder+1))
}

// observationPolarSine is the sine of the microphone's polar angle from the
// head axis, from its projected radius and its distance.
func observationPolarSine(pickup Pickup, radiusM float64) float64 {
	offsetM := pickup.Radius01 * radiusM

	return offsetM / math.Hypot(offsetM, pickup.DistanceM)
}

// radiatingMomentM2 is the exact far-field geometric factor of one circular
// mode: the Rayleigh integral of its shape against the observation direction,
//
//	G = 2*pi*R^2 * z * J_{m+1}(z) * J_m(u) / (z^2 - u^2),
//
// where u = k_air*R*sin(theta) is the acoustic trace wavenumber across the
// head. It is a Lommel integral, and because J_m(z_mn) = 0 by construction it
// collapses to this closed form with no series left over. Two properties carry
// the physics:
//
//   - at u = 0 it is exactly the swept area 2*pi*R^2*J_1(z)/z for m = 0 and
//     exactly zero for m > 0, so an on-axis microphone hears the axisymmetric
//     modes and nothing else — which is the correct and measurable result;
//   - J_m(u) ~ (u/2)^m/m! for small u, so multipole cancellation comes out of
//     the integral rather than being approximated by a rolloff exponent.
//
// Far-field pressure from a compact source is proportional to volume
// *acceleration* with no further frequency dependence, so this factor is the
// whole weight. The approximation is a compact one and is good to ka of about
// 3, which covers the retained band.
func radiatingMomentM2(
	azimuthalOrder int,
	besselZero, boundarySlope, radiusM, traceArgument float64,
) float64 {
	area := 2 * math.Pi * radiusM * radiusM

	// A membrane carries waves far slower than air does, so u/z is bounded by
	// c_membrane/c_air — about 0.12 here — and the denominator cannot vanish
	// for any real head. The coincidence limit is kept so it stays finite
	// anyway rather than dividing by something unchecked.
	separation := besselZero*besselZero - traceArgument*traceArgument
	if math.Abs(separation) < 1e-9*besselZero*besselZero {
		return 0.5 * area * boundarySlope * boundarySlope
	}

	return area * besselZero * boundarySlope *
		math.Jn(azimuthalOrder, traceArgument) / separation
}

// evanescentNearFieldM2 is the second of the two terms that make up a
// microphone weight, and the one a close-miked drum is mostly made of.
//
// radiatingMomentM2 is a far-field quantity, and in the far field a 12-inch head
// below about 600 Hz is very nearly a monopole: measured on the shipped basis,
// multipole cancellation leaves every m > 0 mode at least 22 dB down even with
// the microphone against the head. A real tom mic sits at d/a of about a third,
// which is not the far field at all, and what it picks up there is the
// non-propagating part of the field — the part that never radiates.
//
// For a structural wave slower than sound that part is evanescent, decaying as
// exp(-k*d) with the mode's own structural wavenumber, so higher modes fade out
// of it faster than low ones. Its shape at the microphone is the mode shape,
// which is what PickupShape has always been and is the right object here — as
// an additive term, not as a factor on a far-field efficiency, which is how the
// two used to be conflated.
//
// NearFieldScale is a fitted constant standing where the wave equation puts
// 1/z_mn. That makes this term too strong for every mode, and more so the higher
// the mode; it is kept because the committed sound and every fit to date used it.
// PickupRayleigh is the derived form. The exp() carries the whole distance law of
// this term, so distanceGain — the geometric spreading of the propagating part —
// deliberately does not appear.
func evanescentNearFieldM2(
	pickup Pickup,
	radiusM, besselZero, pickupShape float64,
) float64 {
	if pickup.NearFieldScale == 0 {
		return 0
	}

	return pickup.NearFieldScale * 2 * math.Pi * radiusM * radiusM *
		math.Exp(-besselZero*pickup.DistanceM/radiusM) * pickupShape
}

// azimuthalDirectivity is one mode's far-field azimuthal pattern. It depends on
// the microphone's angle and never on its radius; the polar dependence lives in
// radiatingMomentM2's trace argument. Axisymmetric modes are always the cosine
// member, so this is 1 for them without a special case.
func azimuthalDirectivity(
	azimuthalOrder int,
	orientation Orientation,
	angleRad float64,
) float64 {
	angle := float64(azimuthalOrder) * angleRad
	if orientation == OrientationSine {
		return math.Sin(angle)
	}

	return math.Cos(angle)
}

func modeDecayCorrection(head Head, azimuthalOrder, radialOrder int) float64 {
	for _, correction := range head.ModeDecayCorrections {
		if correction.AzimuthalOrder == azimuthalOrder &&
			correction.RadialOrder == radialOrder {
			return correction.DecayRatePerSecond
		}
	}

	return 0
}

// circularFootprint is the spatial low-pass response of a uniformly loaded
// circular contact patch, locally approximating the curved mode as a plane
// wave. Its limit at zero is one.
func circularFootprint(wavenumberRadius float64) float64 {
	if math.Abs(wavenumberRadius) < 1e-8 {
		return 1
	}

	return 2 * math.J1(wavenumberRadius) / wavenumberRadius
}

func modeShape(
	azimuthalOrder int,
	besselZero float64,
	orientation Orientation,
	radius01, angleRad float64,
) float64 {
	radialShape := math.Jn(azimuthalOrder, besselZero*radius01)

	return radialShape *
		azimuthalDirectivity(azimuthalOrder, orientation, angleRad)
}

// besselZeroTable holds the first maxModeOrder positive zeros of J_order for
// every order the mode generator can ask for.
//
// The zeros are mathematical constants: they depend on nothing the caller
// passes but the two indices. Computing them is a scan plus 64 bisection steps
// per root, each step a math.Jn call, which made mode generation the single
// most expensive part of building a drum — and the fitter builds a new drum for
// every candidate it evaluates. Filling the whole table costs one such
// generation, once per process, after which besselZeros is a slice header.
var besselZeroTable = sync.OnceValue(func() [][]float64 {
	table := make([][]float64, maxModeOrder+1)
	for order := range table {
		table[order] = computeBesselZeros(order, maxModeOrder)
	}

	return table
})

// besselZeros returns the first count positive zeros of J_order.
//
// The result aliases a shared table and must not be modified by the caller.
func besselZeros(order, count int) []float64 {
	if order < 0 || order > maxModeOrder || count > maxModeOrder {
		return computeBesselZeros(order, count)
	}

	return besselZeroTable()[order][:count]
}

func computeBesselZeros(order, count int) []float64 {
	zeros := make([]float64, 0, count)
	left := 1e-8
	leftValue := math.Jn(order, left)

	for right := left + rootScanStep; len(zeros) < count; right += rootScanStep {
		rightValue := math.Jn(order, right)
		if leftValue*rightValue < 0 {
			zeros = append(zeros, bisectBesselRoot(order, left, right, leftValue))
		}

		left = right
		leftValue = rightValue
	}

	return zeros
}

func bisectBesselRoot(order int, left, right, leftValue float64) float64 {
	for range 64 {
		middle := 0.5 * (left + right)

		middleValue := math.Jn(order, middle)
		if leftValue*middleValue <= 0 {
			right = middle
			continue
		}

		left = middle
		leftValue = middleValue
	}

	return 0.5 * (left + right)
}

// WaveSpeedMPerS returns the transverse wave speed √(T/σ) that sets the head's
// whole mode series.
func WaveSpeedMPerS(head Head) float64 {
	return math.Sqrt(head.TensionNPerM / head.SurfaceDensityKgPerM2)
}

// RetuneTension sets a head's tension and rescales the loss terms that constant
// Q makes proportional to the wave speed, so that the tuning knob changes the
// drum's pitch and not its ring.
//
// The coefficients on Head are quoted at whatever tension the head carries when
// this is called. Constant ζ means γ = ζω = ζ·c·k, so the k¹ coefficient *is*
// ζc; the k² coefficient is the same statement one order out; and the (0,1)
// correction stands for a coupling loss, which is a fraction of that mode's own
// ω. All three are therefore proportional to c = √(T/σ). Loss0PerSecond is a
// frequency-independent floor and by definition does not move.
// RadiationLossPerSecond also stays put: its frequency dependence lives in the
// radiation amplitude it multiplies, not in the coefficient.
//
// The rule is a choice for the product and not a law of drums. Recordings of real
// toms at several tunings do not show a constant ζ: above 1 kHz it falls as the
// pitch rises, about as 1/c, which means the loss at a given k does not grow with
// the tension. With AirLoad.RadiationScale at 1 the part of the loss that does grow
// with tension is computed, and d1 should then be left alone. See
// docs/physical-calibration.md.
//
// Without this the tuning knob is secretly a sustain control. Measured on the
// shipped coefficients, ζ ran from 2.20 % at the bottom of B.TUNE's range to
// 0.72 % at the top, which stretched a 300 Hz partial's T60 from 0.166 s to
// 0.423 s — so "it only sounds good at high B.TUNE" was in part a report about
// decay length, not pitch.
func RetuneTension(head *Head, tensionNPerM float64) {
	if head.TensionNPerM <= 0 || tensionNPerM <= 0 {
		head.TensionNPerM = tensionNPerM

		return
	}

	speedRatio := math.Sqrt(tensionNPerM / head.TensionNPerM)
	head.TensionNPerM = tensionNPerM
	head.Loss1MPerSecond *= speedRatio
	head.Loss2M2PerSecond *= speedRatio

	for index := range head.ModeDecayCorrections {
		head.ModeDecayCorrections[index].DecayRatePerSecond *= speedRatio
	}
}
