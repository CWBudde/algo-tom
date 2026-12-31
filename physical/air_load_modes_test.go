package physical

import (
	"math"
	"sort"
	"testing"
)

// linearMode is one eigenmode of the small-signal two-head system.
type linearMode struct {
	hz             float64
	decayPerSecond float64
	// batterFlow and resonantFlow are the volume flows of the two heads for this
	// mode, whose ratio tells the two (0,1) branches apart.
	batterFlow   float64
	resonantFlow float64
}

func (m linearMode) t60() float64 { return math.Log(1000) / m.decayPerSecond }

// linearModes solves the linear system a DoubleHead integrates for its
// eigenmodes of one azimuthal order and orientation. It shares the coefficients
// with the model and none of its solver.
//
// The coordinates are the head displacements q and, for each cavity mode, y with
// P = K(Cq + wy) and H = -K dy/dt, which makes the potential energy
// sum K(Cq + wy)²/2 and the kinetic energy of the air sum K(dy/dt)²/2. The losses
// enter to first order, and the frequency-dependent net-flow load is evaluated at
// each mode's own frequency.
func linearModes(t *testing.T, model *DoubleHead, order, count int) []linearMode {
	t.Helper()

	var heads, cavities []int

	for index, mode := range model.modes {
		if mode.AzimuthalOrder == order && mode.Orientation == OrientationCosine {
			heads = append(heads, index)
		}
	}

	for index, mode := range model.cavityModes {
		if mode.AzimuthalOrder == order && mode.Orientation == OrientationCosine &&
			mode.StiffnessPaPerM3 > 0 {
			cavities = append(cavities, index)
		}
	}

	size := len(heads) + len(cavities)
	areas := make([][]float64, len(cavities))

	for slot, cavity := range cavities {
		areas[slot] = make([]float64, size)

		for row, index := range heads {
			run := model.couplingRange[index]
			for entry := run.first; entry < run.first+run.count; entry++ {
				if int(model.couplingCavity[entry]) == cavity {
					areas[slot][row] = model.couplingAreaM2[entry]
				}
			}
		}

		areas[slot][len(heads)+slot] = model.cavityModes[cavity].AngularFrequency
	}

	// The shared flows are the head rows of the same coupling.
	flows := make([][]float64, len(cavities))
	for slot := range cavities {
		flows[slot] = append([]float64(nil), areas[slot]...)
		flows[slot][len(heads)+slot] = 0
	}

	solve := func(angular float64) ([]float64, [][]float64, []float64) {
		stiffness := squareMatrix(size)
		mass := squareMatrix(size)
		loss := make([]float64, size)

		for row, index := range heads {
			mode := model.modes[index]
			mass[row][row] = mode.ModalMassKg
			stiffness[row][row] = mode.ModalMassKg * mode.AngularFrequency * mode.AngularFrequency
			loss[row] = 2 * mode.ModalMassKg * mode.DecayRatePerSecond
		}

		for slot, cavity := range cavities {
			spring := model.cavityModes[cavity].StiffnessPaPerM3
			row := len(heads) + slot
			// The uniform mode has no kinetic coordinate; its frequency is zero and a
			// unit mass there leaves the rest alone.
			mass[row][row] = spring
			if model.cavityModes[cavity].AngularFrequency == 0 {
				mass[row][row] = 1
			}

			for first := range size {
				for second := range size {
					stiffness[first][second] += spring * areas[slot][first] * areas[slot][second]
				}
			}
		}

		for slot, cavity := range cavities {
			if !model.flowLoad.enabled {
				break
			}

			shared := model.flowLoad.massKgPerM4[cavity]
			if angular > 0 {
				shared = -real(model.flowLoad.impedance(cavity, angular)) / (angular * angular)
			} else if cavity == 0 {
				shared += model.flowLoad.inertanceKgPerM4
			}

			for first := range size {
				for second := range size {
					mass[first][second] += shared * flows[slot][first] * flows[slot][second]
				}
			}
		}

		values, vectors := generalizedEigen(t, stiffness, mass)

		return values, vectors, loss
	}

	start, _, _ := solve(0)
	modes := make([]linearMode, 0, count)

	for index := range start {
		if start[index] < 1 { // the uniform mode's idle coordinate
			continue
		}

		if len(modes) == count {
			break
		}

		angular := math.Sqrt(start[index])

		var (
			values  []float64
			vectors [][]float64
			loss    []float64
		)

		for range 12 {
			values, vectors, loss = solve(angular)
			angular = math.Sqrt(values[index])
		}

		mode := linearMode{hz: angular / (2 * math.Pi)}
		dissipation := 0.0

		for row := range size {
			amplitude := vectors[row][index]
			dissipation += loss[row] * amplitude * amplitude

			if row < len(heads) {
				swept := model.modes[heads[row]].SweptAreaM2 * amplitude
				if heads[row] < model.batterModeCount {
					mode.batterFlow += swept
				} else {
					mode.resonantFlow += swept
				}
			}
		}

		for slot, cavity := range cavities {
			strain := 0.0
			for row := range size {
				strain += areas[slot][row] * vectors[row][index]
			}

			pressure := model.cavityModes[cavity].StiffnessPaPerM3 * strain
			dissipation += model.config.Cavity.LossPerSecond * pressure * pressure /
				(model.cavityModes[cavity].StiffnessPaPerM3 * angular * angular)

			shared := 0.0
			for row := range size {
				shared += flows[slot][row] * vectors[row][index]
			}

			dissipation += imag(model.flowLoad.impedance(cavity, angular)) / angular *
				shared * shared
		}

		mode.decayPerSecond = dissipation / 2
		modes = append(modes, mode)
	}

	return modes
}

func squareMatrix(size int) [][]float64 {
	matrix := make([][]float64, size)
	for row := range matrix {
		matrix[row] = make([]float64, size)
	}

	return matrix
}

// generalizedEigen solves K v = w² M v for symmetric K and positive definite M.
// The vectors are normalised to v'Mv = 1.
func generalizedEigen(t *testing.T, stiffness, mass [][]float64) ([]float64, [][]float64) {
	t.Helper()

	size := len(mass)
	// Scaling both to a unit mass diagonal keeps heads and air comparable.
	scale := make([]float64, size)
	for row := range size {
		scale[row] = 1 / math.Sqrt(mass[row][row])
	}

	lower := squareMatrix(size)

	for row := range size {
		for column := 0; column <= row; column++ {
			sum := mass[row][column] * scale[row] * scale[column]
			for inner := range column {
				sum -= lower[row][inner] * lower[column][inner]
			}

			if row == column {
				if sum <= 0 {
					t.Fatalf("mass matrix is not positive definite at %d: %g", row, sum)
				}

				lower[row][row] = math.Sqrt(sum)
			} else {
				lower[row][column] = sum / lower[column][column]
			}
		}
	}

	inverse := squareMatrix(size)

	for column := range size {
		inverse[column][column] = 1 / lower[column][column]
		for row := column + 1; row < size; row++ {
			sum := 0.0
			for inner := column; inner < row; inner++ {
				sum -= lower[row][inner] * inverse[inner][column]
			}

			inverse[row][column] = sum / lower[row][row]
		}
	}

	reduced := squareMatrix(size)

	for row := range size {
		for column := range size {
			for first := 0; first <= row; first++ {
				for second := 0; second <= column; second++ {
					reduced[row][column] += inverse[row][first] * inverse[column][second] *
						stiffness[first][second] * scale[first] * scale[second]
				}
			}
		}
	}

	rotation := jacobiEigen(reduced)
	order := make([]int, size)

	for index := range order {
		order[index] = index
	}

	sort.Slice(order, func(first, second int) bool {
		return reduced[order[first]][order[first]] < reduced[order[second]][order[second]]
	})

	values := make([]float64, size)
	vectors := squareMatrix(size)

	for target, source := range order {
		values[target] = reduced[source][source]
		for row := range size {
			for inner := row; inner < size; inner++ {
				vectors[row][target] += scale[row] * inverse[inner][row] * rotation[inner][source]
			}
		}
	}

	return values, vectors
}

// jacobiEigen diagonalises a symmetric matrix in place and returns the rotation.
func jacobiEigen(matrix [][]float64) [][]float64 {
	size := len(matrix)
	rotation := squareMatrix(size)

	for index := range size {
		rotation[index][index] = 1
	}

	for range 60 {
		residual, trace := 0.0, 0.0

		for row := range size {
			trace += matrix[row][row] * matrix[row][row]
			for column := row + 1; column < size; column++ {
				residual += matrix[row][column] * matrix[row][column]
			}
		}

		if residual <= 1e-26*trace {
			break
		}

		for first := range size {
			for second := first + 1; second < size; second++ {
				if matrix[first][second] == 0 {
					continue
				}

				theta := (matrix[second][second] - matrix[first][first]) /
					(2 * matrix[first][second])
				tangent := math.Copysign(1, theta) /
					(math.Abs(theta) + math.Sqrt(theta*theta+1))
				cosine := 1 / math.Sqrt(tangent*tangent+1)
				sine := tangent * cosine

				for inner := range size {
					left, right := matrix[inner][first], matrix[inner][second]
					matrix[inner][first] = cosine*left - sine*right
					matrix[inner][second] = sine*left + cosine*right
				}

				for inner := range size {
					left, right := matrix[first][inner], matrix[second][inner]
					matrix[first][inner] = cosine*left - sine*right
					matrix[second][inner] = sine*left + cosine*right
				}

				for inner := range size {
					left, right := rotation[inner][first], rotation[inner][second]
					rotation[inner][first] = cosine*left - sine*right
					rotation[inner][second] = sine*left + cosine*right
				}
			}
		}
	}

	return rotation
}

// bareDrum is a drum of two ideal membranes with the computed air load, no
// asymmetry, no losses of its own and a rigid cavity.
func bareDrum(radiusM, depthM float64, batter, resonant [2]float64) PhysicalDrum {
	config := DefaultPhysicalDrum()
	config.Nonlinearity = Nonlinearity{}
	config.Cavity.DepthM = depthM
	config.Cavity.StiffnessScale = 1
	config.Cavity.LossPerSecond = 0
	config.AirLoad = AirLoad{MassScale: 1, RadiationScale: 1}

	for index, head := range []*Head{&config.Batter, &config.Resonant} {
		film := batter
		if index == 1 {
			film = resonant
		}

		head.RadiusM = radiusM
		head.SurfaceDensityKgPerM2 = film[0]
		head.TensionNPerM = film[1]
		head.TensionAsymmetry = TensionAsymmetry{}
		head.BendingStiffnessNM = 0
		head.Loss0PerSecond = 0
		head.Loss1MPerSecond = 0
		head.Loss2M2PerSecond = 0
		head.RadiationLossPerSecond = 0
		head.ModeDecayCorrections = nil
	}

	return config
}

func buildDrum(t *testing.T, config PhysicalDrum) *DoubleHead {
	t.Helper()

	model, err := NewDoubleHead(config)
	if err != nil {
		t.Fatal(err)
	}

	return model
}
