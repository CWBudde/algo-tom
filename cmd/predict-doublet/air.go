package main

import (
	"errors"
	"math"
)

// airModes is the number of axisymmetric radial modes per head in the air-loaded
// calculation. The two lowest branches move by less than 0.05 % beyond four.
const airModes = 6

// airTerms is the number of radial families of the enclosed air.
const airTerms = 40

// openEnd is the added length of an unflanged pipe end over its radius.
const openEnd = 0.6133

type airLoaded struct {
	SingleOpenShellHz float64 `json:"f_single_open_shell_hz"`
	LowerHz           float64 `json:"f_lower_hz"`
	UpperHz           float64 `json:"f_upper_hz"`
}

// predictLoaded repeats the prediction with the air the heads have to move,
// outside and inside the drum, as a complete mass matrix. The engine folds the
// same air into one mass per mode and one load per cavity mode, so this is also
// the reference that reduction is measured against. It shares no code with it.
//
// Displacements are in mass-free coordinates: shape i is J0(z_i r/a) divided by
// the root of its mean square over the head, so the film's own mass is its areal
// density on the diagonal and every air mass is an areal density too.
func predictLoaded(input geometry) (airLoaded, error) {
	exterior := exteriorMass(input)

	single := newSystem(1)
	single.addHead(0, input.BatterMass, input.BatterTension, input.RadiusM)
	single.addInterior(input, true)

	mutual := input.AirDensity * mutualLength(input)

	for index := range airModes {
		for other := range airModes {
			// The open end pushes out what the head takes in.
			end := meanShape(index) * meanShape(other)
			single.mass[index][other] += exterior[index][other] +
				input.AirDensity*openEnd*input.RadiusM*end - 2*mutual*end
		}
	}

	pair := newSystem(2)
	pair.addHead(0, input.BatterMass, input.BatterTension, input.RadiusM)
	pair.addHead(airModes, input.ResonantMass, input.ResonantTension, input.RadiusM)
	pair.addInterior(input, false)

	spring := input.AirDensity * input.SoundSpeed * input.SoundSpeed / input.DepthM

	for index := range airModes {
		for other := range airModes {
			end := meanShape(index) * meanShape(other)

			for first := range 2 {
				for second := range 2 {
					row, column := first*airModes+index, second*airModes+other
					pair.stiffness[row][column] += spring * end

					if first == second {
						pair.mass[row][column] += exterior[index][other]
					} else {
						pair.mass[row][column] += mutual * end
					}
				}
			}
		}
	}

	result := airLoaded{
		SingleOpenShellHz: single.frequency(1),
		LowerHz:           pair.frequency(1),
		UpperHz:           pair.frequency(2),
	}
	for _, value := range []float64{result.SingleOpenShellHz, result.LowerHz, result.UpperHz} {
		if math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 {
			return airLoaded{}, errors.New("input magnitudes overflow the air-loaded calculation")
		}
	}

	return result, nil
}

// meanShape is the mean of the normalised shape over the head, 2/z up to a sign
// the shapes are chosen to have in common.
func meanShape(index int) float64 { return 2 / zeroJ0(index+1) }

// slopeSign is the sign of J1(z_i), which meanShape leaves out.
func slopeSign(index int) float64 {
	if index%2 == 1 {
		return -1
	}

	return 1
}

// exteriorMass is the outside air on one end of a closed cylinder. The value for
// an infinite baffle is a Hankel integral,
//
//	rho*a * integral of V_i(s) V_j(s) ds, V_i = 2^(1/2) z_i J0(s)/(z_i² - s²),
//
// and without the baffle the net flow meets less resistance. The second term is
// that difference, taken from a boundary-element solution of the cylinder and
// hardly dependent on its depth.
func exteriorMass(input geometry) [airModes][airModes]float64 {
	const (
		points = 6000
		limit  = 200.0
	)

	var integral [airModes][airModes]float64

	for point := range points {
		trace := (float64(point) + 0.5) * limit / points
		bessel := math.J0(trace)

		var value [airModes]float64

		for index := range airModes {
			z := zeroJ0(index + 1)
			value[index] = slopeSign(index) * z * bessel / (z*z - trace*trace)
		}

		for index := range airModes {
			for other := range airModes {
				integral[index][other] += 2 * value[index] * value[other] * limit / points
			}
		}
	}

	for index := range airModes {
		for other := range airModes {
			first, second := zeroJ0(index+1), zeroJ0(other+1)
			unbaffled := (1.12 - 0.72/first) * (1.12 - 0.72/second) / (first * second)
			integral[index][other] = input.AirDensity * input.RadiusM * (integral[index][other] - unbaffled)
		}
	}

	return integral
}

// mutualLength is the exterior mass between the two ends per area of net flow,
// a/(4D/a) for two sources a distance D apart.
func mutualLength(input geometry) float64 {
	return input.RadiusM * input.RadiusM /
		(4 * (1.52*input.RadiusM + 1.10*input.DepthM))
}

type system struct {
	mass, stiffness [][]float64
}

func newSystem(heads int) *system {
	size := heads * airModes
	result := &system{mass: make([][]float64, size), stiffness: make([][]float64, size)}

	for row := range size {
		result.mass[row] = make([]float64, size)
		result.stiffness[row] = make([]float64, size)
	}

	return result
}

func (s *system) addHead(offset int, density, tension, radiusM float64) {
	for index := range airModes {
		wavenumber := zeroJ0(index+1) / radiusM
		s.mass[offset+index][offset+index] += density
		s.stiffness[offset+index][offset+index] += tension * wavenumber * wavenumber
	}
}

// addInterior adds the inertia of the enclosed air: each radial family of the
// rigid cylinder is a tube of its own, closed by the second head or open.
func (s *system) addInterior(input geometry, open bool) {
	for term := range airTerms {
		length, shared := input.DepthM/3, -input.DepthM/6
		if open {
			length = input.DepthM
		}

		root := 0.0

		if term > 0 {
			root = zeroJ1(term)
			decay := root / input.RadiusM
			phase := decay * input.DepthM
			length, shared = 1/(decay*math.Tanh(phase)), 1/(decay*math.Sinh(phase))

			if open {
				length = math.Tanh(phase) / decay
			}
		}

		for index := range airModes {
			for other := range airModes {
				product := input.AirDensity * familyShare(index, root) * familyShare(other, root)
				s.mass[index][other] += product * length

				if !open {
					s.mass[airModes+index][airModes+other] += product * length
					s.mass[airModes+index][other] += product * shared
					s.mass[index][airModes+other] += product * shared
				}
			}
		}
	}
}

// familyShare is the overlap of one normalised head shape with one normalised
// radial family of the air.
func familyShare(index int, root float64) float64 {
	z := zeroJ0(index + 1)

	return 2 * slopeSign(index) * z / (z*z - root*root)
}

func zeroJ1(n int) float64 {
	lowerBound, upperBound := math.Pi*float64(n), math.Pi*(float64(n)+0.5)

	positive := math.J1(lowerBound) > 0
	for range 52 {
		mid := (lowerBound + upperBound) / 2
		if (math.J1(mid) > 0) == positive {
			lowerBound = mid
		} else {
			upperBound = mid
		}
	}

	return (lowerBound + upperBound) / 2
}

// frequency returns the order-th lowest natural frequency by bisection on the
// number of negative pivots of K - w²M, which counts the modes below w.
func (s *system) frequency(order int) float64 {
	upper := 1.0
	for s.modesBelow(upper) < order {
		upper *= 2
		if math.IsInf(upper, 0) {
			return math.NaN()
		}
	}

	lower := 0.0
	for range 60 {
		middle := (lower + upper) / 2
		if s.modesBelow(middle) < order {
			lower = middle
		} else {
			upper = middle
		}
	}

	return (lower + upper) / 2
}

func (s *system) modesBelow(frequencyHz float64) int {
	size := len(s.mass)
	squared := 4 * math.Pi * math.Pi * frequencyHz * frequencyHz

	work := make([][]float64, size)
	for row := range size {
		work[row] = make([]float64, size)
		for column := range size {
			work[row][column] = s.stiffness[row][column] - squared*s.mass[row][column]
		}
	}

	count := 0

	for pivot := range size {
		if work[pivot][pivot] < 0 {
			count++
		}

		if work[pivot][pivot] == 0 {
			work[pivot][pivot] = math.SmallestNonzeroFloat64
		}

		for row := pivot + 1; row < size; row++ {
			factor := work[row][pivot] / work[pivot][pivot]
			for column := pivot; column < size; column++ {
				work[row][column] -= factor * work[pivot][column]
			}
		}
	}

	return count
}
