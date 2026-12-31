package physical

import (
	"math"
	"sync"
)

// The in-plane half of the von Karman membrane, for a film held at its edge.
//
// A deflection w stretches the film by the strain 1/2 grad w grad w. The local
// quartic keeps that strain frozen where it arises. A real film relaxes: its
// in-plane sound crosses a head in about 80 microseconds, so it settles into
// in-plane equilibrium within every step of the motion. The energy that is left
// is the largest one a stress in balance can claim, which by duality is a sum of
// squares again:
//
//	U = (Eh/8) sum_k ( integral M_k : grad w grad w dA )^2,
//
// with M_k any complete set of divergence-free stresses, orthonormal in the
// film's own complementary energy
//
//	<M,N> = integral (1+nu) M:N - nu tr(M) tr(N) dA.
//
// Such stresses are what an Airy function F describes, N_rr = F_r/r + F_tt/r^2,
// N_tt = F_rr and N_rt = -(F_t/r)'. A held edge puts no condition on F: it is the
// free edge that would demand F = F_r = 0 there, and that lets the uniform stress
// go, which carries most of the bend. See docs/physical-nonlinearity.md.
const (
	// filmPoissonRatio is Mylar's, DuPont's product data for polyester film.
	filmPoissonRatio = 0.38

	// airyRadialModes is how many stresses of one angular order are kept. The
	// stresses are polynomials in r^2 and resolve a product of two mode shapes
	// spectrally, so this is a bandwidth and not an accuracy: see
	// TestAiryBasisResolvesTheWholeBank.
	airyRadialModes = 40

	// airyPairCacheLimit empties the cache of pair projections when it is reached.
	// A pair costs some 400 bytes and a drum uses a few hundred of them, so the
	// limit is a few MB and only a search over many pump sets comes near it.
	airyPairCacheLimit = 8192
)

// uniformTensionShare is how much of Berger's coefficient the uniform stress
// carries when the film is relaxed. Berger keeps the uniform part of the *strain*,
// which would need the film to be stretched evenly by something; what a held film
// has is a uniform part of the *stress*, and with hoop and radial strain free to
// differ it is weaker by (1+nu)/2. The rest of the energy is in the channels.
const uniformTensionShare = (1 + filmPoissonRatio) / 2

// shapeIndex names a membrane mode shape without its orientation.
type shapeIndex struct{ azimuthal, radial int }

// airyPair names one angular harmonic of grad phi_a grad phi_b, a product of two
// cosine modes with first.azimuthal >= second.azimuthal: the one at the sum of
// their orders or the one at the difference. With a second order of zero the two
// are the same harmonic, and it is filed under the difference.
type airyPair struct {
	first, second shapeIndex
	sum           bool
}

func (pair airyPair) order() int {
	if pair.sum {
		return pair.first.azimuthal + pair.second.azimuthal
	}

	return pair.first.azimuthal - pair.second.azimuthal
}

// airyStress holds the stresses of one angular order at the quadrature nodes,
// already multiplied by the quadrature weight and the angular integral.
type airyStress struct {
	radial, hoop, shear [][]float64
}

// airyProjector computes and keeps the pair projections for one Poisson ratio.
// They depend on nothing else: not on the drum's size, tension, losses or strike.
type airyProjector struct {
	poissonRatio float64
	radius       []float64
	weight       []float64

	mutex    sync.Mutex
	stresses map[int]*airyStress
	shapes   map[shapeIndex]*airyShape
	pairs    map[airyPair][]float64
}

// airyShape is the two components of a mode shape's gradient at the nodes, both
// without their angular factor: k J'(kr) and m J(kr)/r.
type airyShape struct{ radial, hoop []float64 }

// filmProjector is the one every drum shares.
var filmProjector = sync.OnceValue(func() *airyProjector {
	return newAiryProjector(filmPoissonRatio)
})

func newAiryProjector(poissonRatio float64) *airyProjector {
	nodes, weights := gaussLegendreNodes(couplingQuadratureNodes)
	projector := &airyProjector{
		poissonRatio: poissonRatio,
		radius:       make([]float64, len(nodes)),
		weight:       make([]float64, len(nodes)),
		stresses:     make(map[int]*airyStress),
		shapes:       make(map[shapeIndex]*airyShape),
		pairs:        make(map[airyPair][]float64),
	}

	for index, node := range nodes {
		radius := 0.5 * (node + 1)
		projector.radius[index] = radius
		projector.weight[index] = 0.5 * weights[index] * radius
	}

	return projector
}

// airyColumn is the stress of one Airy function at the nodes.
type airyColumn struct{ radial, hoop, shear []float64 }

// airyFunction evaluates the index-th function of one angular order as
// F = r^n P(x), x = r^2, and returns P and its first two derivatives in x.
//
// The first two are biharmonic, P = 1 and P = x: stresses that satisfy the film's
// own equations and exist only because its edge pulls. The others vanish at the
// edge with their slope,
//
//	P = (1-x)^2 P_k^(2,n)(2x-1),
//
// with a Jacobi polynomial, and are the stresses a free edge would have too. For
// them the energy product is the integral of the two Laplacians, which are the
// Zernike polynomials r^n P_(k+1)^(0,n) up to a factor, so all of them are
// orthogonal to each other and to the biharmonic ones without further work.
func airyFunction(order, index int, square float64) (value, first, second float64) {
	switch index {
	case 0:
		return 1, 0, 0
	case 1:
		return square, 1, 0
	}

	degree := index - 2
	argument := 2*square - 1
	rise := float64(degree + order + 3)
	jacobi := jacobiPolynomial(degree, 2, order, argument)
	jacobiFirst := rise * jacobiPolynomial(degree-1, 3, order+1, argument)
	jacobiSecond := rise * (rise + 1) * jacobiPolynomial(degree-2, 4, order+2, argument)
	edge := 1 - square

	return edge * edge * jacobi,
		edge * (edge*jacobiFirst - 2*jacobi),
		edge*edge*jacobiSecond - 4*edge*jacobiFirst + 2*jacobi
}

// jacobiPolynomial is P_degree^(alpha,beta) by its three-term recurrence, and
// zero for a negative degree.
func jacobiPolynomial(degree, alpha, beta int, argument float64) float64 {
	if degree < 0 {
		return 0
	}

	first, second := float64(alpha), float64(beta)
	previous, current := 0.0, 1.0

	for step := 1; step <= degree; step++ {
		index := float64(step)
		sum := 2*index + first + second
		denominator := 2 * index * (index + first + second) * (sum - 2)
		// The first step's general form is 0/0 where both parameters are zero, and
		// they never are here.
		next := (sum-1)*(sum*(sum-2)*argument+first*first-second*second)*current -
			2*(index+first-1)*(index+second-1)*sum*previous
		previous, current = current, next/denominator
	}

	return current
}

// stressBasis builds the orthonormal stresses of one angular order. The uniform
// stress is the first one of order zero.
func (projector *airyProjector) stressBasis(order int) *airyStress {
	if basis, ok := projector.stresses[order]; ok {
		return basis
	}

	angular := math.Pi
	if order == 0 {
		angular = 2 * math.Pi
	}

	// A constant and a tilt carry no stress.
	start := 0
	if order < 2 {
		start = 1
	}

	azimuthal := float64(order)
	columns := make([]airyColumn, 0, airyRadialModes)

	for index := range airyRadialModes {
		column := airyColumn{
			radial: make([]float64, len(projector.radius)),
			hoop:   make([]float64, len(projector.radius)),
			shear:  make([]float64, len(projector.radius)),
		}

		for node, radius := range projector.radius {
			square := radius * radius
			value, first, second := airyFunction(order, start+index, square)
			// r P' and r^2 P'' as derivatives in r.
			slope := 2 * square * first
			curvature := slope + 4*square*square*second
			common := math.Pow(radius, azimuthal-2)

			column.radial[node] = common * (azimuthal*(1-azimuthal)*value + slope)
			column.hoop[node] = common * (azimuthal*(azimuthal-1)*value +
				2*azimuthal*slope + curvature)
			column.shear[node] = common * azimuthal * ((azimuthal-1)*value + slope)
		}

		// The two biharmonic functions are the only ones not orthogonal as they are.
		if start+index == 1 && len(columns) == 1 {
			column.add(columns[0], -angular*projector.inner(column, columns[0]))
		}

		column.scale(1 / math.Sqrt(angular*projector.inner(column, column)))
		columns = append(columns, column)
	}

	basis := &airyStress{}

	for _, column := range columns {
		for node, weight := range projector.weight {
			column.radial[node] *= angular * weight
			column.hoop[node] *= angular * weight
			// The shear appears twice in the double contraction M:T.
			column.shear[node] *= 2 * angular * weight
		}

		basis.radial = append(basis.radial, column.radial)
		basis.hoop = append(basis.hoop, column.hoop)
		basis.shear = append(basis.shear, column.shear)
	}

	projector.stresses[order] = basis

	return basis
}

func (column airyColumn) add(other airyColumn, factor float64) {
	for node := range column.radial {
		column.radial[node] += factor * other.radial[node]
		column.hoop[node] += factor * other.hoop[node]
		column.shear[node] += factor * other.shear[node]
	}
}

func (column airyColumn) scale(factor float64) {
	for node := range column.radial {
		column.radial[node] *= factor
		column.hoop[node] *= factor
		column.shear[node] *= factor
	}
}

// inner is the complementary energy product without its angular integral.
func (projector *airyProjector) inner(first, second airyColumn) float64 {
	total := 0.0
	for index, weight := range projector.weight {
		total += weight * (first.radial[index]*second.radial[index] +
			first.hoop[index]*second.hoop[index] -
			projector.poissonRatio*(first.radial[index]*second.hoop[index]+
				first.hoop[index]*second.radial[index]) +
			2*(1+projector.poissonRatio)*first.shear[index]*second.shear[index])
	}

	return total
}

func (projector *airyProjector) shape(index shapeIndex) *airyShape {
	if shape, ok := projector.shapes[index]; ok {
		return shape
	}

	zero := besselZeros(index.azimuthal, index.radial)[index.radial-1]
	shape := &airyShape{
		radial: make([]float64, len(projector.radius)),
		hoop:   make([]float64, len(projector.radius)),
	}

	for node, radius := range projector.radius {
		shape.radial[node] = zero * besselDerivative(index.azimuthal, zero*radius)
		shape.hoop[node] = float64(index.azimuthal) * math.Jn(index.azimuthal, zero*radius) / radius
	}

	projector.shapes[index] = shape

	return shape
}

// project returns the coefficients of one harmonic in the stresses of its order,
// on the unit disc. Entry zero of order zero is the uniform stress. That part of
// the potential is the uniform tension's and nonlinearHead owns it.
//
// Other orientations have the same projections up to a sign, because turning the
// drum by a quarter wave turns the one into the other; pairAngularComponents
// carries that sign for both forms of the coupling.
//
// The factor sqrt(1-nu^2) puts the result in the units of the local quartic, so
// that the potential is (beta_tilde/4) times the sum of squares with
// beta_tilde = Eh/(2(1-nu^2)) in either form.
func (projector *airyProjector) project(pair airyPair) []float64 {
	projector.mutex.Lock()
	defer projector.mutex.Unlock()

	if coefficients, ok := projector.pairs[pair]; ok {
		return coefficients
	}

	if len(projector.pairs) >= airyPairCacheLimit {
		clear(projector.pairs)
	}

	// sym(grad phi_a grad phi_b) has the radial part A_r B_r, the hoop part
	// A_t B_t and the shear -(A_r B_t + A_t B_r)/2 before the product-to-sum
	// identities split each into the two harmonics.
	radialFactor, hoopFactor, shearFirst, shearSecond := 0.5, 0.5, 0.25, -0.25

	switch {
	case pair.second.azimuthal == 0:
		radialFactor, hoopFactor, shearFirst, shearSecond = 1, 0, 0, -0.5
	case pair.sum:
		hoopFactor, shearFirst = -0.5, -0.25
	}

	first, second := projector.shape(pair.first), projector.shape(pair.second)
	basis := projector.stressBasis(pair.order())
	scale := math.Sqrt(1 - projector.poissonRatio*projector.poissonRatio)
	coefficients := make([]float64, airyRadialModes)

	for index := range coefficients {
		radial, hoop, shear := basis.radial[index], basis.hoop[index], basis.shear[index]
		total := 0.0

		for node := range projector.radius {
			total += radial[node]*radialFactor*first.radial[node]*second.radial[node] +
				hoop[node]*hoopFactor*first.hoop[node]*second.hoop[node] +
				shear[node]*(shearFirst*first.radial[node]*second.hoop[node]+
					shearSecond*first.hoop[node]*second.radial[node])
		}

		coefficients[index] = scale * total
	}

	projector.pairs[pair] = coefficients

	return coefficients
}

// vonKarmanChannels orthonormalises the stresses the pumps raise in the film,
// less their uniform part. The span is exact for the pumps: whatever they do
// together, these channels hold all of the energy it stores, and so all of the
// force it puts on any other mode.
func vonKarmanChannels(
	config PhysicalDrum,
	modes []Mode,
	pumps []int,
) (int, channelProjection) {
	projector := filmProjector()
	keyOf := make(map[couplingKey]int)

	// A stress is one coefficient vector per angular harmonic, end to end.
	addPair := func(stress []float64, first, second int) []float64 {
		everyKey := func(key couplingKey) bool {
			if _, ok := keyOf[key]; !ok {
				keyOf[key] = len(keyOf)
			}

			return true
		}

		projector.visitPair(&modes[first], &modes[second], everyKey, func(key couplingKey, sign float64, values []float64) {
			slot := keyOf[key]

			if missing := (slot+1)*airyRadialModes - len(stress); missing > 0 {
				stress = append(stress, make([]float64, missing)...)
			}

			for index, value := range values {
				stress[slot*airyRadialModes+index] += sign * value
			}
		})

		return stress
	}

	var channels [][]float64

	for firstIndex, first := range pumps {
		for _, second := range pumps[firstIndex:] {
			stress := addPair(nil, first, second)
			raw := channelNorm(stress)

			// Twice, because the stresses of low pumps are nearly parallel.
			for range 2 {
				for _, existing := range channels {
					overlap := 0.0
					for index := range min(len(existing), len(stress)) {
						overlap += existing[index] * stress[index]
					}

					if missing := len(existing) - len(stress); missing > 0 {
						stress = append(stress, make([]float64, missing)...)
					}

					for index, value := range existing {
						stress[index] -= overlap * value
					}
				}
			}

			length := channelNorm(stress)
			if length <= couplingChannelFloor*raw {
				continue
			}

			for index := range stress {
				stress[index] /= length
			}

			channels = append(channels, stress)
		}
	}

	// The projections are for the unit disc, and D^c goes as the inverse radius.
	perRadius := 1 / config.Batter.RadiusM

	// A harmonic no pump pair has meets only zeros, and is not worth projecting.
	inChannels := func(key couplingKey) bool {
		_, ok := keyOf[key]

		return ok
	}

	return len(channels), func(row, column int, values []float64) {
		clear(values)
		projector.visitPair(&modes[row], &modes[column], inChannels, func(key couplingKey, sign float64, stress []float64) {
			offset := keyOf[key] * airyRadialModes

			for channelIndex, channel := range channels {
				if len(channel) <= offset {
					continue
				}

				total := 0.0
				for index, value := range stress {
					total += value * channel[offset+index]
				}

				values[channelIndex] += perRadius * sign * total
			}
		})
	}
}

// visitPair calls visit for each harmonic of a pair of modes that wanted accepts,
// with the sign its orientations give it. The uniform stress is left out.
func (projector *airyProjector) visitPair(
	first, second *Mode,
	wanted func(key couplingKey) bool,
	visit func(key couplingKey, sign float64, values []float64),
) {
	if first.AzimuthalOrder < second.AzimuthalOrder {
		first, second = second, first
	}

	components, count := pairAngularComponents(first, second)

	for index, component := range components[:count] {
		if angularFactor(component.key) == 0 || !wanted(component.key) {
			continue
		}

		values := projector.project(airyPair{
			first:  shapeIndex{first.AzimuthalOrder, first.RadialOrder},
			second: shapeIndex{second.AzimuthalOrder, second.RadialOrder},
			sum:    index == 1,
		})

		if component.key.order == 0 {
			values = values[1:]
		}

		// scale1 is the factor in front of the radial strain, which is positive for
		// two cosine modes.
		visit(component.key, math.Copysign(1, component.scale1), values)
	}
}
