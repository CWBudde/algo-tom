package tomparams

import (
	"errors"
	"fmt"
	"math"

	"github.com/cwbudde/algo-tom/physical"
)

// The physical Tom's parameters use their own persistence bank, separate from
// the drum machine's procedural Tom table. An application can therefore A/B the
// two models without one reinterpreting or overwriting the other's settings.
//
// Damping takes two controls because it needs two degrees of freedom. DAMP
// scales every loss of the heads at once, and D.TILT redistributes them across
// frequency: at 0 the decay law is flat (every mode rings for the same time,
// which is what the model used to do), at 1 it is the calibrated constant-Q
// law, and above that the high modes die progressively sooner. One knob could
// only ever move the whole envelope up and down, never change its shape, and
// the shape was the defect.
//
// The index constants are the persistence and WASM command addresses: append
// only, never reorder.
const (
	ParamDiameter = iota
	ParamBatterTension
	ParamResonantTension
	ParamDamping
	ParamStrikeRadius
	ParamStrikeAngle
	ParamHardness
	ParamShellDepth
	ParamCavityCoupling
	ParamNonlinearity
	ParamPickupRadius
	ParamPickupAngle
	ParamQuality
	ParamAsymmetry
	ParamAsymmetryAxis
	ParamDampingTilt
	ParamAttackLevel
	ParamAttackTone
)

var specs = []Spec{
	ParamDiameter:        Exp("physicalTom.diameter", "SIZE", "head diameter", "m", 0.16, 0.50, 0.3048, 3),
	ParamBatterTension:   Exp("physicalTom.batterTension", "B.TUNE", "batter head tension", "N/m", 470, 5470, 1953, 0),
	ParamResonantTension: Exp("physicalTom.resonantTension", "R.TUNE", "resonant head tension", "N/m", 470, 5470, 1625, 0),
	ParamDamping:         Exp("physicalTom.damping", "DAMP", "head damping scale", "", 0.25, 4, 1, 2),
	ParamStrikeRadius:    Lin("physicalTom.strikeRadius", "HIT.R", "strike radius", "", 0, 0.95, 0.30, 2),
	ParamStrikeAngle:     Lin("physicalTom.strikeAngle", "HIT.A", "strike angle", "°", -180, 180, 0.2*180/math.Pi, 0),
	ParamHardness:        Lin("physicalTom.hardness", "HARD", "mallet hardness", "", 0, 1, 0.7, 2),
	ParamShellDepth:      Exp("physicalTom.shellDepth", "DEPTH", "shell depth", "m", 0.05, 0.60, 0.20, 3),
	ParamCavityCoupling:  Lin("physicalTom.cavityCoupling", "AIR", "cavity coupling", "", 0, 1, 1, 2),
	ParamNonlinearity:    Lin("physicalTom.nonlinearity", "NLIN", "nonlinear tension amount", "", 0, 2, 1, 2),
	ParamPickupRadius:    Lin("physicalTom.pickupRadius", "MIC.R", "pickup radius", "", 0, 0.95, 0.65, 2),
	ParamPickupAngle:     Lin("physicalTom.pickupAngle", "MIC.A", "pickup angle", "°", -180, 180, 0.6*180/math.Pi, 0),
	ParamQuality:         Choice("physicalTom.quality", "QUAL", "quality tier", []string{"Draft", "Standard", "High"}, 1),
	ParamAsymmetry:       Lin("physicalTom.asymmetry", "ASYM", "degenerate mode split", "%", 0, 2, 0.4, 2),
	ParamAsymmetryAxis:   Lin("physicalTom.asymmetryAxis", "AXIS", "tension asymmetry axis", "°", -90, 90, 0, 0),
	ParamDampingTilt:     Lin("physicalTom.dampingTilt", "D.TILT", "damping frequency tilt", "", 0, 3, 1, 2),
	ParamAttackLevel:     Lin("physicalTom.attackLevel", "ATK.L", "attack layer level", "", 0, 0.04, 0.008, 3),
	ParamAttackTone:      Exp("physicalTom.attackTone", "ATK.T", "attack layer centre", "Hz", 500, 8000, 4000, 0),
}

// Specs returns the descriptor source for the physical Tom editor. Its indices
// are stable persistence and WASM command addresses.
//
// The slice is shared rather than copied, matching the drum engine's own
// accessor: the table is read-only by convention and copying it per call would
// allocate on a path the WASM bridge takes often.
func Specs() []Spec { return specs }

// Defaults is a fresh normalized bank at every knob's default position — the
// shipped drum, and the right starting point for a UI or a fit seed.
func Defaults() []float64 {
	values := make([]float64, len(specs))
	for i, spec := range specs {
		values[i] = spec.Default
	}

	return values
}

// DecayScaleMin defines what the drum machine's persisted per-track decay byte
// means: SetDecay(amount) scales a voice's base decay time by
// DecayScaleMin + amount, i.e. 0.5×–1.5× of the base. Changing it would
// silently reinterpret every existing share link.
const DecayScaleMin = 0.5

// NeutralDecayAmount is the strip DEC position at which the knob contributes
// nothing: DecayScaleMin + amount == 1, so the loss law is left as the
// parameter bank set it. Offline callers that want to fit DAMP alone should
// pass it rather than reaching for a bare 0.5.
const NeutralDecayAmount = 1 - DecayScaleMin

// ErrParamCount reports a normalized bank of the wrong width.
var ErrParamCount = errors.New("physical tom parameter count")

// scaleHeadLosses applies the UI's damping scale and frequency tilt to one
// head's loss law.
//
// The measured (0,1) correction scales with the rest: it is a loss like any
// other, and leaving it fixed would make DAMP and DEC unable to shorten the
// one mode whose length is most audible. It follows the tilt too, because the
// coupling loss it stands for is frequency-dependent in origin.
func scaleHeadLosses(head *physical.Head, lossScale, tilt float64) {
	head.Loss0PerSecond *= lossScale
	head.Loss1MPerSecond *= lossScale * tilt
	head.Loss2M2PerSecond *= lossScale * tilt
	head.RadiationLossPerSecond *= lossScale

	for index := range head.ModeDecayCorrections {
		head.ModeDecayCorrections[index].DecayRatePerSecond *= lossScale * tilt
	}
}

// ScaleHeadLosses multiplies one head's whole loss law by scale, which is
// exactly what DAMP does and nothing else: the frequency tilt is left alone, so
// the shape of the decay across the mode series does not move.
//
// It exists for offline experiments that need to reach outside DAMP's own
// range. A fit that pins DAMP against a bound has said something about the
// bound rather than about the drum, and the only way to tell which is to look
// past it — but widening the shipped spec to find out would move every stored
// preset, since presets hold normalized positions. Applying an extra factor
// here answers the question without touching the product.
//
// Nothing in the engine calls it. If a fitted value ever justifies moving the
// spec, that is a calibration decision with its own migration, not this.
func ScaleHeadLosses(head *physical.Head, scale float64) {
	scaleHeadLosses(head, scale, 1)
}

// Config maps a normalized parameter bank to the SI configuration the physical
// model consumes.
//
// values01 holds one 0..1 knob position per Specs() entry, in the same order;
// decayAmount is the strip DEC position, also 0..1. Both are clamped rather
// than rejected, matching the setter contract everywhere else.
//
// It is exported because it is the *only* correct spelling of this mapping —
// the constant-ζ retune rule, the DAMP/DEC/D.TILT composition and the resonant
// head's reduced asymmetry are all calibration decisions with their own
// evidence. Offline tools that build a configuration from knob positions must
// reuse it, or they measure a different instrument than the one that ships.
func Config(values01 []float64, decayAmount, sampleRateHz float64) (physical.PhysicalDrum, error) {
	if len(values01) != len(specs) {
		return physical.PhysicalDrum{}, fmt.Errorf(
			"%w: got %d, want %d", ErrParamCount,
			len(values01), len(specs),
		)
	}

	value := func(index int) float64 {
		return specs[index].Map(clamp01(values01[index]))
	}

	config := physical.DefaultPhysicalDrum()
	config.SampleRateHz = sampleRateHz

	diameterM := value(ParamDiameter)

	// The tension coefficients are quoted at the default size and Berger's law
	// divides by the head's area, so a smaller head stiffens more for the same
	// deflection. The coupling coefficient already carries the area and is left
	// alone.
	sizeRatio := 2 * config.Batter.RadiusM / diameterM
	areaScale := sizeRatio * sizeRatio

	config.Batter.RadiusM = diameterM / 2
	config.Resonant.RadiusM = diameterM / 2
	// The loss coefficients stay as they are: at a given wavenumber the film loses
	// the same whatever the tension, and the part that does grow with it, radiation,
	// is computed from the tension itself. So a tighter drum rings shorter, as the
	// recorded ones do.
	config.Batter.TensionNPerM = value(ParamBatterTension)
	config.Resonant.TensionNPerM = value(ParamResonantTension)

	// DAMP scales every loss of the heads together, as a pad on them would. What
	// they lose to the air follows from the geometry and is not DAMP's. The strip
	// DEC knob promises a time, 0.5×–1.5× of the drum's own, so it has to divide
	// every loss there is: the heads', the radiation and the cavity's. D.TILT is
	// applied on top and only to the frequency-dependent terms, so it changes the
	// shape of the decay across the mode series rather than its overall level.
	decayScale := DecayScaleMin + clamp01(decayAmount)
	config.AirLoad.RadiationScale /= decayScale
	config.Cavity.LossPerSecond /= decayScale

	lossScale := value(ParamDamping) / decayScale
	tilt := value(ParamDampingTilt)
	scaleHeadLosses(&config.Batter, lossScale, tilt)
	scaleHeadLosses(&config.Resonant, lossScale, tilt)

	config.Strike.Radius01 = value(ParamStrikeRadius)
	config.Strike.AngleRad = value(ParamStrikeAngle) *
		math.Pi / 180
	config.Strike.Hardness01 = value(ParamHardness)
	config.Cavity.DepthM = value(ParamShellDepth)
	config.Cavity.Coupling01 = value(ParamCavityCoupling)

	nonlinearScale := value(ParamNonlinearity)
	config.Nonlinearity.Enabled = nonlinearScale > 0
	config.Nonlinearity.BatterTensionCoefficientNPerM3 *= nonlinearScale * areaScale
	config.Nonlinearity.ResonantTensionCoefficientNPerM3 *= nonlinearScale * areaScale

	config.Attack.LevelRelative = value(ParamAttackLevel)
	config.Attack.CentreHz = value(ParamAttackTone)
	// Nothing to do for the layer's decay: it is derived from the batter head's
	// loss law, which scaleHeadLosses has already scaled. So DAMP, the strip DEC
	// and D.TILT all reach the attack for free, and D.TILT now genuinely applies
	// to it — three bands at different rates are a shape to tilt, where the single
	// band this replaced was not.

	config.Pickup.Radius01 = value(ParamPickupRadius)
	config.Pickup.AngleRad = value(ParamPickupAngle) *
		math.Pi / 180

	splitRatio := value(ParamAsymmetry) / 100
	asymmetryAxis := value(ParamAsymmetryAxis) *
		math.Pi / 180
	config.Batter.TensionAsymmetry.SplitRatio = splitRatio
	config.Batter.TensionAsymmetry.PrincipalAxisAngleRad = asymmetryAxis
	// The thinner resonant head keeps a slightly smaller default departure,
	// while the UI presents one comprehensible "amount" for the instrument.
	config.Resonant.TensionAsymmetry.SplitRatio = splitRatio * 0.75
	config.Resonant.TensionAsymmetry.PrincipalAxisAngleRad = asymmetryAxis

	switch int(value(ParamQuality)) {
	case 0:
		config.Quality = physical.QualityDraft
	case 1:
		config.Quality = physical.QualityStandard
	case 2:
		config.Quality = physical.QualityHigh
	}

	return config, nil
}
