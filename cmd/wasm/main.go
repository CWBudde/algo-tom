//go:build js && wasm

// Command wasm registers the AlgoTom API on the worker's global scope.
//
// It serves two workers from one binary. The audio worker holds the live
// DoubleHead and calls only the short methods — trigger, render, setParam. The
// analysis worker runs extract, explain, decayTrace, spectrum and the sweep
// loop, every one of which is FFT-heavy and would stall the audio if it shared
// a runtime with it. Go's js/wasm is single-threaded, so the concurrency comes
// from two runtime instances of the same module rather than from goroutines,
// and each simply ignores the half of the API it does not use.
//
// Everything crossing the boundary is either a number, a Float32Array, or a
// JSON string. Audio is Float32Array because that is what Web Audio and the
// WAV decoder both already hold, and the conversion is exact in both
// directions for anything that came out of a PCM file. Structures are JSON
// because the alternative is a hand-written mirror of thirty Go types on the
// TypeScript side, which is the drift this repository generates tomParams to
// avoid.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"syscall/js"
	"unsafe"

	"github.com/cwbudde/algo-tom/physical"
	"github.com/cwbudde/algo-tom/physical/match"
	"github.com/cwbudde/algo-tom/tomparams"
)

const (
	// defaultSampleRate is used when init() is called without a usable rate.
	defaultSampleRate = 48000.0

	// maxRenderSamples caps one render() call. The worklet asks for
	// 512-sample chunks, so this is a generous ceiling that still stops a
	// hostile or buggy caller requesting an unbounded allocation.
	maxRenderSamples = 65536

	// maxOfflineSeconds caps renderOffline. Long enough for any tail the
	// objective's own 2 s analysis window can see, and short enough that a
	// mistyped argument cannot allocate gigabytes.
	maxOfflineSeconds = 10

	// maxAnalysisSamples caps a signal handed to the analysis entry points.
	// Ten minutes at 96 kHz; a reference recording of a single drum hit is
	// three orders of magnitude below it.
	maxAnalysisSamples = 57_600_000
)

var (
	voice        *physical.DoubleHead
	params       []float64
	decayAmount  = tomparams.NeutralDecayAmount
	sampleRateHz = defaultSampleRate

	funcs []js.Func

	// warnedBeforeInit gates the "API used before init" console warning so a
	// burst of early calls logs once instead of spamming.
	warnedBeforeInit bool
	// warnedBadArg does the same for calls made with missing or wrong-typed
	// JS arguments.
	warnedBadArg bool

	// Persistent render buffers, grown on demand — render() is called for
	// every audio chunk, so per-call allocation would churn both GCs.
	renderBuf []float64
	copyBuf   []float32
	jsBytes   js.Value // Uint8Array over the same allocation as jsFloats
	jsFloats  js.Value // Float32Array returned to the caller
)

func main() {
	api := js.Global().Get("Object").New()

	registerModel(api)
	registerConfig(api)
	registerIntrospection(api)
	registerMatching(api)

	js.Global().Set("AlgoTom", api)

	select {} // keep the Go runtime alive
}

// registerModel is the audio worker's half: the live voice, and nothing that
// takes longer than a buffer.
func registerModel(api js.Value) {
	api.Set("init", export(func(args []js.Value) any {
		rate := defaultSampleRate

		if len(args) > 0 {
			if given, ok := argFloat(args, 0, "init"); ok && given > 0 {
				rate = given
			}
		}

		sampleRateHz = rate
		params = tomparams.Defaults()
		decayAmount = tomparams.NeutralDecayAmount

		config, err := tomparams.Config(params, decayAmount, sampleRateHz)
		if err != nil {
			return fail("init", err)
		}

		model, err := physical.NewDoubleHead(config)
		if err != nil {
			return fail("init", err)
		}

		voice = model

		return js.Null()
	}))

	api.Set("trigger", export(func(args []js.Value) any {
		if !ready() {
			return js.Null()
		}

		velocity, ok := argFloat(args, 0, "trigger")
		if !ok {
			return js.Null()
		}

		// Clamped rather than rejected, matching the setter contract
		// everywhere else and the drum machine's own voice wrapper.
		if err := voice.Trigger(clamp01(velocity)); err != nil {
			return fail("trigger", err)
		}

		return js.Null()
	}))

	api.Set("reset", export(func([]js.Value) any {
		if !ready() {
			return js.Null()
		}

		voice.Reset()

		return js.Null()
	}))

	api.Set("isActive", export(func([]js.Value) any {
		return ready() && voice.IsActive()
	}))

	api.Set("render", export(func(args []js.Value) any {
		if !ready() {
			return js.Global().Get("Float32Array").New(0)
		}

		sampleCount, ok := argInt(args, 0, "render")
		if !ok || sampleCount <= 0 {
			return js.Global().Get("Float32Array").New(0)
		}

		if sampleCount > maxRenderSamples {
			sampleCount = maxRenderSamples
		}

		ensureRenderBuffers(sampleCount)

		buf := renderBuf[:sampleCount]
		voice.Render(buf)

		return toFloat32Array(buf)
	}))
}

// registerConfig is the parameter bank and the SI configuration, in both
// directions. The demo lets a user drive the model from either, which is the
// whole reason param() exists here and has no counterpart in algo-drum: there,
// the UI owns the knob positions; here, an SI edit can move them.
func registerConfig(api js.Value) {
	api.Set("paramCount", export(func([]js.Value) any {
		return len(tomparams.Specs())
	}))

	api.Set("paramSpecsJSON", export(func([]js.Value) any {
		return marshal("paramSpecsJSON", specTable())
	}))

	api.Set("setParam", export(func(args []js.Value) any {
		if !ready() {
			return js.Null()
		}

		index, indexOK := argInt(args, 0, "setParam")
		value, valueOK := argFloat(args, 1, "setParam")

		if !indexOK || !valueOK || index < 0 || index >= len(params) {
			warnBadArg("setParam")

			return js.Null()
		}

		return applyParams("setParam", func() { params[index] = clamp01(value) })
	}))

	api.Set("param", export(func(args []js.Value) any {
		index, ok := argInt(args, 0, "param")
		if !ok || index < 0 || index >= len(params) {
			warnBadArg("param")

			return math.NaN()
		}

		return params[index]
	}))

	api.Set("setParams", export(func(args []js.Value) any {
		if !ready() {
			return js.Null()
		}

		values, ok := argFloat32Slice(args, 0, "setParams")
		if !ok || len(values) != len(params) {
			warnBadArg("setParams")

			return js.Null()
		}

		return applyParams("setParams", func() {
			for index, value := range values {
				params[index] = clamp01(value)
			}
		})
	}))

	api.Set("params", export(func([]js.Value) any {
		return toFloat32Array(params)
	}))

	api.Set("setDecay", export(func(args []js.Value) any {
		if !ready() {
			return js.Null()
		}

		amount, ok := argFloat(args, 0, "setDecay")
		if !ok {
			return js.Null()
		}

		return applyParams("setDecay", func() { decayAmount = clamp01(amount) })
	}))

	api.Set("configJSON", export(func([]js.Value) any {
		if !ready() {
			return js.Null()
		}

		encoded, err := physical.EncodeConfig(voice.Config())
		if err != nil {
			return fail("configJSON", err)
		}

		return string(encoded)
	}))

	api.Set("setConfigJSON", export(func(args []js.Value) any {
		if !ready() {
			return js.Null()
		}

		source, ok := argString(args, 0, "setConfigJSON")
		if !ok {
			return js.Null()
		}

		config, err := physical.DecodeConfig([]byte(source))
		if err != nil {
			return fail("setConfigJSON", err)
		}

		// The rate is the audio graph's, not the document's: a config pasted
		// from an offline tool carries whatever rate it was fitted at, and
		// honouring it here would render the wrong drum into a 48 kHz worklet.
		config.SampleRateHz = sampleRateHz

		if err := voice.Reconfigure(config); err != nil {
			return fail("setConfigJSON", err)
		}

		// The knob bank no longer describes the model. Saying so is the point:
		// an SI edit can reach places no knob can, and a UI that kept showing
		// the old positions as if they were current would be lying about which
		// drum is sounding.
		return js.Null()
	}))

	api.Set("validateJSON", export(func(args []js.Value) any {
		source, ok := argString(args, 0, "validateJSON")
		if !ok {
			return "validateJSON: missing configuration"
		}

		config, err := physical.DecodeConfig([]byte(source))
		if err != nil {
			return err.Error()
		}

		if err := config.Validate(); err != nil {
			return err.Error()
		}

		return js.Null()
	}))

	api.Set("renderOffline", export(func(args []js.Value) any {
		if !ready() {
			return js.Global().Get("Float32Array").New(0)
		}

		seconds, secondsOK := argFloat(args, 0, "renderOffline")
		velocity, velocityOK := argFloat(args, 1, "renderOffline")

		if !secondsOK || !velocityOK || seconds <= 0 {
			warnBadArg("renderOffline")

			return js.Global().Get("Float32Array").New(0)
		}

		seconds = min(seconds, maxOfflineSeconds)

		// A fresh model, so the live voice's ringing tail is neither heard in
		// the analysis nor cut short by it. This is what makes it safe for the
		// analysis worker to call while the audio worker is playing — they are
		// separate runtimes, and within this one it is still a separate drum.
		//
		// Built from the live configuration and not from the knob bank: after
		// setConfigJSON the two are different drums, and the one to analyse is
		// the one that sounds.
		offline, err := physical.NewDoubleHead(voice.Config())
		if err != nil {
			return fail("renderOffline", err)
		}

		if err := offline.Trigger(clamp01(velocity)); err != nil {
			return fail("renderOffline", err)
		}

		samples := make([]float64, int(seconds*sampleRateHz))
		offline.Render(samples)

		return toFloat32Array(samples)
	}))
}

// registerIntrospection exposes what the model knows about itself: the mode
// banks, the cavity ladder, the coupling table, the last contact, and the
// offline continuous-time response. All of it is already computed and
// accessible; none of it had anywhere to be displayed before.
func registerIntrospection(api js.Value) {
	api.Set("modesJSON", export(func([]js.Value) any {
		if !ready() {
			return js.Null()
		}

		type headModes struct {
			ModeCount int             `json:"modeCount"`
			Modes     []physical.Mode `json:"modes"`
		}

		report := struct {
			Batter   headModes `json:"batter"`
			Resonant headModes `json:"resonant"`
		}{}

		report.Batter.ModeCount = voice.BatterModeCount()
		for index := range voice.BatterModeCount() {
			if mode, ok := voice.BatterMode(index); ok {
				report.Batter.Modes = append(report.Batter.Modes, mode)
			}
		}

		report.Resonant.ModeCount = voice.ResonantModeCount()
		for index := range voice.ResonantModeCount() {
			if mode, ok := voice.ResonantMode(index); ok {
				report.Resonant.Modes = append(report.Resonant.Modes, mode)
			}
		}

		return marshal("modesJSON", report)
	}))

	api.Set("cavityJSON", export(func([]js.Value) any {
		if !ready() {
			return js.Null()
		}

		report := struct {
			ModeCount            int                   `json:"modeCount"`
			VolumeM3             float64               `json:"volumeM3"`
			BulkStiffnessPaPerM3 float64               `json:"bulkStiffnessPaPerM3"`
			Modes                []physical.CavityMode `json:"modes"`
		}{
			ModeCount:            voice.CavityModeCount(),
			VolumeM3:             voice.CavityVolumeM3(),
			BulkStiffnessPaPerM3: voice.CavityBulkStiffnessPaPerM3(),
		}

		for index := range voice.CavityModeCount() {
			if mode, ok := voice.CavityMode(index); ok {
				report.Modes = append(report.Modes, mode)
			}
		}

		return marshal("cavityJSON", report)
	}))

	api.Set("couplingJSON", export(func([]js.Value) any {
		if !ready() {
			return js.Null()
		}

		return marshal("couplingJSON", struct {
			CoefficientCount int     `json:"coefficientCount"`
			ChannelCount     int     `json:"channelCount"`
			PumpModes        []int   `json:"pumpModes"`
			WorstForceHz     float64 `json:"worstForceHz"`
		}{
			CoefficientCount: voice.CouplingCoefficientCount(),
			ChannelCount:     voice.CouplingChannelCount(),
			PumpModes:        voice.CouplingPumpModes(),
			WorstForceHz:     voice.CouplingWorstForceHz(),
		})
	}))

	// A strike measured on a fresh drum, like renderOffline and for a second
	// reason as well: the runtime that answers questions is not the one that
	// plays, so its own voice has never been struck.
	api.Set("contactJSON", export(func(args []js.Value) any {
		if !ready() {
			return js.Null()
		}

		velocity, ok := argFloat(args, 0, "contactJSON")
		if !ok {
			return js.Null()
		}

		report, err := physical.MeasureStrike(voice.Config(), clamp01(velocity))
		if err != nil {
			return fail("contactJSON", err)
		}

		metrics := report.Contact

		return marshal("contactJSON", struct {
			PulseSamples     int     `json:"pulseSamples"`
			FirstLobeSeconds float64 `json:"firstLobeSeconds"`
			DwellSeconds     float64 `json:"dwellSeconds"`
			TouchCount       int     `json:"touchCount"`
			PeakForceN       float64 `json:"peakForceN"`
			ImpulseNS        float64 `json:"impulseNS"`
			// DivergedSteps counts the samples of this strike whose coupled
			// fixed point was abandoned and re-solved without the coupling.
			// Zero on everything the knobs reach by default; an SI document
			// can describe a drum that is struck too hard for the step.
			DivergedSteps uint64 `json:"divergedSteps"`
		}{
			PulseSamples:     report.PulseSamples,
			FirstLobeSeconds: metrics.FirstLobeSeconds,
			DwellSeconds:     metrics.DwellSeconds,
			TouchCount:       metrics.TouchCount,
			PeakForceN:       metrics.PeakForceN,
			ImpulseNS:        metrics.ImpulseNS,
			DivergedSteps:    report.CouplingDivergedSteps,
		})
	}))

	api.Set("frequencyResponseJSON", export(func(args []js.Value) any {
		if !ready() {
			return js.Null()
		}

		points, pointsOK := argInt(args, 0, "frequencyResponseJSON")
		lowHz, lowOK := argFloat(args, 1, "frequencyResponseJSON")
		highHz, highOK := argFloat(args, 2, "frequencyResponseJSON")

		if !pointsOK || !lowOK || !highOK ||
			points < 2 || points > 4096 || lowHz <= 0 || highHz <= lowHz {
			warnBadArg("frequencyResponseJSON")

			return js.Null()
		}

		nyquist := sampleRateHz / 2
		highHz = min(highHz, nyquist*0.999)

		type point struct {
			FrequencyHz         float64 `json:"frequencyHz"`
			RadiatedMagnitude   float64 `json:"radiatedMagnitude"`
			RadiatedPhaseRad    float64 `json:"radiatedPhaseRad"`
			BatterMagnitude     float64 `json:"batterMagnitude"`
			ResonantMagnitude   float64 `json:"resonantMagnitude"`
			CavityPressureMagPa float64 `json:"cavityPressureMagnitudePa"`
		}

		// Logarithmic, because the response is a mode series and the ear reads
		// it as one: a linear sweep spends most of its points above the modes
		// it was drawn to show.
		ratio := math.Pow(highHz/lowHz, 1/float64(points-1))

		curve := make([]point, 0, points)

		for index := range points {
			frequency := lowHz * math.Pow(ratio, float64(index))

			response, err := voice.ReferenceFrequencyResponse(frequency)
			if err != nil {
				// A frequency the solve refuses is skipped rather than
				// reported as zero: an absent point draws as a gap, and a
				// zero draws as a notch the drum does not have.
				continue
			}

			curve = append(curve, point{
				FrequencyHz:         frequency,
				RadiatedMagnitude:   magnitude(response.RawRadiated),
				RadiatedPhaseRad:    phase(response.RawRadiated),
				BatterMagnitude:     magnitude(response.BatterRawRadiated),
				ResonantMagnitude:   magnitude(response.ResonantRawRadiated),
				CavityPressureMagPa: magnitude(response.CavityPressurePa),
			})
		}

		return marshal("frequencyResponseJSON", curve)
	}))
}

// registerMatching is the analysis worker's half. Every entry point here runs
// the same code cmd/fit-physical scores with — see the package comment on
// physical/match/explore.go for why that is not negotiable.
func registerMatching(api js.Value) {
	api.Set("defaultOptionsJSON", export(func([]js.Value) any {
		return marshal("defaultOptionsJSON", match.DefaultOptions())
	}))

	api.Set("defaultWeightsJSON", export(func([]js.Value) any {
		return marshal("defaultWeightsJSON", match.DefaultWeights())
	}))

	api.Set("adoptionGatesJSON", export(func([]js.Value) any {
		return marshal("adoptionGatesJSON", match.AdoptionGates())
	}))

	api.Set("decodeReference", export(func(args []js.Value) any {
		encoded, encodedOK := argByteSlice(args, 0, "decodeReference")
		channel, channelOK := argString(args, 1, "decodeReference")

		if !encodedOK || !channelOK {
			return js.Null()
		}

		reference, err := match.DecodeReference(bytes.NewReader(encoded), match.Channel(channel))
		if err != nil {
			return fail("decodeReference", err)
		}

		result := js.Global().Get("Object").New()
		result.Set("sampleRateHz", reference.SampleRateHz)
		result.Set("channels", reference.Channels)
		result.Set("bitDepth", reference.BitDepth)
		result.Set("channelDelaySamples", reference.ChannelDelaySamples)
		result.Set("channelCorrelation", reference.ChannelCorrelation)
		result.Set("samples", toFloat32Array(reference.Samples))

		return result
	}))

	api.Set("extract", export(func(args []js.Value) any {
		samples, rate, options, ok := analysisArgs(args, "extract")
		if !ok {
			return js.Null()
		}

		features, err := match.Extract(samples, rate, options)
		if err != nil {
			return fail("extract", err)
		}

		return marshal("extract", features)
	}))

	api.Set("distance", export(func(args []js.Value) any {
		reference, candidate, weights, ok := scoringArgs(args, "distance")
		if !ok {
			return js.Null()
		}

		return marshal("distance", match.Distance(reference, candidate, weights))
	}))

	// The nine bars, ready to draw. Deliberately not left to the caller: Terms
	// is keyed by unit and Weights by term name, so the obvious object-wise
	// division in JavaScript yields undefined nine times over and a chart of
	// blanks. See match.OverGates.
	api.Set("overGates", export(func(args []js.Value) any {
		var terms match.Terms

		source, ok := argString(args, 0, "overGates")
		if !ok {
			warnBadArg("overGates")

			return js.Null()
		}

		if err := json.Unmarshal([]byte(source), &terms); err != nil {
			return fail("overGates", err)
		}

		weights := match.DefaultWeights()

		if given, ok := argString(args, 1, "overGates"); ok && given != "" {
			if err := json.Unmarshal([]byte(given), &weights); err != nil {
				return fail("overGates", err)
			}
		}

		return marshal("overGates", match.OverGates(terms, weights))
	}))

	api.Set("explain", export(func(args []js.Value) any {
		reference, candidate, weights, ok := scoringArgs(args, "explain")
		if !ok {
			return js.Null()
		}

		return marshal("explain", match.Explain(reference, candidate, weights))
	}))

	api.Set("decayTrace", export(func(args []js.Value) any {
		samples, rate, options, ok := analysisArgs(args, "decayTrace")
		if !ok {
			return js.Null()
		}

		frequency, frequencyOK := argFloat(args, 3, "decayTrace")
		if !frequencyOK {
			return js.Null()
		}

		trace, err := match.DecayTrace(samples, rate, options, frequency)
		if err != nil {
			return fail("decayTrace", err)
		}

		return marshal("decayTrace", trace)
	}))

	api.Set("spectrum", export(func(args []js.Value) any {
		samples, rate, options, ok := analysisArgs(args, "spectrum")
		if !ok {
			return js.Null()
		}

		offset, offsetOK := argFloat(args, 3, "spectrum")
		window, windowOK := argFloat(args, 4, "spectrum")

		if !offsetOK || !windowOK {
			return js.Null()
		}

		result, err := match.Spectrum(samples, rate, options, offset, window)
		if err != nil {
			return fail("spectrum", err)
		}

		return marshal("spectrum", result)
	}))
}

// paramSpec is the JSON shape of one knob. It mirrors what cmd/gen-tomparams
// emits, so a caller can use either source and get the same fields — the
// generated table for the synchronous mount, this for a runtime check that the
// two still agree.
type paramSpec struct {
	ID      string   `json:"id"`
	Label   string   `json:"label"`
	Name    string   `json:"name"`
	Unit    string   `json:"unit"`
	Choices []string `json:"choices,omitempty"`
	Kind    string   `json:"kind"`
	Min     float64  `json:"min"`
	Max     float64  `json:"max"`
	Shipped float64  `json:"shipped"`
	Default float64  `json:"default"`
	Digits  int      `json:"digits"`
}

func specTable() []paramSpec {
	specs := tomparams.Specs()
	table := make([]paramSpec, len(specs))

	for index, spec := range specs {
		table[index] = paramSpec{
			ID: spec.ID, Label: spec.Label, Name: spec.Name, Unit: spec.Unit,
			Choices: spec.Choices, Kind: spec.Kind.String(),
			Min: spec.Min, Max: spec.Max, Shipped: spec.Shipped,
			Default: spec.Default, Digits: spec.Digits,
		}
	}

	return table
}

// applyParams runs a mutation of the bank — or of the DEC position, which is
// the same state as far as the mapping is concerned — and reconfigures the
// model, undoing the mutation if the result is not a drum the model accepts.
//
// The rollback matters more here than it looks: Reconfigure replaces the whole
// model, so a rejected configuration must leave the bank describing the model
// that is still sounding, or the next edit would be applied on top of a
// position the voice never took.
func applyParams(name string, mutate func()) any {
	previousParams := append([]float64(nil), params...)
	previousDecay := decayAmount

	mutate()

	config, err := tomparams.Config(params, decayAmount, sampleRateHz)
	if err == nil {
		err = voice.Reconfigure(config)
	}

	if err != nil {
		params, decayAmount = previousParams, previousDecay

		return fail(name, err)
	}

	return js.Null()
}

// analysisArgs reads the (samples, sampleRateHz, optionsJSON) prefix every
// analysis entry point takes. An empty options string means the defaults, which
// is what a caller that has no opinion should send.
func analysisArgs(args []js.Value, name string) ([]float64, float64, match.Options, bool) {
	samples, samplesOK := argFloat32Slice(args, 0, name)
	rate, rateOK := argFloat(args, 1, name)

	if !samplesOK || !rateOK || rate <= 0 || len(samples) == 0 {
		warnBadArg(name)

		return nil, 0, match.Options{}, false
	}

	if len(samples) > maxAnalysisSamples {
		warnBadArg(name)

		return nil, 0, match.Options{}, false
	}

	options := match.DefaultOptions()

	if source, ok := argString(args, 2, name); ok && source != "" {
		// Unmarshalled *onto* the defaults rather than into a zero value, so a
		// caller may send only the fields it means to change. A zero Options is
		// not a valid Options — validate refuses it — so the alternative would
		// force every caller to round-trip the whole struct.
		if err := json.Unmarshal([]byte(source), &options); err != nil {
			fail(name, err)

			return nil, 0, match.Options{}, false
		}
	}

	return samples, rate, options, true
}

// scoringArgs reads the (referenceJSON, candidateJSON, weightsJSON) triple the
// two scoring entry points take.
func scoringArgs(args []js.Value, name string) (match.Features, match.Features, match.Weights, bool) {
	var reference, candidate match.Features

	referenceSource, referenceOK := argString(args, 0, name)
	candidateSource, candidateOK := argString(args, 1, name)

	if !referenceOK || !candidateOK {
		return reference, candidate, match.Weights{}, false
	}

	if err := json.Unmarshal([]byte(referenceSource), &reference); err != nil {
		fail(name, fmt.Errorf("reference: %w", err))

		return reference, candidate, match.Weights{}, false
	}

	if err := json.Unmarshal([]byte(candidateSource), &candidate); err != nil {
		fail(name, fmt.Errorf("candidate: %w", err))

		return reference, candidate, match.Weights{}, false
	}

	weights := match.DefaultWeights()

	if source, ok := argString(args, 2, name); ok && source != "" {
		if err := json.Unmarshal([]byte(source), &weights); err != nil {
			fail(name, err)

			return reference, candidate, match.Weights{}, false
		}
	}

	return reference, candidate, weights, true
}

// ready reports whether init has run, logging a single warning the first time
// the API is used too early instead of silently ignoring the call.
func ready() bool {
	if voice != nil {
		return true
	}

	if !warnedBeforeInit {
		warnedBeforeInit = true

		println("algo-tom: API called before init — call ignored")
	}

	return false
}

// fail logs an error and returns it to the caller as a string, so a JS caller
// can distinguish "worked" (null) from "refused, and here is why".
func fail(name string, err error) any {
	message := name + ": " + err.Error()

	println("algo-tom:", message)

	return message
}

// warnBadArg logs a single warning the first time the API is called with a
// missing or wrong-typed argument. JS is untyped at the call site, so a bad
// argument must never reach syscall/js conversions like Float() or Bool():
// those panic, which would tear down the whole runtime.
func warnBadArg(name string) {
	if warnedBadArg {
		return
	}

	warnedBadArg = true

	println("algo-tom:", name, "called with an invalid argument — call ignored")
}

// argFloat reads a finite number from args[i], reporting false (and warning
// once) when the argument is missing, not a number, or NaN/Inf.
func argFloat(args []js.Value, i int, name string) (float64, bool) {
	if i >= len(args) || args[i].Type() != js.TypeNumber {
		warnBadArg(name)

		return 0, false
	}

	val := args[i].Float()
	if math.IsNaN(val) || math.IsInf(val, 0) {
		warnBadArg(name)

		return 0, false
	}

	return val, true
}

// argInt reads an integer from args[i] with the same guarantees as argFloat,
// additionally rejecting values that do not fit in an int32 and values with a
// fractional part. Truncating (7.9 -> 7) would silently reinterpret a caller
// bug as a valid index or sample count.
func argInt(args []js.Value, i int, name string) (int, bool) {
	val, ok := argFloat(args, i, name)
	if !ok {
		return 0, false
	}

	if val > math.MaxInt32 || val < math.MinInt32 || math.Trunc(val) != val {
		warnBadArg(name)

		return 0, false
	}

	return int(val), true
}

// argString reads a string from args[i]. Unlike the numeric readers this does
// not warn on absence: several call sites treat a missing options document as
// "use the defaults", which is a legitimate call rather than a mistake.
func argString(args []js.Value, i int, _ string) (string, bool) {
	if i >= len(args) || args[i].Type() != js.TypeString {
		return "", false
	}

	return args[i].String(), true
}

// argFloat32Slice reads a Float32Array into a Go slice of float64.
//
// Float32 is the exchange format for audio throughout: it is what Web Audio
// hands out and what the WAV decoder already holds, so nothing is lost coming
// from a PCM file, and one bulk CopyBytesToGo replaces a SetIndex per sample.
func argFloat32Slice(args []js.Value, i int, name string) ([]float64, bool) {
	if i >= len(args) || args[i].IsNull() || args[i].IsUndefined() {
		warnBadArg(name)

		return nil, false
	}

	value := args[i]
	if value.Get("constructor").Get("name").String() != "Float32Array" {
		warnBadArg(name)

		return nil, false
	}

	count := value.Get("length").Int()
	if count < 0 {
		warnBadArg(name)

		return nil, false
	}

	raw := make([]float32, count)
	if count > 0 {
		view := js.Global().Get("Uint8Array").New(
			value.Get("buffer"), value.Get("byteOffset"), value.Get("byteLength"),
		)
		js.CopyBytesToGo(unsafe.Slice((*byte)(unsafe.Pointer(&raw[0])), count*4), view)
	}

	out := make([]float64, count)
	for index, sample := range raw {
		out[index] = float64(sample)
	}

	return out, true
}

// argByteSlice reads a Uint8Array — an encoded WAV file, as a File or fetch
// gives it — into a Go byte slice.
func argByteSlice(args []js.Value, i int, name string) ([]byte, bool) {
	if i >= len(args) || args[i].IsNull() || args[i].IsUndefined() {
		warnBadArg(name)

		return nil, false
	}

	value := args[i]
	if value.Get("constructor").Get("name").String() != "Uint8Array" {
		warnBadArg(name)

		return nil, false
	}

	out := make([]byte, value.Get("length").Int())
	js.CopyBytesToGo(out, value)

	return out, true
}

// toFloat32Array copies a Go float64 slice out as a Float32Array, through the
// persistent buffers so a per-chunk render does not allocate.
func toFloat32Array(values []float64) js.Value {
	if len(values) == 0 {
		return js.Global().Get("Float32Array").New(0)
	}

	ensureRenderBuffers(len(values))

	narrowed := copyBuf[:len(values)]
	for index, value := range values {
		narrowed[index] = float32(value)
	}

	// One bulk copy across the boundary instead of one SetIndex per sample.
	js.CopyBytesToJS(jsBytes,
		unsafe.Slice((*byte)(unsafe.Pointer(&narrowed[0])), len(narrowed)*4))

	// A copy rather than a view: the caller may hold it across the next render,
	// and subarray would alias the buffer this is about to overwrite.
	return jsFloats.Call("slice", 0, len(values))
}

// ensureRenderBuffers grows the shared Go and JS buffers to hold at least
// sampleCount samples.
func ensureRenderBuffers(sampleCount int) {
	if sampleCount <= len(renderBuf) {
		return
	}

	renderBuf = make([]float64, sampleCount)
	copyBuf = make([]float32, sampleCount)
	arrayBuf := js.Global().Get("ArrayBuffer").New(sampleCount * 4)
	jsBytes = js.Global().Get("Uint8Array").New(arrayBuf)
	jsFloats = js.Global().Get("Float32Array").New(arrayBuf)
}

// marshal renders a value as JSON, returning the error text on failure so a
// caller sees a message rather than a silent null.
func marshal(name string, value any) any {
	encoded, err := json.Marshal(value)
	if err != nil {
		return fail(name, err)
	}

	return string(encoded)
}

func magnitude(value complex128) float64 {
	return math.Hypot(real(value), imag(value))
}

func phase(value complex128) float64 {
	return math.Atan2(imag(value), real(value))
}

// clamp01 matches tomparams' own contract: a non-finite value is rejected to
// zero rather than clamped, so +Inf does not read as "the knob is at maximum".
func clamp01(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}

	return min(max(v, 0), 1)
}

func export(fn func([]js.Value) any) js.Func {
	f := js.FuncOf(func(_ js.Value, args []js.Value) any {
		return fn(args)
	})
	funcs = append(funcs, f)

	return f
}
