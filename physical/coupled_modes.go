package physical

import (
	"math"
	"sort"
)

// CoupledMode is one small-signal mode of the whole drum: both heads and the air
// between them moving at one frequency.
type CoupledMode struct {
	FrequencyHz float64
	// BatterShare is how much of the batter head's own lowest mode of this azimuthal
	// order is in this one. Over all modes it sums to 1, or to 2 for the orders above
	// zero, which have a cosine and a sine member.
	BatterShare float64
}

// CoupledModes returns the drum's small-signal modes of one azimuthal order in
// ascending order of frequency.
//
// GenerateDrumModes gives the frequencies each head would have alone. The air
// between the heads moves the lowest ones, and those carry the pitch, so a
// question about the pitch belongs here.
func CoupledModes(config PhysicalDrum, azimuthalOrder int) ([]CoupledMode, error) {
	// The quartic table is most of what building a drum costs and is zero at the
	// amplitudes this describes.
	config.Nonlinearity.Coupling = NonlinearCoupling{}

	model, err := NewDoubleHead(config)
	if err != nil {
		return nil, err
	}

	return model.CoupledModes(azimuthalOrder), nil
}

// CoupledModes solves the undamped eigenproblem of the model that was
// actually built. Everything in it is read off the assembled drum: the modes with
// their masses and frequencies, the overlap areas and the air springs. A change to
// how any of those is computed therefore arrives here by itself.
//
// Eliminating each pressure P_c in favour of the volume that drives it turns the
// system of ReferenceFrequencyResponse into the symmetric problem
//
//	A_ij = w_i^2 d_ij + sum_c g_ic g_jc,   A_ic = w_c g_ic,   A_cc = w_c^2,
//	g_ic = C_ic sqrt(K_c / m_i),
//
// over head modes i and air modes c. The uniform air mode has w_c = 0: it is a
// spring and no state of its own, so it only appears in the first sum.
//
// The losses are left out. They lower a mode by about half the square of its
// damping ratio, which is a cent at the heaviest damping the bank allows.
func (d *DoubleHead) CoupledModes(azimuthalOrder int) []CoupledMode {
	var heads, air []int

	for index, mode := range d.modes {
		if mode.AzimuthalOrder == azimuthalOrder {
			heads = append(heads, index)
		}
	}

	column := make([]int, len(d.cavityModes))

	for index, cavity := range d.cavityModes {
		if cavity.AzimuthalOrder == azimuthalOrder && !cavity.IsUniform() {
			column[index] = len(heads) + len(air)
			air = append(air, index)
		}
	}

	size := len(heads) + len(air)
	matrix := make([]float64, size*size)
	drive := make([][]float64, len(heads))

	for row, index := range heads {
		mode := d.modes[index]
		matrix[row*size+row] = mode.AngularFrequency * mode.AngularFrequency
		drive[row] = make([]float64, len(d.cavityModes))

		slots := d.couplingRange[index]
		for slot := slots.first; slot < slots.first+slots.count; slot++ {
			cavityIndex := d.couplingCavity[slot]
			cavity := d.cavityModes[cavityIndex]
			coupling := d.couplingAreaM2[slot] * math.Sqrt(cavity.StiffnessPaPerM3/mode.ModalMassKg)
			drive[row][cavityIndex] = coupling

			if !cavity.IsUniform() {
				matrix[row*size+column[cavityIndex]] = cavity.AngularFrequency * coupling
				matrix[column[cavityIndex]*size+row] = cavity.AngularFrequency * coupling
			}
		}
	}

	for row := range heads {
		for other := range heads {
			for cavityIndex := range d.cavityModes {
				matrix[row*size+other] += drive[row][cavityIndex] * drive[other][cavityIndex]
			}
		}
	}

	for _, cavityIndex := range air {
		frequency := d.cavityModes[cavityIndex].AngularFrequency
		matrix[column[cavityIndex]*size+column[cavityIndex]] = frequency * frequency
	}

	vectors := diagonalizeSymmetric(matrix, size)
	modes := make([]CoupledMode, size)

	for index := range modes {
		// Positive semi-definite by construction, so only rounding goes below zero.
		angular := math.Sqrt(max(0, matrix[index*size+index]))

		share := 0.0

		for row, head := range heads {
			if head < d.batterModeCount && d.modes[head].RadialOrder == 1 {
				share += vectors[row*size+index] * vectors[row*size+index]
			}
		}

		modes[index] = CoupledMode{FrequencyHz: angular / (2 * math.Pi), BatterShare: share}
	}

	sort.Slice(modes, func(first, second int) bool {
		return modes[first].FrequencyHz < modes[second].FrequencyHz
	})

	return modes
}

// diagonalizeSymmetric leaves the eigenvalues of a small symmetric matrix on its
// diagonal and returns the eigenvectors as columns, by cyclic Jacobi rotations.
func diagonalizeSymmetric(matrix []float64, size int) []float64 {
	const (
		maxSweeps = 30
		tolerance = 1e-24 // on the squares, so 1e-12 on the entries
	)

	vectors := make([]float64, size*size)
	for index := range size {
		vectors[index*size+index] = 1
	}

	for range maxSweeps {
		outside, diagonal := 0.0, 0.0

		for row := range size {
			diagonal += matrix[row*size+row] * matrix[row*size+row]
			for other := row + 1; other < size; other++ {
				outside += matrix[row*size+other] * matrix[row*size+other]
			}
		}

		if outside <= tolerance*diagonal {
			break
		}

		for row := range size {
			for other := row + 1; other < size; other++ {
				rotateSymmetric(matrix, vectors, size, row, other)
			}
		}
	}

	return vectors
}

// rotateSymmetric zeroes one off-diagonal pair and carries the rotation into the
// eigenvectors.
func rotateSymmetric(matrix, vectors []float64, size, row, other int) {
	pivot := matrix[row*size+other]
	if pivot == 0 {
		return
	}

	theta := (matrix[other*size+other] - matrix[row*size+row]) / (2 * pivot)
	tangent := math.Copysign(1/(math.Abs(theta)+math.Hypot(theta, 1)), theta)
	cosine := 1 / math.Hypot(tangent, 1)
	sine := tangent * cosine

	for index := range size {
		left, right := matrix[index*size+row], matrix[index*size+other]
		matrix[index*size+row] = cosine*left - sine*right
		matrix[index*size+other] = sine*left + cosine*right

		left, right = vectors[index*size+row], vectors[index*size+other]
		vectors[index*size+row] = cosine*left - sine*right
		vectors[index*size+other] = sine*left + cosine*right
	}

	for index := range size {
		left, right := matrix[row*size+index], matrix[other*size+index]
		matrix[row*size+index] = cosine*left - sine*right
		matrix[other*size+index] = sine*left + cosine*right
	}
}
