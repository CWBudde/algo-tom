// Command predict-doublet predicts the N14 frequency triplet independently of
// the synthesis engine. It takes measured geometry and material properties and
// reports two membranes on a sealed cavity, first by themselves and then with the
// mass of the air they move.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
)

type geometry struct {
	RadiusM         float64 `json:"radius_m"`
	DepthM          float64 `json:"depth_m"`
	BatterMass      float64 `json:"batter_kg_per_m2"`
	BatterTension   float64 `json:"batter_n_per_m"`
	ResonantMass    float64 `json:"resonant_kg_per_m2"`
	ResonantTension float64 `json:"resonant_n_per_m"`
	AirDensity      float64 `json:"air_kg_per_m3"`
	SoundSpeed      float64 `json:"sound_m_per_s"`
}

type split struct {
	RadialModesPerHead int     `json:"radial_modes_per_head"`
	LowerHz            float64 `json:"f_lower_hz"`
	UpperHz            float64 `json:"f_upper_hz"`
}

type report struct {
	Model          string   `json:"model"`
	Input          geometry `json:"input"`
	BatterOnlyHz   float64  `json:"f_single_hz"`
	ResonantOnlyHz float64  `json:"resonant_only_hz"`
	ZeroCoupling   split    `json:"zero_coupling"`
	Convergence    []split  `json:"coupled_basis_sweep"`
	// AirLoaded is the forecast. The rows above it leave out the air the heads
	// have to move and are kept as the limits it is read against.
	AirLoaded airLoaded `json:"air_loaded"`
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "predict-doublet:", err)
		os.Exit(1)
	}
}

func run(args []string, out, stderr io.Writer) error {
	var input geometry

	flags := flag.NewFlagSet("predict-doublet", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Float64Var(&input.RadiusM, "radius-m", 0, "common vibrating radius of both heads (m)")
	flags.Float64Var(&input.DepthM, "depth-m", 0, "internal air cavity depth (m)")
	flags.Float64Var(&input.BatterMass, "batter-kg-per-m2", 0, "batter head areal mass (kg/m²)")
	flags.Float64Var(&input.BatterTension, "batter-n-per-m", 0, "batter head tension (N/m)")
	flags.Float64Var(&input.ResonantMass, "resonant-kg-per-m2", 0, "resonant head areal mass (kg/m²)")
	flags.Float64Var(&input.ResonantTension, "resonant-n-per-m", 0, "resonant head tension (N/m)")
	flags.Float64Var(&input.AirDensity, "air-kg-per-m3", 0, "air density (kg/m³)")
	flags.Float64Var(&input.SoundSpeed, "sound-m-per-s", 0, "speed of sound (m/s)")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}

		return err
	}

	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments: %v", flags.Args())
	}

	var invalid string

	flags.VisitAll(func(v *flag.Flag) {
		x := v.Value.(flag.Getter).Get().(float64)
		if invalid == "" && (!(x > 0) || math.IsInf(x, 0)) {
			invalid = v.Name
		}
	})

	if invalid != "" {
		return fmt.Errorf("-%s must be a finite positive value", invalid)
	}

	data, err := predict(input)
	if err != nil {
		return err
	}

	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")

	return enc.Encode(data)
}

const maxModes = 16

// zeroJ0 gets the n-th positive axisymmetric membrane root from a bracket
// around its asymptote. It deliberately does not use physical's mode bank.
func zeroJ0(n int) float64 {
	lowerBound, upperBound := math.Pi*(float64(n)-0.5), math.Pi*float64(n)

	positive := math.J0(lowerBound) > 0
	for range 52 {
		mid := (lowerBound + upperBound) / 2
		if (math.J0(mid) > 0) == positive {
			lowerBound = mid
		} else {
			upperBound = mid
		}
	}

	return (lowerBound + upperBound) / 2
}

func predict(input geometry) (report, error) {
	batter := math.Sqrt(input.BatterTension/input.BatterMass) / input.RadiusM

	resonant := math.Sqrt(input.ResonantTension/input.ResonantMass) / input.RadiusM
	if max(batter, resonant)*zeroJ0(1) >= min(batter, resonant)*zeroJ0(2) {
		return report{}, errors.New("uncoupled fundamental pair is not isolated from the first axisymmetric overtone")
	}

	result := report{
		Model: "n14-sealed-cavity-with-air-mass-v2", Input: input,
		BatterOnlyHz:   batter * zeroJ0(1) / (2 * math.Pi),
		ResonantOnlyHz: resonant * zeroJ0(1) / (2 * math.Pi),
		ZeroCoupling: split{
			RadialModesPerHead: 1,
			LowerHz:            min(batter, resonant) * zeroJ0(1) / (2 * math.Pi),
			UpperHz:            max(batter, resonant) * zeroJ0(1) / (2 * math.Pi),
		},
	}

	// Work in mass-normalized modal coordinates. For the circular membrane
	// shape J0(z*result/R), swept area is 2*pi*R²*J1(z)/z and modal mass is
	// sigma*pi*R²*J1(z)². With bulk stiffness rho*c²/(pi*R²*depth),
	// the square-root-scaled coupling vector simplifies to the expression
	// below (modal signs may be flipped independently).
	bulk := input.AirDensity * input.SoundSpeed * input.SoundSpeed / input.DepthM

	var poles, gains [2 * maxModes]float64
	for j := range maxModes {
		z := zeroJ0(j + 1)
		poles[2*j] = (z * batter) * (z * batter)
		poles[2*j+1] = (z * resonant) * (z * resonant)
		gains[2*j] = 2 * math.Sqrt(bulk/input.BatterMass) / z
		gains[2*j+1] = 2 * math.Sqrt(bulk/input.ResonantMass) / z
	}

	for i := range poles {
		if !(poles[i] > 0) || math.IsInf(poles[i], 0) ||
			math.IsNaN(gains[i]) || math.IsInf(gains[i]*gains[i], 0) {
			return report{}, errors.New("input magnitudes overflow or underflow the modal calculation")
		}
	}

	for _, modeCount := range []int{1, 2, 4, 8, maxModes} {
		lower, upper := lowestPair(poles[:2*modeCount], gains[:2*modeCount])
		if math.IsInf(upper, 0) || math.IsNaN(upper) {
			return report{}, errors.New("input magnitudes overflow the coupled calculation")
		}

		result.Convergence = append(result.Convergence, split{modeCount, math.Sqrt(lower) / (2 * math.Pi), math.Sqrt(upper) / (2 * math.Pi)})
	}

	loaded, err := predictLoaded(input)
	if err != nil {
		return report{}, err
	}

	result.AirLoaded = loaded

	return result, nil
}

// lowestPair finds the lowest two eigenvalues of diag(poles)+gain*gainᵀ
// using the rank-one secular equation and its interlacing intervals. Equal
// poles have a dark eigenvector orthogonal to gain, so preserve those roots
// instead of trying to bisect an interval of zero width.
func lowestPair(poles, gain []float64) (float64, float64) {
	type term struct{ pole, weight float64 }

	terms := make([]term, len(poles))
	total := 0.0

	for i, pole := range poles {
		w := gain[i] * gain[i]
		terms[i] = term{pole, w}
		total += w
	}

	sort.Slice(terms, func(i, j int) bool { return terms[i].pole < terms[j].pole })

	if total == 0 {
		return terms[0].pole, terms[1].pole
	}

	var eigen []float64

	unique := terms[:0]
	for _, t := range terms {
		if len(unique) > 0 && t.pole == unique[len(unique)-1].pole {
			unique[len(unique)-1].weight += t.weight
			eigen = append(eigen, t.pole)
		} else {
			unique = append(unique, t)
		}
	}

	if math.IsInf(total+unique[len(unique)-1].pole, 0) {
		return 0, math.Inf(1)
	}

	for i := 0; i < min(2, len(unique)); i++ {
		lowerBound, upperBound := unique[i].pole, unique[i].pole+total
		if i+1 < len(unique) {
			upperBound = unique[i+1].pole
		}

		for range 64 {
			mid := lowerBound + (upperBound-lowerBound)/2
			if mid == lowerBound || mid == upperBound {
				break
			}

			value := 1.0
			for _, t := range unique {
				value += t.weight / (t.pole - mid)
			}

			if value < 0 {
				lowerBound = mid
			} else {
				upperBound = mid
			}
		}

		eigen = append(eigen, lowerBound+(upperBound-lowerBound)/2)
	}

	sort.Float64s(eigen)

	return eigen[0], eigen[1]
}
