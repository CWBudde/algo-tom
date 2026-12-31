package physical

import (
	"math"
	"testing"
)

// The exterior air mass against a boundary-element solution of the closed rigid
// cylinder: axisymmetric elements for each azimuthal order, CHIEF interior points,
// 80 elements on the head, checked on an interior ring source to 0.12 %. Values
// are in units of rho*R at a depth of 1.31 radii.
func TestExteriorMassCoefficientMatchesTheFieldSolution(t *testing.T) {
	for order, series := range map[int][]float64{
		0: {0.6295, 0.2323, 0.1387, 0.0981, 0.0757},
		1: {0.3138, 0.1631, 0.1095, 0.0821, 0.0656},
		2: {0.2192, 0.1305, 0.0931, 0.0723, 0.0591},
		3: {0.1711, 0.1101, 0.0818, 0.0651, 0.0541},
		4: {0.1413, 0.0959, 0.0733, 0.0594, 0.0500},
		6: {0.1058, 0.0769, 0.0611},
		8: {0.0849, 0.0645, 0.0527},
	} {
		for offset, want := range series {
			zero := besselZeros(order, offset+1)[offset]

			got := exteriorMassCoefficient(order, offset+1, zero)
			if math.Abs(got/want-1) > 0.01 {
				t.Errorf("(%d,%d): %.4f, field solution %.4f", order, offset+1, got, want)
			}
		}
	}
}

// The radiation loss against the same solver's resistances for the 12-inch
// default, one head moving alone in vacuo: 17.5 /s of the (0,1), of which
// 13.8 /s act between the heads.
func TestRadiationLossMatchesTheFieldSolution(t *testing.T) {
	config := bareDrum(0.1524, 0.2, [2]float64{0.35, 1250}, [2]float64{0.25, 1040})
	config.AirLoad.MassScale = 0

	for _, tc := range []struct {
		order, radial int
		want, slack   float64
	}{
		{0, 1, 17.4, 0.10},
		{0, 2, 15.1, 0.15},
		{0, 3, 11.5, 0.20},
		{1, 1, 1.80, 0.15},
		{1, 2, 4.55, 0.25},
		{1, 3, 5.97, 0.25},
		{2, 1, 0.13, 0.15},
	} {
		model := buildDrum(t, config)

		for index := range model.batterModeCount {
			mode := model.modes[index]
			if mode.AzimuthalOrder != tc.order || mode.RadialOrder != tc.radial {
				continue
			}

			got := mode.RadiationDecayPerSecond
			// The net-flow term's share for this mode moving alone.
			if tc.order == 0 {
				resistance := imag(model.flowLoad.impedance(0, mode.AngularFrequency)) /
					mode.AngularFrequency
				share := resistance * mode.SweptAreaM2 * mode.SweptAreaM2 /
					(2 * mode.ModalMassKg)
				got += share

				if tc.radial == 1 && math.Abs(share-13.8) > 1.4 {
					t.Errorf("the net flow takes %.1f /s of the (0,1), field solution 13.8", share)
				}
			}

			if math.Abs(got/tc.want-1) > tc.slack {
				t.Errorf("(%d,%d): %.2f /s, field solution %.2f", tc.order, tc.radial, got, tc.want)
			}

			break
		}
	}
}

// Below resonance a closed tube is a mass: two ends moving the same way carry the
// whole column and two ends moving against each other tanh(kL/2)/k less 2/(k²L), the
// l = 0 oscillator's part, on each. The first is L/2 per end and the second L/6 for
// the uniform family.
func TestInteriorMassSplitsBetweenHeadsAndSharedFlow(t *testing.T) {
	const depthM = 0.2

	for _, wavenumber := range []float64{0, 12.08, 20.04, 25.1} {
		shared := sharedColumnM(wavenumber, depthM)

		self, mutual := depthM/3, -depthM/6
		if wavenumber > 0 {
			phase := wavenumber * depthM
			spring := 1 / (wavenumber * phase)
			self = 1/(wavenumber*math.Tanh(phase)) - spring
			mutual = 1/(wavenumber*math.Sinh(phase)) - spring
		}

		if math.Abs(-shared-mutual) > 1e-12 {
			t.Errorf("k = %g: shared column %g, field %g", wavenumber, -shared, mutual)
		}

		inPhase := depthM / 2
		if wavenumber > 0 {
			inPhase = math.Tanh(wavenumber*depthM/2) / wavenumber
		}

		if math.Abs(self+shared-inPhase) > 1e-12 {
			t.Errorf("k = %g: a head alone keeps %g, field %g", wavenumber, self+shared, inPhase)
		}
	}
}

func airLoadStressCases() map[string]PhysicalDrum {
	cases := map[string]PhysicalDrum{}
	loaded := func(edit func(*PhysicalDrum)) PhysicalDrum {
		config := DefaultPhysicalDrum()
		config.Cavity.StiffnessScale = 1
		config.AirLoad = AirLoad{MassScale: 1, RadiationScale: 1}
		edit(&config)

		return config
	}
	cases["default"] = loaded(func(*PhysicalDrum) {})
	cases["mass only"] = loaded(func(d *PhysicalDrum) { d.AirLoad.RadiationScale = 0 })
	cases["radiation only"] = loaded(func(d *PhysicalDrum) { d.AirLoad.MassScale = 0 })
	cases["both doubled"] = loaded(func(d *PhysicalDrum) { d.AirLoad = AirLoad{MassScale: 2, RadiationScale: 2} })
	cases["half coupled"] = loaded(func(d *PhysicalDrum) { d.Cavity.Coupling01 = 0.5 })
	// Light heads on a pipe, where the net mass reaches its limit.
	cases["pipe"] = loaded(func(d *PhysicalDrum) {
		d.Cavity.DepthM = 2
		d.Batter.SurfaceDensityKgPerM2 = 0.02
		d.Resonant.SurfaceDensityKgPerM2 = 0.02
		d.Batter.TensionNPerM = 100
		d.Resonant.TensionNPerM = 100
		d.AirLoad.MassScale = 0.5
		d.AirLoad.RadiationScale = 2
	})

	return cases
}

// The solve is an implicit midpoint rule with the exact discrete gradient, so
// without losses the total energy is constant and with them it only falls. The
// radiation branch stores energy of its own, which is why the sum is tested.
func TestAirLoadKeepsTheEnergyBalance(t *testing.T) {
	for name, config := range airLoadStressCases() {
		t.Run(name, func(t *testing.T) {
			lossless := config
			lossless.AirLoad.RadiationScale = 0
			lossless.Cavity.LossPerSecond = 0

			for _, head := range []*Head{&lossless.Batter, &lossless.Resonant} {
				head.Loss0PerSecond, head.Loss1MPerSecond, head.Loss2M2PerSecond = 0, 0, 0
				head.RadiationLossPerSecond = 0
				head.ModeDecayCorrections = nil
			}

			for _, variant := range []struct {
				config    PhysicalDrum
				conserved bool
			}{{lossless, true}, {config, false}} {
				model := buildDrum(t, variant.config)
				if err := model.Trigger(1); err != nil {
					t.Fatal(err)
				}

				reference, previous := 0.0, 0.0

				for sample := range 9600 {
					output := model.Tick()
					if output.TotalMechanicalEnergyJ < 0 {
						t.Fatalf("sample %d: negative energy %g", sample, output.TotalMechanicalEnergyJ)
					}

					if model.contact.isActive() || output.ContactForceN != 0 {
						reference = output.TotalMechanicalEnergyJ
						previous = reference

						continue
					}

					if variant.conserved {
						if drift := math.Abs(output.TotalMechanicalEnergyJ/reference - 1); drift > 2e-7 {
							t.Fatalf("sample %d: lossless energy drifted by %g", sample, drift)
						}
					} else if output.TotalMechanicalEnergyJ > previous*(1+1e-7) {
						t.Fatalf("sample %d: energy rose from %g to %g",
							sample, previous, output.TotalMechanicalEnergyJ)
					}

					previous = output.TotalMechanicalEnergyJ
				}

				if reference == 0 {
					t.Fatal("the strike put no energy in")
				}
			}
		})
	}
}

// The real-time model driven by a sine against the continuous reference. At 96 kHz
// the midpoint rule's own error next to a resonance is 0.18 %, four times less than
// at 48 kHz.
func TestAirLoadMatchesTheFrequencyReference(t *testing.T) {
	config := DefaultPhysicalDrum()
	config.Nonlinearity.Enabled = false
	config.Attack.Enabled = false
	config.SampleRateHz = 96_000
	config.Cavity.StiffnessScale = 1
	// Written out, because the size of the discretization error depends on how close
	// the probe frequencies come to a resonance.
	config.Batter.TensionNPerM = 1250
	config.Resonant.TensionNPerM = 1040
	config.Batter.Loss1MPerSecond = 0.43
	config.Resonant.Loss1MPerSecond = 0.46
	config.AirLoad = AirLoad{MassScale: 1, RadiationScale: 1}

	for _, frequencyHz := range []float64{90, 125, 260, 420} {
		model := buildDrum(t, config)

		want, err := model.ReferenceFrequencyResponse(frequencyHz)
		if err != nil {
			t.Fatal(err)
		}

		const settle, window = 96_000, 48_000

		var inPhase, quadrature, pressureIn, pressureOut float64

		for sample := range settle + window {
			phase := 2 * math.Pi * frequencyHz * (float64(sample) + 0.5) / config.SampleRateHz

			output := model.tickCoupled(math.Sin(phase))
			if sample >= settle {
				inPhase += output.BatterRawRadiated * math.Sin(phase)
				quadrature += output.BatterRawRadiated * math.Cos(phase)
				pressureIn += output.CavityPressurePa * math.Sin(phase)
				pressureOut += output.CavityPressurePa * math.Cos(phase)
			}
		}

		for _, check := range []struct {
			name      string
			got, want float64
		}{
			{"radiated", math.Hypot(inPhase, quadrature) * 2 / window, complexAbs(want.BatterRawRadiated)},
			{"cavity pressure", math.Hypot(pressureIn, pressureOut) * 2 / window, complexAbs(want.CavityPressurePa)},
		} {
			if math.Abs(check.got/check.want-1) > 0.0025 {
				t.Errorf("%.0f Hz %s: %g, reference %g", frequencyHz, check.name, check.got, check.want)
			}
		}
	}
}

func complexAbs(value complex128) float64 { return math.Hypot(real(value), imag(value)) }

func TestAirLoadRenderDoesNotAllocate(t *testing.T) {
	config := DefaultPhysicalDrum()
	config.AirLoad = AirLoad{MassScale: 1, RadiationScale: 1}
	model := buildDrum(t, config)

	if err := model.Trigger(1); err != nil {
		t.Fatal(err)
	}

	buffer := make([]float64, 512)
	if allocations := testing.AllocsPerRun(20, func() { model.Render(buffer) }); allocations != 0 {
		t.Fatalf("Render allocates %.0f times", allocations)
	}
}

// The radiating branch stores energy, so at low frequency it is a mass, and the
// explicit mass beside it must be smaller by exactly that much. Whatever the
// radiation scale, the slow limit of the load is then the computed static mass, and
// its resistance is the monopole's rho*omega²/(4*pi*c).
func TestSharedMassIsCountedOnce(t *testing.T) {
	const slowRadPerS = 2.0

	for _, radiationScale := range []float64{0, 0.5, 1} {
		config := bareDrum(0.1524, 0.2, [2]float64{0.35, 1250}, [2]float64{0.25, 1040})
		config.AirLoad.RadiationScale = radiationScale
		load := buildDrum(t, config).flowLoad
		impedance := load.impedance(0, slowRadPerS)

		static := mutualExteriorMassKgPerM4(1.204, 0.1524, 0.2) -
			1.204*0.2/(6*math.Pi*0.1524*0.1524)
		if got := -real(impedance) / (slowRadPerS * slowRadPerS); math.Abs(got/static-1) > 1e-5 {
			t.Errorf("radiation scale %.1f: static shared mass %g, want %g", radiationScale, got, static)
		}

		monopole := radiationScale * 1.204 * slowRadPerS * slowRadPerS / (4 * math.Pi * 343)
		if got := imag(impedance) / slowRadPerS; math.Abs(got-monopole) > 1e-5*monopole+1e-15 {
			t.Errorf("radiation scale %.1f: resistance %g, monopole %g", radiationScale, got, monopole)
		}
	}
}

// On the 12-inch default both heads moving inward lose 31 /s and both moving the
// same way 3.7 /s, from the boundary-element resistance matrix of the pair.
func TestTheTwoHeadsShareTheMonopole(t *testing.T) {
	config := bareDrum(0.1524, 0.2, [2]float64{0.35, 1250}, [2]float64{0.35, 1250})
	config.AirLoad.MassScale = 0
	model := buildDrum(t, config)
	mode := model.modes[0]
	shared := imag(model.flowLoad.impedance(0, mode.AngularFrequency)) / mode.AngularFrequency *
		mode.SweptAreaM2 * mode.SweptAreaM2 / (2 * mode.ModalMassKg)

	if got := mode.RadiationDecayPerSecond + 2*shared; math.Abs(got/31.3-1) > 0.05 {
		t.Errorf("opposed heads lose %.1f /s, field solution 31.3", got)
	}

	if got := mode.RadiationDecayPerSecond; math.Abs(got/3.7-1) > 0.15 {
		t.Errorf("heads moving together lose %.2f /s, field solution 3.7", got)
	}
}
