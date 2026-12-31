package physical

import (
	"math"
	"sync"
)

// The air a head has to move and the sound power it gives off.
//
// A drum head weighs 0.25-0.5 kg/m² and the air that moves with its lowest mode
// adds 0.1-0.2 kg/m² to that, so a head without it is several semitones sharp.
// The same air carries the radiated power away. Both are computed here from the
// geometry and the air constants; nothing is fitted to a drum.
//
// Three pieces, all quadratic in the head velocities:
//
//   - the exterior field of a closed rigid cylinder whose ends are the heads,
//     tabulated from a boundary-element solution (see exteriorMassCoefficient,
//     monopoleSelfFactor, multipoleSelfFactor and netRadiusM);
//   - the interior field of the rigid cylinder, exact below its axial resonances,
//     minus the part the retained cavity modes already carry;
//   - a load on the flow both heads together drive into each retained cavity mode.
//     It carries what the two heads share: the mass of the air column between
//     them and the monopole radiation of their net volume flow. This is where the
//     two (0,1) branches part. Both heads moving inward radiate strongly, both
//     moving the same way hardly at all but with the whole column in tow.
//
// The first two act on each head mode by itself and are folded into its modal
// mass, frequency and decay rate when the bank is built. The third couples both
// heads through the vectors the cavity modes are already driven by, so the
// midpoint solve takes it into the rows they have. See docs/physical-cavity.md.

const (
	// interiorRadialTerms is how many radial orders of the enclosed field enter
	// one head mode's interior mass. Terms fall as the inverse fifth power past
	// the mode's own Bessel zero.
	interiorRadialTerms = 24
	// openEndCorrection is the classical added length of an unflanged pipe end in
	// units of its radius (Levine and Schwinger 1948).
	openEndCorrection = 0.6133
	// multipoleSelfFactor is the resistance of an m > 0 mode on the end of a
	// closed cylinder over that of the same mode in an infinite baffle. The
	// boundary-element solution gives 0.62-0.78 for depths of 0.7-2 radii, m <= 3
	// and ka below 1.6.
	multipoleSelfFactor = 0.70
	// baffledResistancePoints is the size of the periodic midpoint rule used for
	// the baffled radiation integral, whose convergence is spectral.
	baffledResistancePoints = 16
	// netMassStabilityMargin keeps the total kinetic energy positive. See
	// newFlowLoad.
	netMassStabilityMargin = 0.9
)

// active reports whether any part of the load is switched on. With both scales
// at zero nothing in this file touches the model.
func (a AirLoad) active() bool { return a.MassScale > 0 || a.RadiationScale > 0 }

// headAirLoad evaluates the per-mode part of the load for one head.
type headAirLoad struct {
	scale AirLoad
	head  Head
	// enclosed is false for a head whose air is not coupled to a second head: the
	// uncoupled limit and SingleHead. That is a head on an open shell, and the
	// air on its far side leaves through the open end.
	enclosed      bool
	coupling01    float64
	shellRadiusM  float64
	depthM        float64
	density       float64
	soundSpeed    float64
	carriedOrders map[[2]int]bool
}

func newHeadAirLoad(config PhysicalDrum, head Head) (*headAirLoad, error) {
	if !config.AirLoad.active() {
		return nil, nil //nolint:nilnil // no load is a state of the model, not a failure
	}

	load := &headAirLoad{
		scale:         config.AirLoad,
		head:          head,
		enclosed:      config.Cavity.Enabled && config.Cavity.Coupling01 > 0,
		coupling01:    config.Cavity.Coupling01,
		shellRadiusM:  config.Batter.RadiusM,
		depthM:        config.Cavity.DepthM,
		density:       config.Cavity.AirDensityKgPerM3,
		soundSpeed:    config.Cavity.SoundSpeedMPerS,
		carriedOrders: map[[2]int]bool{},
	}

	if !load.enclosed {
		return load, nil
	}

	modes, err := generateCavityModes(config)
	if err != nil {
		return nil, err
	}

	for _, mode := range modes {
		load.carriedOrders[[2]int{mode.AzimuthalOrder, mode.RadialOrder}] = true
	}

	return load, nil
}

// massRatio returns the mass of the air moving with one head mode over the
// structural modal mass.
//
// The shared-flow load acts on a mode through its own coupling coefficient as well
// as between modes, so its share is taken out here and the diagonal of the
// complete mass matrix stays what the field solution says.
func (l *headAirLoad) massRatio(azimuthalOrder, radialOrder int, besselZero float64) float64 {
	if l == nil || l.scale.MassScale == 0 {
		return 0
	}

	added := l.density * l.head.RadiusM *
		exteriorMassCoefficient(azimuthalOrder, radialOrder, besselZero)
	added += l.density * l.interiorLengthM(azimuthalOrder, besselZero)

	if azimuthalOrder == 0 {
		// An open shell pushes the air out of its far end while the head takes it
		// in, so the two flows are opposite and each lowers the other's load.
		share := 2.0
		if l.enclosed {
			share = l.coupling01 * l.coupling01
		}

		added -= share * mutualExteriorMassKgPerM4(l.density, l.shellRadiusM, l.depthM) *
			l.sweptAreaSquaredPerNormM2(besselZero)
	}

	return l.scale.MassScale * added / l.head.SurfaceDensityKgPerM2
}

// decayRate returns the radiation loss of one head mode by itself, in 1/s. For an
// axisymmetric mode of an enclosed drum that is what is left once the net-flow
// term has taken its share.
func (l *headAirLoad) decayRate(
	azimuthalOrder int,
	besselZero, angularFrequency, massRatio float64,
) float64 {
	if l == nil || l.scale.RadiationScale == 0 {
		return 0
	}

	wavenumber := angularFrequency / l.soundSpeed
	reducedFrequency := wavenumber * l.head.RadiusM
	resistance := baffledResistance(azimuthalOrder, besselZero, reducedFrequency)

	if azimuthalOrder > 0 {
		resistance *= multipoleSelfFactor
	} else {
		netRadius := wavenumber * netRadiusM(l.shellRadiusM, l.depthM)
		net := wavenumber * wavenumber / (4 * math.Pi) /
			(1 + netRadius*netRadius) * l.sweptAreaSquaredPerNormM2(besselZero)
		resistance *= monopoleSelfFactor(reducedFrequency)

		if l.enclosed {
			resistance = max(0, resistance-l.coupling01*l.coupling01*net)
		} else {
			// The head and the open end move the same air in opposite directions.
			resistance = 2 * max(0, resistance-net)
		}
	}

	return l.scale.RadiationScale * l.density * l.soundSpeed * resistance /
		(2 * l.head.SurfaceDensityKgPerM2 * (1 + massRatio))
}

// interiorLengthM is the enclosed air's quasi-static mass on one head mode,
// expressed as the length of an air column spread over the head.
//
// Each radial order j' of the rigid cylinder contributes coth(kL)/k with
// k = j'/a, which is every axial order l >= 0 of that family added up. For an
// order the cavity basis retains, the l = 0 member is an oscillator of its own and
// sharedColumnM belongs to the flow load, which leaves tanh(kL/2)/k at full
// coupling, or L/2 for the uniform order.
func (l *headAirLoad) interiorLengthM(azimuthalOrder int, besselZero float64) float64 {
	slope := math.Jn(azimuthalOrder+1, besselZero)
	radiusRatio := l.head.RadiusM / l.shellRadiusM
	total := 0.0

	if azimuthalOrder == 0 {
		overlap := slope / besselZero

		length := l.depthM/3 + l.coupling01*l.coupling01*sharedColumnM(0, l.depthM)
		if !l.enclosed {
			length = l.depthM + openEndCorrection*l.shellRadiusM
		}

		total += overlap * overlap / 0.5 * length
	}

	for index, root := range neumannRootTable()[azimuthalOrder] {
		order := float64(azimuthalOrder)
		norm := 0.5 * (1 - order*order/(root.zero*root.zero)) * root.value * root.value
		argument := root.zero * radiusRatio

		shapeValue := root.value
		if radiusRatio != 1 {
			shapeValue = math.Jn(azimuthalOrder, argument)
		}

		overlap := lommelOverlap(besselZero, slope, argument, shapeValue)
		wavenumber := root.zero / l.shellRadiusM

		var length float64

		switch {
		case !l.enclosed:
			length = math.Tanh(wavenumber*l.depthM) / wavenumber
		case l.carriedOrders[[2]int{azimuthalOrder, index + 1}]:
			length = 1/(wavenumber*math.Tanh(wavenumber*l.depthM)) -
				1/(wavenumber*wavenumber*l.depthM) +
				l.coupling01*l.coupling01*sharedColumnM(wavenumber, l.depthM)
		default:
			length = 1 / (wavenumber * math.Tanh(wavenumber*l.depthM))
		}

		total += overlap * overlap / norm * length
	}

	return 2 * total / (slope * slope) * radiusRatio * radiusRatio
}

// sharedColumnM is the length of air column the two heads of a closed cylinder
// share in one radial family, beyond the l = 0 member: 1/(k²L) - 1/(k sinh kL), and
// L/6 for the uniform family.
//
// The two ends see opposite signs of the odd axial orders and equal signs of the
// even ones, and below resonance the sum over l >= 1 is this length, negative.
func sharedColumnM(wavenumber, depthM float64) float64 {
	phase := wavenumber * depthM
	if phase < 1e-2 {
		return depthM / 6
	}

	return depthM/(phase*phase) - depthM/(phase*math.Sinh(phase))
}

// mutualExteriorMassKgPerM4 is the exterior pressure one end makes at the other
// per unit of volume acceleration, rho/(4*pi*D). D follows the boundary-element
// solution to 2 % for depths of 0.4 to 3 radii.
func mutualExteriorMassKgPerM4(density, radiusM, depthM float64) float64 {
	return density / (4 * math.Pi * (1.52*radiusM + 1.10*depthM))
}

// netRadiusM is the radius of the pulsating sphere whose radiation resistance
// falls off with frequency as the two ends of the cylinder stop acting together.
// Fitted to the boundary-element mutual resistance below ka = 0.5.
func netRadiusM(radiusM, depthM float64) float64 {
	return 0.56*radiusM + 0.475*depthM
}

// sweptAreaSquaredPerNormM2 is S²/(modal mass per surface density) of an
// axisymmetric mode, 4*pi*R²/z².
func (l *headAirLoad) sweptAreaSquaredPerNormM2(besselZero float64) float64 {
	return 4 * math.Pi * l.head.RadiusM * l.head.RadiusM / (besselZero * besselZero)
}

// exteriorMassCoefficient is the exterior air mass of one head mode per unit
// area, in units of rho*R, on one end of a closed rigid cylinder.
//
// The expression reproduces the boundary-element table of
// TestExteriorMassCoefficientMatchesTheFieldSolution to 1 %. The value hardly
// depends on the depth, which is why depth does not appear, and tends to the 1/z of
// a plane structural wave. In an infinite baffle the (0,1) would carry 18 % more.
func exteriorMassCoefficient(azimuthalOrder, radialOrder int, besselZero float64) float64 {
	azimuthal := float64(azimuthalOrder)
	radial := float64(radialOrder - 1)
	excess := 1 / (2 + 3*azimuthal + radial*(2.6-1.2/(1+azimuthal/2)))

	return (1 + excess) / besselZero
}

// baffledResistance is the radiation resistance of one head mode in an infinite
// baffle, over rho*c times its modal mass per surface density.
func baffledResistance(azimuthalOrder int, besselZero, reducedFrequency float64) float64 {
	sum := 0.0

	for index := range baffledResistancePoints {
		angle := (float64(index) + 0.5) * math.Pi / (2 * baffledResistancePoints)
		trace := reducedFrequency * math.Sin(angle)
		shape := besselZero * math.Jn(azimuthalOrder, trace) /
			(besselZero*besselZero - trace*trace)
		sum += shape * shape * trace * reducedFrequency
	}

	return math.Pi / baffledResistancePoints * sum
}

// monopoleSelfFactor is the resistance of an axisymmetric mode on the end of a
// closed cylinder over the baffled one: one half while the drum is small against
// the wavelength, rising towards one as its own end becomes the baffle.
func monopoleSelfFactor(reducedFrequency float64) float64 {
	fourth := math.Pow(reducedFrequency, 4)

	return 0.5 + 0.35*fourth/(1.7+fourth)
}

// lommelOverlap is the integral of J_m(z x) J_m(b x) x over the unit interval for
// a clamped head mode, J_m(z) = 0, given slope = J_{m+1}(z) and value = J_m(b).
func lommelOverlap(besselZero, slope, argument, value float64) float64 {
	separation := besselZero*besselZero - argument*argument
	if math.Abs(separation) < 1e-9*besselZero*besselZero {
		return slope * slope / 2
	}

	return besselZero * slope * value / separation
}

type neumannRoot struct{ zero, value float64 }

// neumannRootTable holds the positive zeros of J_m' and J_m at them for every
// azimuthal order a head bank can contain.
var neumannRootTable = sync.OnceValue(func() [][]neumannRoot {
	table := make([][]neumannRoot, maxModeOrder+1)
	for order := range table {
		var zeros []float64
		if order == 0 {
			zeros = besselZeros(1, interiorRadialTerms)
		} else {
			zeros = computeBesselDerivativeZeros(order, interiorRadialTerms)
		}

		table[order] = make([]neumannRoot, len(zeros))
		for index, zero := range zeros {
			table[order][index] = neumannRoot{zero: zero, value: math.Jn(order, zero)}
		}
	}

	return table
})

// flowLoad is the load on the flows U_c = sum C_ic dq_i/dt both heads together
// drive into the retained cavity modes, each in series with that mode's own spring:
//
//	p_c = P_c + X_c dU_c/dt, and for the uniform mode also R (U_0 - u),
//	M du/dt = R (U_0 - u).
//
// The last part is the exact impedance of a pulsating sphere of radius r0, a
// resistance R = rho*c/(4*pi*r0²) in parallel with a mass M = rho/(4*pi*r0). Its
// resistance rises as rho*omega²/(4*pi*c) and levels off at omega = c/r0, which a
// constant resistance cannot do, and it needs one state. At low frequency it acts
// as the mass M, so X_0 is the static mass less M and no mass counts twice.
type flowLoad struct {
	enabled bool
	// massKgPerM4 is X, resistancePaSPerM3 is R and inertanceKgPerM4 is M.
	massKgPerM4        []float64
	resistancePaSPerM3 float64
	inertanceKgPerM4   float64
	// massGain is 2X/dt and conductance R/(1 + R dt/(2M)), the midpoint forms.
	massGain    []float64
	conductance float64

	flowM3PerS       []float64
	nextFlowM3PerS   []float64
	branchFlowM3PerS float64
}

// newFlowLoad builds the shared load for an enclosed drum from the retained cavity
// modes and mobility, the Gram matrix sum_i C_ic C_ib / m_i of their couplings.
func newFlowLoad(config PhysicalDrum, cavities []CavityMode, mobility []float64) flowLoad {
	if !config.AirLoad.active() || !config.Cavity.Enabled ||
		config.Cavity.Coupling01 == 0 {
		return flowLoad{}
	}

	density := config.Cavity.AirDensityKgPerM3
	depthM := config.Cavity.DepthM
	shellRadiusM := config.Batter.RadiusM
	radiusM := netRadiusM(shellRadiusM, depthM)
	inertance := config.AirLoad.RadiationScale * density / (4 * math.Pi * radiusM)

	count := len(cavities)
	load := flowLoad{
		enabled:            true,
		massKgPerM4:        make([]float64, count),
		resistancePaSPerM3: inertance * config.Cavity.SoundSpeedMPerS / radiusM,
		inertanceKgPerM4:   inertance,
		massGain:           make([]float64, count),
		flowM3PerS:         make([]float64, count),
		nextFlowM3PerS:     make([]float64, count),
	}

	for index, cavity := range cavities {
		// VolumeNormM3/L is the norm of the mode's shape over the head's disc.
		load.massKgPerM4[index] = -config.AirLoad.MassScale * density *
			sharedColumnM(cavity.NeumannZero/shellRadiusM, depthM) *
			depthM / cavity.VolumeNormM3
	}

	load.massKgPerM4[0] += config.AirLoad.MassScale*
		mutualExteriorMassKgPerM4(density, shellRadiusM, depthM) - inertance

	load.limitMass(mobility)

	for index, mass := range load.massKgPerM4 {
		load.massGain[index] = 2 * mass * config.SampleRateHz
	}

	if inertance > 0 {
		load.conductance = load.resistancePaSPerM3 /
			(1 + load.resistancePaSPerM3/(2*inertance*config.SampleRateHz))
	}

	return load
}

// limitMass keeps the kinetic energy of heads and air positive.
//
// X is usually negative, which is right for a term that only moves mass from one
// pattern of motion to another, but then the sum has to be checked. With
// Y = sqrt(-X) the mass matrix is positive definite exactly when the largest
// eigenvalue of Y G Y, G being the mobility, is below 1. The computed air mass
// meets that on every plausible drum. A bank that lacks MassScale, or very light
// heads on a pipe, need not, and there X is reduced as a whole.
func (f *flowLoad) limitMass(mobility []float64) {
	count := len(f.massKgPerM4)
	weight := make([]float64, count)
	vector := make([]float64, count)

	for index, mass := range f.massKgPerM4 {
		weight[index] = math.Sqrt(max(0, -mass))
		vector[index] = 1
	}

	largest := 0.0

	for range 200 {
		next := make([]float64, count)
		norm := 0.0

		for row := range count {
			for column := range count {
				next[row] += weight[row] * mobility[row*count+column] *
					weight[column] * vector[column]
			}

			norm = max(norm, math.Abs(next[row]))
		}

		if norm == 0 {
			return
		}

		for row := range next {
			next[row] /= norm
		}

		vector = next
		largest = norm
	}

	if largest <= netMassStabilityMargin {
		return
	}

	for index := range f.massKgPerM4 {
		f.massKgPerM4[index] *= netMassStabilityMargin / largest
	}
}

// midpointGain is the ratio of one row's load pressure to its midpoint flow.
func (f *flowLoad) midpointGain(index int) float64 {
	if index == 0 {
		return f.conductance + f.massGain[0]
	}

	return f.massGain[index]
}

// midpointHistory is the part of that pressure the pre-step state fixes.
func (f *flowLoad) midpointHistory(index int) float64 {
	history := f.massGain[index] * f.flowM3PerS[index]
	if index == 0 {
		history += f.conductance * f.branchFlowM3PerS
	}

	return history
}

// commit replaces the pre-step flows by nextFlowM3PerS and leaves the midpoint
// flows there.
func (f *flowLoad) commit(timeStep float64) {
	for index, next := range f.nextFlowM3PerS {
		f.nextFlowM3PerS[index] = 0.5 * (f.flowM3PerS[index] + next)
		f.flowM3PerS[index] = next
	}

	if f.inertanceKgPerM4 > 0 {
		f.branchFlowM3PerS += timeStep / f.inertanceKgPerM4 *
			f.conductance * (f.nextFlowM3PerS[0] - f.branchFlowM3PerS)
	}
}

func (f *flowLoad) reset() {
	clear(f.flowM3PerS)
	clear(f.nextFlowM3PerS)
	f.branchFlowM3PerS = 0
}

// energy is the kinetic energy the load stores beyond what the modal masses
// hold. It can be negative by itself; together with theirs it is not.
func (f *flowLoad) energy() float64 {
	total := 0.5 * f.inertanceKgPerM4 * f.branchFlowM3PerS * f.branchFlowM3PerS
	for index, flow := range f.flowM3PerS {
		total += 0.5 * f.massKgPerM4[index] * flow * flow
	}

	return total
}

// impedance is one row's load pressure per unit of volume displacement at one
// angular frequency.
func (f *flowLoad) impedance(index int, angularFrequency float64) complex128 {
	if !f.enabled {
		return 0
	}

	rate := complex(0, angularFrequency)
	total := rate * rate * complex(f.massKgPerM4[index], 0)

	if index == 0 && f.inertanceKgPerM4 > 0 {
		reactance := rate * complex(f.inertanceKgPerM4, 0)
		resistance := complex(f.resistancePaSPerM3, 0)
		total += rate * reactance * resistance / (reactance + resistance)
	}

	return total
}
