package physical

import (
	"math"
	"slices"
	"testing"
)

// henckyBoundaryCoefficients are b0 of Fichter, NASA TP-3658 (1997), p. 6: the
// radial edge stress of a flat circular membrane, held at its edge in the plane,
// under a uniform load. It is the corrected form of Hencky's solution of 1915.
var henckyBoundaryCoefficients = map[float64]float64{
	0.2: 1.6827,
	0.3: 1.7244,
	0.4: 1.7769,
}

// henckyCentreDeflection sums the same report's equations (12b) and (34). In
// units of a (q a / E h)^(1/3) it is the deflection at the centre: 0.653 at a
// Poisson ratio of 0.3.
func henckyCentreDeflection(boundary float64) float64 {
	coefficients := []float64{
		1, 1.0 / 2, 5.0 / 9, 55.0 / 72, 7.0 / 6, 205.0 / 108, 17051.0 / 5292,
		2864485.0 / 508032, 103863265.0 / 10287648, 27047983.0 / 1469664,
		42367613873.0 / 1244805408,
	}

	total := 0.0
	for index, coefficient := range coefficients {
		total += coefficient / math.Pow(boundary, float64(3*index+1))
	}

	return total
}

// TestVonKarmanChannelsReproduceHenckysMembrane is the check against a published
// solution. The quartic energy of the channels, with the uniform share put back,
// has to balance the work of a uniform load at the deflection Hencky found.
//
// This is a Ritz solution in the membrane's own axisymmetric modes, so it tests
// every ingredient at once: the stress basis, the in-plane edge condition, the
// uniform share and the factor in front.
func TestVonKarmanChannelsReproduceHenckysMembrane(t *testing.T) {
	t.Parallel()

	const modeCount = 12

	for poisson, boundary := range henckyBoundaryCoefficients {
		projector := newAiryProjector(poisson)
		loads := make([]float64, modeCount)
		shapes := make([]shapeIndex, modeCount)

		for index := range shapes {
			shapes[index] = shapeIndex{azimuthal: 0, radial: index + 1}
			zero := besselZeros(0, modeCount)[index]
			// The integral of J0(zero r) over the unit disc.
			loads[index] = 2 * math.Pi * math.J1(zero) / zero
		}

		// Eh = q = a = 1. The potential is (Eh/8(1-nu^2)) |G|^2 with
		// G = sum_ij q_i q_j c_ij, and its gradient is quadratic in the modes.
		quartic := 1 / (8 * (1 - poisson*poisson))
		pair := make([][][]float64, modeCount)

		for first := range modeCount {
			pair[first] = make([][]float64, modeCount)
			for second := range modeCount {
				pair[first][second] = projector.project(airyPair{
					first: shapes[first], second: shapes[second],
				})
			}
		}

		// The energy scales as the fourth power of the amplitudes, so the balance
		// is found on the shape alone: maximise work^4 / potential.
		deflection := solveUniformLoad(t, quartic, pair, loads)

		centre := 0.0
		for _, amplitude := range deflection {
			centre += amplitude
		}

		want := henckyCentreDeflection(boundary)
		t.Logf("nu %.1f: centre deflection %.5f, Hencky %.5f", poisson, centre, want)

		if math.Abs(centre/want-1) > 2e-3 {
			t.Errorf("nu %.1f: centre deflection %.5f, Hencky gives %.5f", poisson, centre, want)
		}
	}
}

// solveUniformLoad finds the stationary point of quartic*|sum q_i q_j c_ij|^2
// minus the work of the load, by damped Newton iteration.
func solveUniformLoad(
	t *testing.T,
	quartic float64,
	pair [][][]float64,
	loads []float64,
) []float64 {
	t.Helper()

	count := len(loads)
	amplitudes := make([]float64, count)
	amplitudes[0] = 0.6

	for range 200 {
		stress := make([]float64, len(pair[0][0]))
		tangent := make([][]float64, count)

		for first := range count {
			tangent[first] = make([]float64, len(stress))
			for second := range count {
				for index, value := range pair[first][second] {
					tangent[first][index] += amplitudes[second] * value
				}
			}

			for index, value := range tangent[first] {
				stress[index] += amplitudes[first] * value
			}
		}

		residual := make([]float64, count)
		jacobian := make([][]float64, count)
		largest := 0.0

		for first := range count {
			residual[first] = loads[first] - 4*quartic*dot(stress, tangent[first])
			largest = max(largest, math.Abs(residual[first]))
			jacobian[first] = make([]float64, count)

			for second := range count {
				jacobian[first][second] = 4 * quartic * (dot(stress, pair[first][second]) +
					2*dot(tangent[first], tangent[second]))
			}
		}

		if largest < 1e-12 {
			return amplitudes
		}

		for index, step := range solveDense(jacobian, residual) {
			amplitudes[index] += step
		}
	}

	t.Fatal("the uniformly loaded membrane did not converge")

	return nil
}

func dot(first, second []float64) float64 {
	total := 0.0
	for index, value := range first {
		total += value * second[index]
	}

	return total
}

// solveDense is Gaussian elimination with partial pivoting, on copies.
func solveDense(matrix [][]float64, right []float64) []float64 {
	count := len(right)
	rows := make([][]float64, count)

	for index := range rows {
		rows[index] = append(append([]float64(nil), matrix[index]...), right[index])
	}

	for column := range count {
		pivot := column
		for row := column + 1; row < count; row++ {
			if math.Abs(rows[row][column]) > math.Abs(rows[pivot][column]) {
				pivot = row
			}
		}

		rows[column], rows[pivot] = rows[pivot], rows[column]

		for row := column + 1; row < count; row++ {
			factor := rows[row][column] / rows[column][column]
			for index := column; index <= count; index++ {
				rows[row][index] -= factor * rows[column][index]
			}
		}
	}

	solution := make([]float64, count)
	for row := count - 1; row >= 0; row-- {
		value := rows[row][count]
		for column := row + 1; column < count; column++ {
			value -= rows[row][column] * solution[column]
		}

		solution[row] = value / rows[row][row]
	}

	return solution
}

// filmHarmonic is one angular order of the strain a pair of modes imposes on the
// film, sym(grad phi_a grad phi_b)/2, in polar components: radial and hoop go as
// cos(order theta), shear as sin(order theta).
type filmHarmonic struct {
	order               int
	radial, hoop, shear func(radius float64) float64
}

// relaxedEnergy solves the in-plane problem the other way round, as an
// independent check: instead of stresses in balance it searches displacements of
// the film, with linear elements along the radius and the edge held.
//
// It returns the relaxed energy for Eh = 1 on the unit disc. A displacement
// solution bounds the energy from above where a stress solution bounds it from
// below, so the two agree only when both are right.
func (harmonic filmHarmonic) relaxedEnergy(poisson float64, elements int) float64 {
	angular := math.Pi
	if harmonic.order == 0 {
		angular = 2 * math.Pi
	}

	plane := 1 / (1 - poisson*poisson)
	shearModulus := 1 / (2 * (1 + poisson))
	order := float64(harmonic.order)

	// Unknowns are the radial displacement u cos and the hoop displacement v sin
	// at each node.
	unknowns := 2 * (elements + 1)
	right := make([]float64, unknowns)
	matrix := make([][]float64, unknowns)

	for index := range matrix {
		matrix[index] = make([]float64, unknowns)
	}

	energyOf := func(first, second [3]float64) float64 {
		return plane*(first[0]*second[0]+first[1]*second[1]+
			poisson*(first[0]*second[1]+first[1]*second[0])) +
			4*shearModulus*first[2]*second[2]
	}

	frozen := 0.0
	length := 1 / float64(elements)

	for element := range elements {
		for _, offset := range []float64{-1 / math.Sqrt(3), 1 / math.Sqrt(3)} {
			local := 0.5 * (1 + offset)
			radius := (float64(element) + local) * length
			weight := 0.5 * length * radius * angular
			shapes := [2]float64{1 - local, local}
			slopes := [2]float64{-1 / length, 1 / length}

			// e_rr = u', e_tt = (u + n v)/r, e_rt = (v' - v/r - n u/r)/2.
			var strains [4][3]float64
			for node := range 2 {
				strains[2*node] = [3]float64{
					slopes[node],
					shapes[node] / radius,
					-0.5 * order * shapes[node] / radius,
				}
				strains[2*node+1] = [3]float64{
					0,
					order * shapes[node] / radius,
					0.5 * (slopes[node] - shapes[node]/radius),
				}
			}

			imposed := [3]float64{
				harmonic.radial(radius), harmonic.hoop(radius), harmonic.shear(radius),
			}
			frozen += 0.5 * weight * energyOf(imposed, imposed)

			for row := range 4 {
				right[2*element+row] -= weight * energyOf(strains[row], imposed)
				for column := range 4 {
					matrix[2*element+row][2*element+column] += weight *
						energyOf(strains[row], strains[column])
				}
			}
		}
	}

	fix := func(index int) {
		for other := range unknowns {
			matrix[index][other] = 0
			matrix[other][index] = 0
		}

		matrix[index][index] = 1
		right[index] = 0
	}

	// At the centre a smooth field may only shift sideways, which is u = -v at
	// order one. At every other order both vanish there.
	if harmonic.order == 1 {
		for other := range unknowns {
			matrix[0][other] -= matrix[1][other]
		}

		for other := range unknowns {
			matrix[other][0] -= matrix[other][1]
		}

		right[0] -= right[1]
	} else {
		fix(0)
	}

	fix(1)
	fix(unknowns - 1)
	fix(unknowns - 2)

	return frozen - 0.5*dot(solveDense(matrix, right), right)
}

// pairStrain is the strain a product of two modes imposes, in its two harmonics.
// Written out from the mode shapes here so the test shares nothing with the code
// but the Bessel function.
func pairStrain(first, second shapeIndex) []filmHarmonic {
	slope := func(shape shapeIndex) (radial, hoop func(float64) float64) {
		zero := besselZeros(shape.azimuthal, shape.radial)[shape.radial-1]

		return func(radius float64) float64 {
				return zero * 0.5 * (math.Jn(shape.azimuthal-1, zero*radius) -
					math.Jn(shape.azimuthal+1, zero*radius))
			}, func(radius float64) float64 {
				return float64(shape.azimuthal) * math.Jn(shape.azimuthal, zero*radius) / radius
			}
	}

	radialA, hoopA := slope(first)
	radialB, hoopB := slope(second)

	difference := filmHarmonic{
		order:  first.azimuthal - second.azimuthal,
		radial: func(r float64) float64 { return radialA(r) * radialB(r) / 4 },
		hoop:   func(r float64) float64 { return hoopA(r) * hoopB(r) / 4 },
		shear: func(r float64) float64 {
			return (radialA(r)*hoopB(r) - hoopA(r)*radialB(r)) / 8
		},
	}
	sum := filmHarmonic{
		order:  first.azimuthal + second.azimuthal,
		radial: difference.radial,
		hoop:   func(r float64) float64 { return -hoopA(r) * hoopB(r) / 4 },
		shear: func(r float64) float64 {
			return -(radialA(r)*hoopB(r) + hoopA(r)*radialB(r)) / 8
		},
	}

	if difference.order != sum.order {
		return []filmHarmonic{difference, sum}
	}

	return []filmHarmonic{{
		order:  sum.order,
		radial: func(r float64) float64 { return difference.radial(r) + sum.radial(r) },
		hoop:   func(r float64) float64 { return difference.hoop(r) + sum.hoop(r) },
		shear:  func(r float64) float64 { return difference.shear(r) + sum.shear(r) },
	}}
}

// TestVonKarmanPairsMatchAnIndependentFilmSolution covers the modes Hencky's
// membrane does not: every angular order the pumps reach.
func TestVonKarmanPairsMatchAnIndependentFilmSolution(t *testing.T) {
	t.Parallel()

	projector := newAiryProjector(filmPoissonRatio)
	pairs := [][2]shapeIndex{
		{{0, 1}, {0, 1}},
		{{0, 2}, {0, 1}},
		{{0, 3}, {0, 1}},
		{{0, 2}, {0, 2}},
		{{1, 1}, {0, 1}},
		{{1, 1}, {1, 1}},
		{{1, 2}, {1, 1}},
		{{2, 1}, {0, 1}},
		{{2, 1}, {1, 1}},
		{{2, 1}, {2, 1}},
		{{3, 1}, {1, 1}},
		{{2, 2}, {1, 1}},
		{{4, 1}, {2, 1}},
		{{1, 3}, {0, 2}},
	}

	for _, pair := range pairs {
		harmonics := harmonicsOf(pair[0], pair[1])
		strains := pairStrain(pair[0], pair[1])

		if len(harmonics) != len(strains) {
			t.Fatalf("%v: %d harmonics, want %d", pair, len(harmonics), len(strains))
		}

		for index, strain := range strains {
			if harmonics[index].order() != strain.order {
				t.Fatalf("%v: harmonic %d has order %d, want %d",
					pair, index, harmonics[index].order(), strain.order)
			}

			coefficients := projector.project(harmonics[index])
			got := dot(coefficients, coefficients) /
				(8 * (1 - filmPoissonRatio*filmPoissonRatio))
			coarse := strain.relaxedEnergy(filmPoissonRatio, 80)
			fine := strain.relaxedEnergy(filmPoissonRatio, 160)
			// Linear elements err by the square of their size.
			want := fine + (fine-coarse)/3

			t.Logf("%v order %d: %.6f, film displacements %.6f", pair, strain.order, got, want)

			if math.Abs(got/want-1) > 1e-3 {
				t.Errorf("%v order %d: energy %.6f, an independent solution gives %.6f",
					pair, strain.order, got, want)
			}
		}
	}
}

// drumEnergyJ is the energy the tension and the channels store together at one
// displacement, with every other part of the drum left out of the sum.
func drumEnergyJ(t *testing.T, config PhysicalDrum, displacementM map[int]float64) float64 {
	t.Helper()

	model, err := NewDoubleHead(config)
	if err != nil {
		t.Fatal(err)
	}

	for index, value := range displacementM {
		model.displacement[index] = value
	}

	// The channels are already part of the nonlinear potential.
	return model.observe(false).NonlinearPotentialEnergyJ
}

// vonKarmanConfig is a drum with the relaxed film and the free tension.
func vonKarmanConfig(config PhysicalDrum) PhysicalDrum {
	config.Nonlinearity.Coupling.Form = CouplingVonKarman
	config.Nonlinearity.Coupling.CoefficientNPerM = 0
	config.Nonlinearity.TensionLimit = TensionLimitRetainedModes

	return config
}

// TestVonKarmanAxisymmetricTermsMatchDirectIntegration compares the built drum,
// uniform tension and channels together, with the quartic energy of the first
// three axisymmetric modes from a separate integration of the ring equation
// (1/r)(r^2 N)' = C - I/2 with the edge held, in units of Eh = R = 1.
//
// The first number also says the uniform stress is counted once: Berger alone
// stores 1.115 there, so counting it whole beside the channels would give 1.257.
func TestVonKarmanAxisymmetricTermsMatchDirectIntegration(t *testing.T) {
	t.Parallel()

	const amplitude = 1e-4

	config := vonKarmanConfig(isolatedNonlinearConfig())
	config.Quality = QualityStandard
	config.Nonlinearity.Coupling.PumpMaxFrequencyHz = 1000
	config.Nonlinearity.Coupling.MaxCoefficients = maxCouplingCoefficients

	model, err := NewDoubleHead(config)
	if err != nil {
		t.Fatal(err)
	}

	index := map[int]int{}
	for mode := range model.batterModeCount {
		if shape := model.modes[mode]; shape.AzimuthalOrder == 0 {
			index[shape.RadialOrder] = mode
		}
	}

	// Eh q^4/R^2 at the film the default coefficient describes.
	film := config.Nonlinearity.BatterTensionCoefficientNPerM3 * math.Pi *
		config.Batter.RadiusM * config.Batter.RadiusM *
		2 * (1 - filmPoissonRatio*filmPoissonRatio)
	unit := film * math.Pow(amplitude, 4) / (config.Batter.RadiusM * config.Batter.RadiusM)

	energy := func(first, second, third float64) float64 {
		return drumEnergyJ(t, config, map[int]float64{
			index[1]: amplitude * first,
			index[2]: amplitude * second,
			index[3]: amplitude * third,
		}) / unit
	}

	// U(1,x,0) = a4 + a3b x + a2b2 x^2 + ab3 x^3 + b4 x^4.
	base := energy(1, 0, 0)
	cubic := func(at func(float64) float64) float64 {
		return (8*(at(1)-at(-1)) - (at(2) - at(-2))) / 12
	}
	second := func(value float64) float64 { return energy(1, value, 0) }
	third := func(value float64) float64 { return energy(1, 0, value) }
	square := (16*((second(1)+second(-1))/2-base) - ((second(2)+second(-2))/2 - base)) / 12

	for _, term := range []struct {
		name      string
		got, want float64
	}{
		{"(0,1)^4", base, 0.911},
		{"(0,1)^3 (0,2)", cubic(second), 0.569},
		{"(0,1)^3 (0,3)", cubic(third), -0.123},
		{"(0,1)^2 (0,2)^2", square, 5.56},
	} {
		t.Logf("%-16s %8.4f, direct integration %7.3f", term.name, term.got, term.want)

		if math.Abs(term.got-term.want) > 0.002*math.Abs(term.want)+0.0006 {
			t.Errorf("%s is %.4f, direct integration gives %.3f", term.name, term.got, term.want)
		}
	}
}

// TestARelaxedFilmStoresLessThanAFrozenOne is the inequality between the two
// forms: letting the film move can only lower its energy.
func TestARelaxedFilmStoresLessThanAFrozenOne(t *testing.T) {
	t.Parallel()

	frozen := isolatedNonlinearConfig()
	frozen.Nonlinearity.TensionLimit = TensionLimitRetainedModes
	frozen.Nonlinearity.Coupling.Form = CouplingLocalQuartic
	frozen.Nonlinearity.Coupling.CoefficientNPerM = 7.0e5
	frozen.Strike.Radius01 = 0.3
	frozen.Nonlinearity.Coupling.MaxCoefficients = maxCouplingCoefficients
	relaxed := vonKarmanConfig(frozen)

	model, err := NewDoubleHead(relaxed)
	if err != nil {
		t.Fatal(err)
	}

	pumps := model.CouplingPumpModes()

	for trial := range 20 {
		displacement := map[int]float64{}
		for slot, pump := range pumps {
			displacement[pump] = 1e-3 * math.Sin(float64(1+trial)*(1.3+float64(slot)))
		}

		low := drumEnergyJ(t, relaxed, displacement)
		high := drumEnergyJ(t, frozen, displacement)

		if low >= high {
			t.Errorf("trial %d: relaxed film stores %.4g J, frozen %.4g J", trial, low, high)
		}
	}
}

// TestVonKarmanEnergyDoesNotDependOnTheAngle turns one deflection around the
// drum. The energy has to stay, and that ties the sine family, whose signs are
// set by hand, to the cosine family the finite elements check.
func TestVonKarmanEnergyDoesNotDependOnTheAngle(t *testing.T) {
	t.Parallel()

	config := DefaultPhysicalDrum()

	modes, err := generateHeadModes(config, config.Batter)
	if err != nil {
		t.Fatal(err)
	}

	wanted := []shapeIndex{{0, 1}, {1, 1}, {2, 1}, {3, 1}, {1, 2}}
	weights := []float64{1, 0.7, -0.4, 0.3, 0.5}
	phases := []float64{0, 0.3, 1.1, -0.6, 2}

	var pumps []int

	for index := range modes {
		if slices.Contains(wanted, shapeIndex{modes[index].AzimuthalOrder, modes[index].RadialOrder}) {
			pumps = append(pumps, index)
		}
	}

	count, project := vonKarmanChannels(config, modes, pumps)
	table := make(map[[2]int][]float64)

	for _, row := range pumps {
		for _, column := range pumps {
			values := make([]float64, count)
			project(row, column, values)
			table[[2]int{row, column}] = values
		}
	}

	energyAt := func(angle float64) float64 {
		amplitude := map[int]float64{}

		for _, pump := range pumps {
			mode := modes[pump]
			slot := slices.Index(wanted, shapeIndex{mode.AzimuthalOrder, mode.RadialOrder})
			phase := phases[slot] + float64(mode.AzimuthalOrder)*angle
			amplitude[pump] = weights[slot] * math.Cos(phase)

			if mode.Orientation == OrientationSine {
				amplitude[pump] = weights[slot] * math.Sin(phase)
			}
		}

		channels := make([]float64, count)

		for pair, values := range table {
			for channel, value := range values {
				channels[channel] += amplitude[pair[0]] * amplitude[pair[1]] * value
			}
		}

		return dot(channels, channels)
	}

	reference := energyAt(0)
	for _, angle := range []float64{0.2, 0.7, math.Pi / 2, 2.9} {
		if got := energyAt(angle); math.Abs(got/reference-1) > 1e-12 {
			t.Errorf("turned by %.2f rad the energy is %.15g, was %.15g", angle, got, reference)
		}
	}
}

// TestAiryBasisResolvesTheWholeBank checks the bandwidth of the stress basis
// on every mode of the largest bank paired with itself. The last quarter of the
// stresses must hold nothing. A real pump is far below that bank's top.
func TestAiryBasisResolvesTheWholeBank(t *testing.T) {
	t.Parallel()

	config := DefaultPhysicalDrum()
	config.Quality = QualityHigh

	modes, err := generateHeadModes(config, config.Batter)
	if err != nil {
		t.Fatal(err)
	}

	projector := filmProjector()

	for index := range modes {
		shape := shapeIndex{modes[index].AzimuthalOrder, modes[index].RadialOrder}

		for _, harmonic := range harmonicsOf(shape, shape) {
			coefficients := projector.project(harmonic)
			whole := dot(coefficients, coefficients)
			kept := 3 * airyRadialModes / 4
			tail := dot(coefficients[kept:], coefficients[kept:])

			if tail > 1e-7*whole {
				t.Errorf("mode %v order %d: %.2g of the energy is in the last quarter",
					shape, harmonic.order(), tail/whole)
			}
		}
	}
}

func harmonicsOf(first, second shapeIndex) []airyPair {
	if second.azimuthal == 0 {
		return []airyPair{{first: first, second: second}}
	}

	return []airyPair{
		{first: first, second: second},
		{first: first, second: second, sum: true},
	}
}

// TestAiryStressesAreOrthonormal checks what airyFunction's comment argues: that
// the functions are orthogonal by construction, at every order a pair can have.
func TestAiryStressesAreOrthonormal(t *testing.T) {
	t.Parallel()

	projector := newAiryProjector(filmPoissonRatio)

	for _, order := range []int{0, 1, 2, 3, 7, 20, 2 * maxModeOrder} {
		basis := projector.stressBasis(order)
		angular := math.Pi

		if order == 0 {
			angular = 2 * math.Pi
		}

		worst := 0.0

		for first := range airyRadialModes {
			for second := range first + 1 {
				total := 0.0

				for node, weight := range projector.weight {
					whole := angular * weight
					radialA, radialB := basis.radial[first][node], basis.radial[second][node]
					hoopA, hoopB := basis.hoop[first][node], basis.hoop[second][node]
					total += (radialA*radialB + hoopA*hoopB -
						filmPoissonRatio*(radialA*hoopB+hoopA*radialB) +
						0.5*(1+filmPoissonRatio)*
							basis.shear[first][node]*basis.shear[second][node]) / whole
				}

				if first == second {
					total--
				}

				worst = max(worst, math.Abs(total))
			}
		}

		if worst > 1e-9 {
			t.Errorf("order %d: the stresses depart from orthonormal by %.2g", order, worst)
		}
	}
}
