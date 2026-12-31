package physical

import "math"

// earlierDrum is the default of v0.2.0, frozen. The tests that use it are about a
// mechanism and not about the shipped sound: the lumped cavity, the local quartic, the
// two-term microphone, a head without air. They were written for this drum, the engine
// still renders it, and stored documents still carry it.
//
// A test about how the shipped drum sounds must use DefaultPhysicalDrum.
func earlierDrum() PhysicalDrum {
	head := Head{
		Enabled:               true,
		RadiusM:               0.1524,
		SurfaceDensityKgPerM2: 0.35,
		TensionNPerM:          1250,
		TensionAsymmetry: TensionAsymmetry{
			SplitRatio:            0.004,
			PrincipalAxisAngleRad: 0,
		},
		BendingStiffnessNM:     0.001,
		Loss0PerSecond:         0.8,
		Loss1MPerSecond:        0.4303,
		Loss2M2PerSecond:       1.9e-5,
		RadiationLossPerSecond: 1.5,
		ModeDecayCorrections: []ModeDecayCorrection{
			{AzimuthalOrder: 0, RadialOrder: 1, DecayRatePerSecond: 24.6},
		},
		FrequencyLimitFraction:   0.45,
		InactiveEnergyThresholdJ: 1e-12,
	}

	return PhysicalDrum{
		Version:           ConfigVersion,
		SampleRateHz:      48_000,
		Quality:           QualityStandard,
		ResonantModeLimit: DefaultResonantModeLimit,
		Batter:            head,
		Resonant: Head{
			Enabled:               true,
			AxisymmetricOnly:      true,
			RadiusM:               head.RadiusM,
			SurfaceDensityKgPerM2: 0.25,
			TensionNPerM:          1040,
			TensionAsymmetry: TensionAsymmetry{
				SplitRatio:            0.003,
				PrincipalAxisAngleRad: 0,
			},
			BendingStiffnessNM:     0.0007,
			Loss0PerSecond:         1.0,
			Loss1MPerSecond:        0.4644,
			Loss2M2PerSecond:       1.9e-5,
			RadiationLossPerSecond: 1.5,
			ModeDecayCorrections: []ModeDecayCorrection{
				{AzimuthalOrder: 0, RadialOrder: 1, DecayRatePerSecond: 26.4},
			},
			FrequencyLimitFraction:   head.FrequencyLimitFraction,
			InactiveEnergyThresholdJ: head.InactiveEnergyThresholdJ,
		},
		Strike: Strike{
			Radius01:       0.30,
			AngleRad:       0.2,
			ContactRadiusM: 0.01,
			MalletMassKg:   0.015,
			VelocityMPerS:  10,
			Hardness01:     0.7,
			Contact:        earlierContact(),
		},
		Cavity: Cavity{
			Enabled:           true,
			DepthM:            0.20,
			Coupling01:        1,
			StiffnessScale:    0.083,
			AirDensityKgPerM3: 1.204,
			SoundSpeedMPerS:   343,
			LossPerSecond:     5,
			ModeCount:         6,
		},
		Nonlinearity: Nonlinearity{
			Enabled:                          true,
			BatterTensionCoefficientNPerM3:   9.6e6,
			ResonantTensionCoefficientNPerM3: 6.4e6,
			MaximumTensionRatio:              0.15,
			Coupling:                         earlierCoupling(),
		},
		Attack: Attack{
			Enabled:       true,
			LevelRelative: 0.05,
			CentreHz:      4000,
			QualityFactor: 0.7,
			DecayScale:    1,
		},
		Pickup: Pickup{
			Radius01:       0.65,
			AngleRad:       0.6,
			DistanceM:      0.03,
			NearFieldScale: 1,
			HighpassHz:     35,
			LowpassHz:      12_000,
			OutputGain:     0.00128,
		},
	}
}

func earlierContact() Contact {
	contact := DefaultContact()
	contact.Pulse = ContactPulseHalfSine

	return contact
}

func earlierCoupling() NonlinearCoupling {
	coupling := DefaultNonlinearCoupling()
	coupling.Form = CouplingLocalQuartic
	coupling.CoefficientNPerM = 7.0e5
	coupling.MaxCoefficients = 256

	return coupling
}

// retuneTension is the rule v0.2.0 tuned by: it scaled the losses with the wave speed.
func retuneTension(head *Head, tensionNPerM float64) {
	speedRatio := math.Sqrt(tensionNPerM / head.TensionNPerM)
	head.TensionNPerM = tensionNPerM
	head.Loss1MPerSecond *= speedRatio
	head.Loss2M2PerSecond *= speedRatio

	for index := range head.ModeDecayCorrections {
		head.ModeDecayCorrections[index].DecayRatePerSecond *= speedRatio
	}
}
