package physical

import (
	"math"
	"testing"
)

// boundaryElementWeight is one mode's microphone weight computed outside this
// repository: the exterior Helmholtz problem of a closed rigid cylinder whose
// top moves in one membrane mode, solved with axisymmetric boundary elements and
// CHIEF interior points. The solver reproduces an interior ring source to 0.12 %
// at 150-1310 Hz and moves by 0.3 % between 30 and 80 elements.
//
// Weights are in m², normalized as RadiationWeight is: pressure is
// rho*W/(2*pi*a) times modal acceleration. The columns are boundaryElementPoints.
type boundaryElementWeight struct {
	azimuthal, radial int
	weightM2          []float64
}

var boundaryElementPoints = []struct{ radius01, distanceM float64 }{
	{0.65, 0.01},
	{0.65, 0.03},
	{0.65, 0.10},
	{0.65, 0.30},
	{0.32, 0.03},
	{0.32, 0.10},
	{0.85, 0.03},
}

// Both at a structural wave speed of 59.76 m/s and c = 343 m/s.
var boundaryElementHeads = []struct {
	name    string
	radiusM float64
	weights []boundaryElementWeight
}{
	{"12 inch, 200 mm deep", 0.1524, []boundaryElementWeight{
		{0, 1, []float64{0.0447, 0.0379, 0.0234, 0.00956, 0.0518, 0.028, 0.0281}},
		{1, 1, []float64{0.0195, 0.0135, 0.00448, 0.000621, 0.0113, 0.00308, 0.0103}},
		{2, 1, []float64{0.0112, 0.00636, 0.00112, 4.52e-05, 0.00315, 0.000442, 0.00514}},
		{0, 2, []float64{-0.013, -0.00936, -0.00534, -0.00276, -0.00456, -0.00525, -0.00855}},
		{3, 1, []float64{0.00722, 0.00341, 0.000327, -3.63e-06, 0.000969, 7.35e-05, 0.003}},
		{1, 2, []float64{-0.00558, -0.0035, -0.00142, -0.000331, 0.00199, -0.00062, -0.00447}},
		{4, 1, []float64{0.00487, 0.00194, 0.000104, -3.17e-07, 0.000312, 1.32e-05, 0.0019}},
		{2, 2, []float64{-0.00198, -0.00117, -0.00037, 3.72e-05, 0.00142, -6.49e-05, -0.00239}},
		{0, 3, []float64{0.00338, 0.00319, 0.00259, 0.0015, 0.00339, 0.00295, 0.00345}},
		{5, 1, []float64{0.00337, 0.00114, 3.52e-05, -4.19e-08, 0.000103, 2.48e-06, 0.00126}},
	}},
	{"8 inch, 203 mm deep", 0.1016, []boundaryElementWeight{
		{0, 1, []float64{0.0191, 0.015, 0.0079, 0.00284, 0.0199, 0.00893, 0.0116}},
		{1, 1, []float64{0.0079, 0.00461, 0.00106, 0.000117, 0.0037, 0.000658, 0.00378}},
		{2, 1, []float64{0.00432, 0.00188, 0.000179, -5.24e-06, 0.000892, 6.16e-05, 0.00165}},
		{0, 2, []float64{-0.00524, -0.00345, -0.00192, -0.000861, -0.00222, -0.00202, -0.00322}},
		{3, 1, []float64{0.00265, 0.000884, 3.54e-05, -2.47e-07, 0.00024, 6.77e-06, 0.000851}},
		{1, 2, []float64{-0.00217, -0.00119, -0.000405, -6.94e-05, 0.000289, -0.000216, -0.0015}},
		{4, 1, []float64{0.00171, 0.000443, 7.76e-06, -1.22e-08, 6.82e-05, 8.16e-07, 0.000476}},
		{2, 2, []float64{-0.000759, -0.000386, -8.3e-05, 5.32e-06, 0.000241, -2.27e-05, -0.000712}},
		{0, 3, []float64{0.00147, 0.00135, 0.00098, 0.000476, 0.00148, 0.0011, 0.00129}},
		{5, 1, []float64{0.00114, 0.00023, 1.82e-06, -3.94e-09, 1.99e-05, 1.09e-07, 0.00028}},
	}},
}

// TestRayleighPickupMatchesBoundaryElements is the external check on the
// microphone: every mode a listener could hear at that point, at two head sizes
// and seven microphone positions, against a solver that shares no code or
// assumption with this one except the membrane mode shape.
func TestRayleighPickupMatchesBoundaryElements(t *testing.T) {
	t.Parallel()

	const (
		waveSpeedMPerS = 59.76
		audibleDB      = -40
		// The head on a finite cylinder is not a head in an infinite wall. That
		// is worth up to 3.1 dB of balance here, and no more.
		toleranceDB = 3.2
	)

	for _, head := range boundaryElementHeads {
		for point, position := range boundaryElementPoints {
			reference := head.weights[0].weightM2[point]
			modelReference := 0.0
			squares, count := 0.0, 0

			for _, row := range head.weights {
				zero := besselZeroTable()[row.azimuthal][row.radial-1]
				got := rayleighPickupM2(
					row.azimuthal,
					zero,
					math.Jn(row.azimuthal+1, zero),
					head.radiusM,
					waveSpeedMPerS*zero/head.radiusM/343,
					position.radius01*head.radiusM,
					position.distanceM,
				)
				if row.azimuthal == 0 && row.radial == 1 {
					modelReference = got
				}

				want := 20 * math.Log10(math.Abs(row.weightM2[point]/reference))
				if want < audibleDB {
					continue
				}

				difference := 20*math.Log10(math.Abs(got/modelReference)) - want
				squares += difference * difference
				count++

				if math.Abs(difference) > toleranceDB {
					t.Errorf(
						"%s, r=%.2f d=%.2f m: (%d,%d) is %+.1f dB off the boundary-element weight at %.1f dB",
						head.name, position.radius01, position.distanceM,
						row.azimuthal, row.radial, difference, want,
					)
				}
				// The relative sign decides how two modes add at the attack.
				// Judged at the default position, where no weight is near a null.
				if point == 1 && got*row.weightM2[point] < 0 {
					t.Errorf("%s: (%d,%d) has the wrong sign", head.name, row.azimuthal, row.radial)
				}
			}

			if rms := math.Sqrt(squares / float64(count)); rms > 1.8 {
				t.Errorf("%s, point %d: rms error %.2f dB", head.name, point, rms)
			}
		}
	}
}

// Against the head the field is the structural wave's own: for a wave slower
// than sound, pressure is rho*a/k_z and falls as exp(-k_z*z). A mode with many
// wavelengths across the head, far from its rim, has to reduce to that, which is
// what fixes the near field's size without a fitted scale. The distance is a
// millimetre because the field of the rim falls off more slowly and has overtaken
// a mode this high within a centimetre; at a millimetre it is still a tenth. The
// factor under test is z, about 40 here.
func TestRayleighPickupReducesToTheEvanescentWaveCloseUp(t *testing.T) {
	t.Parallel()

	const (
		radiusM   = 0.1524
		distanceM = 0.001
	)

	for _, azimuthal := range []int{2, 3, 4} {
		zero := besselZeroTable()[azimuthal][11]
		// At an antinode near mid-radius, by scanning.
		pickupM := 0.0
		for radius01 := 0.3; radius01 < 0.6; radius01 += 0.001 {
			if math.Abs(math.Jn(azimuthal, zero*radius01)) >
				math.Abs(math.Jn(azimuthal, zero*pickupM/radiusM)) || pickupM == 0 {
				pickupM = radius01 * radiusM
			}
		}

		got := rayleighPickupM2(
			azimuthal, zero, math.Jn(azimuthal+1, zero),
			radiusM, 59.76*zero/radiusM/343, pickupM, distanceM,
		)
		vertical := zero * math.Sqrt(1-(59.76/343)*(59.76/343))
		want := 2 * math.Pi * radiusM * radiusM / vertical *
			math.Exp(-vertical*distanceM/radiusM) *
			math.Jn(azimuthal, zero*pickupM/radiusM)

		if math.Abs(got/want-1) > 0.2 {
			t.Errorf("(%d,12): weight %.4g, evanescent wave %.4g", azimuthal, got, want)
		}
	}
}

// Far away it has to be the Lommel integral over distance, whichever branch
// computes it.
func TestRayleighPickupReducesToTheFarField(t *testing.T) {
	t.Parallel()

	const radiusM = 0.1016

	for _, distanceM := range []float64{2, 10} {
		for _, azimuthal := range []int{0, 1, 2} {
			zero := besselZeroTable()[azimuthal][1]
			slope := math.Jn(azimuthal+1, zero)
			airWavenumber := 59.76 * zero / radiusM / 343
			// Forty-five degrees off axis.
			got := rayleighPickupM2(
				azimuthal, zero, slope, radiusM, airWavenumber, distanceM, distanceM,
			)
			want := radiatingMomentM2(
				azimuthal, zero, slope, radiusM, airWavenumber*radiusM*math.Sqrt2/2,
			) * radiusM / (distanceM * math.Sqrt2)

			if math.Abs(math.Abs(got/want)-1) > 0.02 {
				t.Errorf("(%d,2) at %.0f m: %.4g, far field %.4g", azimuthal, distanceM, got, want)
			}
		}
	}
}

// Every microphone Validate accepts has to give a finite balance in which no
// mode outgrows the head's own area, and moving away must not make it louder.
func TestRayleighPickupIsSensibleEverywhere(t *testing.T) {
	t.Parallel()

	for _, radiusM := range []float64{0.02, 0.1524, 1} {
		for _, radius01 := range []float64{0, 0.32, 1} {
			previous := math.Inf(1)

			for _, distanceM := range []float64{0.01, 0.03, 0.1, 0.3, 1, 3, 10} {
				config := DefaultPhysicalDrum()
				config.Quality = QualityDraft
				config.Nonlinearity.Enabled = false
				config.Batter.RadiusM, config.Resonant.RadiusM = radiusM, radiusM
				config.Strike.ContactRadiusM = min(config.Strike.ContactRadiusM, radiusM/2)
				config.Pickup.Model = PickupRayleigh
				config.Pickup.Radius01, config.Pickup.DistanceM = radius01, distanceM

				modes, err := GenerateModes(config)
				if err != nil {
					t.Fatal(err)
				}

				loudest := 0.0
				for _, mode := range modes {
					weight := math.Abs(mode.RadiationWeight)
					if math.IsNaN(weight) || weight > 2*math.Pi*radiusM*radiusM {
						t.Fatalf(
							"a=%.2f r=%.2f d=%.2f: (%d,%d) weight %v",
							radiusM, radius01, distanceM,
							mode.AzimuthalOrder, mode.RadialOrder, weight,
						)
					}
					if radius01 == 0 && mode.AzimuthalOrder > 0 && weight != 0 {
						t.Fatalf("(%d,%d) is audible on axis", mode.AzimuthalOrder, mode.RadialOrder)
					}

					loudest = max(loudest, weight)
				}

				if loudest >= previous || loudest == 0 {
					t.Errorf(
						"a=%.2f r=%.2f: loudest weight %.4g at %.2f m, %.4g closer in",
						radiusM, radius01, loudest, distanceM, previous,
					)
				}

				previous = loudest
			}
		}
	}
}

func TestPickupModelIsValidated(t *testing.T) {
	t.Parallel()

	config := DefaultPhysicalDrum()
	config.Pickup.Model = PickupRayleigh

	encoded, err := EncodeConfig(config)
	if err != nil {
		t.Fatal(err)
	}

	decoded, err := DecodeConfig(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Pickup.Model != PickupRayleigh {
		t.Fatalf("pickup model came back as %q", decoded.Pickup.Model)
	}

	config.Pickup.Model = "cardioid"
	if err := config.Validate(); err == nil {
		t.Fatal("an unknown pickup model validated")
	}
}
