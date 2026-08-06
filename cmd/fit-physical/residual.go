package main

import (
	"fmt"
	"math"
	"slices"

	"github.com/cwbudde/algo-tom/physical/match"
)

// ResidualAnalysis is the committed reproduction surface for objective-
// validation Results 2 and 3. All errors use the objective's own definition:
// each spectrum is mean-removed, each window is an RMS across bands, and the
// reported envelope is the arithmetic mean across windows and takes.
type ResidualAnalysis struct {
	Windows    []ResidualWindow    `json:"windows"`
	BandLimits []ResidualBandLimit `json:"bandLimits"`
	StaticEQ   []StaticEQResult    `json:"staticEQ"`
}

type ResidualWindow struct {
	Name string  `json:"name"`
	DB   float64 `json:"dB"`
}

type ResidualBandLimit struct {
	MaxHz     float64          `json:"maxHz"`
	BandCount int              `json:"bandCount"`
	MeanDB    float64          `json:"meanDB"`
	Windows   []ResidualWindow `json:"windows"`
}

type StaticEQResult struct {
	// Controls counts values on an evenly spaced log-frequency curve. Overall
	// gain disappears when the spectrum is mean-removed, so Controls-1 is the
	// number of identifiable shape degrees of freedom. At one control per band
	// this still spans every possible static spectral shape.
	Controls     int     `json:"controls"`
	ShapeDegrees int     `json:"shapeDegrees"`
	MeanDB       float64 `json:"meanDB"`
}

type spectralObservation struct {
	window string
	delta  []float64
}

var (
	residualBandLimitsHz = []float64{12_500, 3_200, 2_000, 1_600}
	staticEQControls     = []int{2, 3, 5, 7, 24}
)

func analyzeResidual(references []match.Features, takes []TakeResult) (ResidualAnalysis, error) {
	if len(references) == 0 || len(references) != len(takes) {
		return ResidualAnalysis{}, fmt.Errorf("residual analysis: %d references and %d takes",
			len(references), len(takes))
	}

	full, centres, err := residualObservations(references, takes)
	if err != nil {
		return ResidualAnalysis{}, err
	}

	result := ResidualAnalysis{Windows: summarizeWindows(full)}

	for _, limitHz := range residualBandLimitsHz {
		count := 0
		for count < len(centres) && centres[count] <= limitHz {
			count++
		}

		if count < 2 {
			continue
		}

		observations := subsetObservations(full, count)
		result.BandLimits = append(result.BandLimits, ResidualBandLimit{
			MaxHz:     limitHz,
			BandCount: count,
			MeanDB:    meanObservationRMS(observations),
			Windows:   summarizeWindows(observations),
		})
	}

	for _, requested := range staticEQControls {
		controls := min(requested, len(centres))
		if controls < 2 {
			continue
		}

		if len(result.StaticEQ) > 0 && result.StaticEQ[len(result.StaticEQ)-1].Controls == controls {
			continue
		}

		result.StaticEQ = append(result.StaticEQ, StaticEQResult{
			Controls:     controls,
			ShapeDegrees: controls - 1,
			MeanDB:       bestStaticEQ(full, controls),
		})
	}

	return result, nil
}

func residualObservations(references []match.Features, takes []TakeResult) ([]spectralObservation, []float64, error) {
	centres := references[0].BandCentresHz
	if len(centres) < 2 {
		return nil, nil, fmt.Errorf("residual analysis: reference has %d spectral bands", len(centres))
	}

	observations := make([]spectralObservation, 0, len(references)*len(references[0].Windows))
	for takeIndex, reference := range references {
		candidate := takes[takeIndex].Features
		if !slices.Equal(reference.BandCentresHz, centres) ||
			!slices.Equal(candidate.BandCentresHz, centres) {
			return nil, nil, fmt.Errorf("residual analysis: take %d uses a different band layout", takeIndex+1)
		}

		for _, refWindow := range reference.Windows {
			candidateIndex := slices.IndexFunc(candidate.Windows, func(window match.WindowFeature) bool {
				return window.Name == refWindow.Name
			})
			if candidateIndex < 0 {
				return nil, nil, fmt.Errorf("residual analysis: take %d has no %q candidate window",
					takeIndex+1, refWindow.Name)
			}

			candidateBands := candidate.Windows[candidateIndex].BandDB
			if len(refWindow.BandDB) != len(centres) || len(candidateBands) != len(centres) {
				return nil, nil, fmt.Errorf("residual analysis: take %d window %q has %d/%d bands, want %d",
					takeIndex+1, refWindow.Name, len(refWindow.BandDB), len(candidateBands), len(centres))
			}

			delta := make([]float64, len(centres))
			for index := range delta {
				delta[index] = candidateBands[index] - refWindow.BandDB[index]
			}

			centre(delta)
			observations = append(observations, spectralObservation{window: refWindow.Name, delta: delta})
		}
	}

	return observations, slices.Clone(centres), nil
}

func subsetObservations(source []spectralObservation, count int) []spectralObservation {
	result := make([]spectralObservation, len(source))
	for index, observation := range source {
		delta := slices.Clone(observation.delta[:count])
		centre(delta)
		result[index] = spectralObservation{window: observation.window, delta: delta}
	}

	return result
}

func summarizeWindows(observations []spectralObservation) []ResidualWindow {
	var result []ResidualWindow
	for _, observation := range observations {
		index := slices.IndexFunc(result, func(window ResidualWindow) bool {
			return window.Name == observation.window
		})
		if index < 0 {
			result = append(result, ResidualWindow{Name: observation.window})
			index = len(result) - 1
		}

		result[index].DB += vectorRMS(observation.delta)
	}

	for index := range result {
		count := 0

		for _, observation := range observations {
			if observation.window == result[index].Name {
				count++
			}
		}

		result[index].DB /= float64(count)
	}

	return result
}

func meanObservationRMS(observations []spectralObservation) float64 {
	if len(observations) == 0 {
		return 0
	}

	sum := 0.0
	for _, observation := range observations {
		sum += vectorRMS(observation.delta)
	}

	return sum / float64(len(observations))
}

// bestStaticEQ minimizes the exact reported objective, the mean of per-window
// Euclidean norms, with IRLS. The curve is linear between controls on the
// logarithmically spaced objective bands. Control zero is the gain reference;
// fixing it removes only the constant direction that mean-removal already made
// unobservable.
func bestStaticEQ(observations []spectralObservation, controls int) float64 {
	bands := len(observations[0].delta)
	basis := staticEQBasis(bands, controls)
	parameters := controls - 1
	coefficients := make([]float64, parameters)
	weights := make([]float64, len(observations))

	for index := range weights {
		weights[index] = 1
	}

	for range 100 {
		mean := make([]float64, bands)
		weightSum := 0.0

		for index, observation := range observations {
			weight := weights[index]
			weightSum += weight

			for band, value := range observation.delta {
				mean[band] += weight * value
			}
		}

		for band := range mean {
			mean[band] /= weightSum
		}

		next := solveNormal(basis, mean)
		movement := 0.0

		for index := range coefficients {
			movement = max(movement, math.Abs(next[index]-coefficients[index]))
		}

		coefficients = next

		for index, observation := range observations {
			norm := correctedNorm(observation.delta, basis, coefficients)
			weights[index] = 1 / max(norm, 1e-9)
		}

		if movement < 1e-10 {
			break
		}
	}

	sum := 0.0
	for _, observation := range observations {
		sum += correctedNorm(observation.delta, basis, coefficients) / math.Sqrt(float64(bands))
	}

	return sum / float64(len(observations))
}

func staticEQBasis(bands, controls int) [][]float64 {
	parameters := controls - 1
	basis := make([][]float64, bands)

	for band := range bands {
		basis[band] = make([]float64, parameters)
		position := float64(band) * float64(controls-1) / float64(bands-1)
		left := min(int(math.Floor(position)), controls-2)

		fraction := position - float64(left)
		if left > 0 {
			basis[band][left-1] += 1 - fraction
		}

		basis[band][left] += fraction
	}

	// The objective removes the mean from every window after applying a filter.
	// Centering each column is that operation expressed once in the basis.
	for parameter := range parameters {
		mean := 0.0
		for band := range bands {
			mean += basis[band][parameter]
		}

		mean /= float64(bands)
		for band := range bands {
			basis[band][parameter] -= mean
		}
	}

	return basis
}

func solveNormal(basis [][]float64, mean []float64) []float64 {
	parameters := len(basis[0])
	matrix := make([][]float64, parameters)
	right := make([]float64, parameters)

	for row := range parameters {
		matrix[row] = make([]float64, parameters)
		for band := range basis {
			right[row] -= basis[band][row] * mean[band]
			for column := range parameters {
				matrix[row][column] += basis[band][row] * basis[band][column]
			}
		}
	}

	return solveDense(matrix, right)
}

func solveDense(matrix [][]float64, right []float64) []float64 {
	size := len(right)
	for pivot := range size {
		best := pivot
		for row := pivot + 1; row < size; row++ {
			if math.Abs(matrix[row][pivot]) > math.Abs(matrix[best][pivot]) {
				best = row
			}
		}

		matrix[pivot], matrix[best] = matrix[best], matrix[pivot]
		right[pivot], right[best] = right[best], right[pivot]

		scale := matrix[pivot][pivot]
		if math.Abs(scale) < 1e-12 {
			continue
		}

		for column := pivot; column < size; column++ {
			matrix[pivot][column] /= scale
		}

		right[pivot] /= scale
		for row := range size {
			if row == pivot {
				continue
			}

			factor := matrix[row][pivot]
			for column := pivot; column < size; column++ {
				matrix[row][column] -= factor * matrix[pivot][column]
			}

			right[row] -= factor * right[pivot]
		}
	}

	return right
}

func correctedNorm(delta []float64, basis [][]float64, parameters []float64) float64 {
	sum := 0.0

	for band, value := range delta {
		for parameter, coefficient := range parameters {
			value += basis[band][parameter] * coefficient
		}

		sum += value * value
	}

	return math.Sqrt(sum)
}

func centre(values []float64) {
	mean := 0.0
	for _, value := range values {
		mean += value
	}

	mean /= float64(len(values))
	for index := range values {
		values[index] -= mean
	}
}

func vectorRMS(values []float64) float64 {
	sum := 0.0
	for _, value := range values {
		sum += value * value
	}

	return math.Sqrt(sum / float64(len(values)))
}
