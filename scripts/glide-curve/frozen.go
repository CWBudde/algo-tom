package main

import (
	_ "embed"
	"fmt"
	"math"

	"github.com/cwbudde/algo-tom/physical"
	"github.com/cwbudde/algo-tom/tomparams"
)

// Results 23 and 24 are about the drum and the knobs of v0.2.0. Both have changed
// since, so this file keeps them: a study that followed the shipped drum would print
// other numbers under the same heading.
//
// What is not kept is the solver. Since Result 24d the mode coupling has a cap and
// since 24e the tension limit is 0.15, so bends and Hertzian contacts have moved from
// the printed tables already. The exact runs belong to commit 14ba63a.

//go:embed drum-v0.2.0.json
var frozenDocument []byte

func frozenDrum() physical.PhysicalDrum {
	drum, err := physical.DecodeConfig(frozenDocument)
	if err != nil {
		panic(fmt.Sprintf("drum-v0.2.0.json: %v", err))
	}

	return drum
}

// frozenSpecs is the knob table of v0.2.0, in its order.
var frozenSpecs = []tomparams.Spec{
	tomparams.ParamDiameter:        tomparams.Exp("physicalTom.diameter", "SIZE", "head diameter", "m", 0.16, 0.50, 0.3048, 3),
	tomparams.ParamBatterTension:   tomparams.Exp("physicalTom.batterTension", "B.TUNE", "batter head tension", "N/m", 300, 3500, 1250, 0),
	tomparams.ParamResonantTension: tomparams.Exp("physicalTom.resonantTension", "R.TUNE", "resonant head tension", "N/m", 300, 3500, 1040, 0),
	tomparams.ParamDamping:         tomparams.Exp("physicalTom.damping", "DAMP", "head damping scale", "", 0.25, 4, 1, 2),
	tomparams.ParamStrikeRadius:    tomparams.Lin("physicalTom.strikeRadius", "HIT.R", "strike radius", "", 0, 0.95, 0.30, 2),
	tomparams.ParamStrikeAngle:     tomparams.Lin("physicalTom.strikeAngle", "HIT.A", "strike angle", "°", -180, 180, 0.2*180/math.Pi, 0),
	tomparams.ParamHardness:        tomparams.Lin("physicalTom.hardness", "HARD", "mallet hardness", "", 0, 1, 0.7, 2),
	tomparams.ParamShellDepth:      tomparams.Exp("physicalTom.shellDepth", "DEPTH", "shell depth", "m", 0.05, 0.60, 0.20, 3),
	tomparams.ParamCavityCoupling:  tomparams.Lin("physicalTom.cavityCoupling", "AIR", "cavity coupling", "", 0, 1, 1, 2),
	tomparams.ParamNonlinearity:    tomparams.Lin("physicalTom.nonlinearity", "NLIN", "nonlinear tension amount", "", 0, 2, 1, 2),
	tomparams.ParamPickupRadius:    tomparams.Lin("physicalTom.pickupRadius", "MIC.R", "pickup radius", "", 0, 0.95, 0.32, 2),
	tomparams.ParamPickupAngle:     tomparams.Lin("physicalTom.pickupAngle", "MIC.A", "pickup angle", "°", -180, 180, 0.6*180/math.Pi, 0),
	tomparams.ParamQuality:         tomparams.Choice("physicalTom.quality", "QUAL", "quality tier", []string{"Draft", "Standard", "High"}, 1),
	tomparams.ParamAsymmetry:       tomparams.Lin("physicalTom.asymmetry", "ASYM", "degenerate mode split", "%", 0, 2, 0.4, 2),
	tomparams.ParamAsymmetryAxis:   tomparams.Lin("physicalTom.asymmetryAxis", "AXIS", "tension asymmetry axis", "°", -90, 90, 0, 0),
	tomparams.ParamDampingTilt:     tomparams.Lin("physicalTom.dampingTilt", "D.TILT", "damping frequency tilt", "", 0, 3, 1, 2),
	tomparams.ParamAttackLevel:     tomparams.Lin("physicalTom.attackLevel", "ATK.L", "attack layer level", "", 0, 0.15, 0.05, 3),
	tomparams.ParamAttackTone:      tomparams.Exp("physicalTom.attackTone", "ATK.T", "attack layer centre", "Hz", 500, 8000, 4000, 0),
}

func frozenDefaults() []float64 {
	bank := make([]float64, len(frozenSpecs))
	for at, spec := range frozenSpecs {
		bank[at] = spec.Default
	}

	return bank
}

// frozenConfig is tomparams.Config of v0.2.0 at the neutral DEC position, except that
// the tension coefficients do not follow the head's area. They did not yet when the
// two results were measured.
func frozenConfig(bank []float64) physical.PhysicalDrum {
	value := func(at int) float64 { return frozenSpecs[at].Map(bank[at]) }

	drum := frozenDrum()
	drum.SampleRateHz = renderRateHz

	split := value(tomparams.ParamAsymmetry) / 100
	drum.Batter.TensionAsymmetry.SplitRatio = split
	drum.Resonant.TensionAsymmetry.SplitRatio = split * 0.75

	for _, head := range []struct {
		head    *physical.Head
		tension int
	}{
		{&drum.Batter, tomparams.ParamBatterTension},
		{&drum.Resonant, tomparams.ParamResonantTension},
	} {
		head.head.RadiusM = value(tomparams.ParamDiameter) / 2
		head.head.TensionAsymmetry.PrincipalAxisAngleRad = value(tomparams.ParamAsymmetryAxis) * math.Pi / 180
		retune(head.head, value(head.tension))

		// D.TILT leaves the frequency-independent losses alone.
		tilt := value(tomparams.ParamDampingTilt)
		head.head.Loss1MPerSecond *= tilt
		head.head.Loss2M2PerSecond *= tilt

		for at := range head.head.ModeDecayCorrections {
			head.head.ModeDecayCorrections[at].DecayRatePerSecond *= tilt
		}

		tomparams.ScaleHeadLosses(head.head, value(tomparams.ParamDamping))
	}

	drum.Strike.Radius01 = value(tomparams.ParamStrikeRadius)
	drum.Strike.AngleRad = value(tomparams.ParamStrikeAngle) * math.Pi / 180
	drum.Strike.Hardness01 = value(tomparams.ParamHardness)
	drum.Cavity.DepthM = value(tomparams.ParamShellDepth)
	drum.Cavity.Coupling01 = value(tomparams.ParamCavityCoupling)

	nonlinearity := value(tomparams.ParamNonlinearity)
	drum.Nonlinearity.Enabled = nonlinearity > 0
	drum.Nonlinearity.BatterTensionCoefficientNPerM3 *= nonlinearity
	drum.Nonlinearity.ResonantTensionCoefficientNPerM3 *= nonlinearity

	drum.Attack.LevelRelative = value(tomparams.ParamAttackLevel)
	drum.Attack.CentreHz = value(tomparams.ParamAttackTone)
	drum.Pickup.Radius01 = value(tomparams.ParamPickupRadius)
	drum.Pickup.AngleRad = value(tomparams.ParamPickupAngle) * math.Pi / 180
	drum.Quality = []physical.Quality{
		physical.QualityDraft, physical.QualityStandard, physical.QualityHigh,
	}[int(value(tomparams.ParamQuality))]

	return drum
}

// retune is the rule v0.2.0 tuned by: the losses grew with the wave speed.
func retune(head *physical.Head, tensionNPerM float64) {
	speedRatio := math.Sqrt(tensionNPerM / head.TensionNPerM)
	head.TensionNPerM = tensionNPerM
	head.Loss1MPerSecond *= speedRatio
	head.Loss2M2PerSecond *= speedRatio

	for at := range head.ModeDecayCorrections {
		head.ModeDecayCorrections[at].DecayRatePerSecond *= speedRatio
	}
}
