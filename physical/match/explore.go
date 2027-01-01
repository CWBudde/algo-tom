package match

// The exploration surface: what a caller needs to *draw* the objective rather
// than only to evaluate it.
//
// Everything here is a wrapper over the code a fit already runs, and that is the
// whole point. A demo whose spectrum came from its own FFT, or whose decay curve
// came from its own envelope, would be drawing something other than what the
// objective scored — and it would look right, because both would be plausible
// pictures of the same recording. Nothing in this file re-derives a measurement;
// each function runs the shipped path and returns what that path already
// computed and threw away.
//
// None of it is on any fit's hot path.

import (
	"fmt"
	"math"
	"slices"
)

// Explanation is Distance's working, kept.
//
// Terms is the score itself, field-for-field what Distance returns for the same
// three arguments — TestExplainAgreesWithDistance pins that, and the two share
// one implementation so it cannot drift. The rest is the partial identification
// the score was computed from, which Distance discards.
type Explanation struct {
	Terms Terms `json:"terms"`

	// Pairs is the matched set, in the order the greedy match claimed them:
	// closest first, not frequency order. Each entry indexes both sides'
	// Features.Partials.
	Pairs []Pair `json:"pairs"`

	// UnmatchedRefIndices are the reference partials no candidate accounts
	// for. Their audibility share is Terms.Unmatched, and they are what the
	// three partial terms are blended against a penalty for.
	UnmatchedRefIndices []int `json:"unmatchedRefIndices"`

	// SpuriousCandIndices are candidate partials with no reference counterpart
	// that lie *inside* the reference's own frequency span, and so are charged
	// as Terms.Spurious.
	SpuriousCandIndices []int `json:"spuriousCandIndices"`

	// UnclaimedOutsideBandIndices are candidate partials with no counterpart
	// that lie above or below every reference partial. They are deliberately
	// *not* charged as spurious: out there the reference's own detection is
	// unproven — a room recording's noise floor hides modes a model
	// legitimately has — so they are left to the spectral envelope, on
	// evidence. Reported separately because "invented" and "unjudged" are
	// different claims and a picture that merged them would be making the
	// stronger one for free.
	UnclaimedOutsideBandIndices []int `json:"unclaimedOutsideBandIndices"`

	// BandErrorsDB is candidate minus reference for each window of the reference and
	// each band, as Terms.SpectralEnvelope compares them: with the noise of the
	// reference added to the candidate. Subtracting the two sides' BandDB would draw an
	// error the score does not charge.
	BandErrorsDB [][]float64 `json:"bandErrorsDB"`
}

// Pair is one reference partial identified with one candidate partial, with the
// three per-partial errors the corresponding terms are aggregated from.
//
// The errors are per pair and untrimmed. Terms.PartialFrequency and its two
// siblings are a *trimmed* RMS over these — the worst fifth is dropped — so
// summing this column will not reproduce the term, and is not meant to.
type Pair struct {
	RefIndex  int `json:"refIndex"`
	CandIndex int `json:"candIndex"`

	// CentsError is |1200*log2(cand/ref)|, always non-negative: the match is
	// made on distance, and the sign was never computed.
	CentsError float64 `json:"centsError"`
	// LevelErrorDB is candidate minus reference, in dB relative to each side's
	// own strongest partial. Signed, so a candidate too quiet reads negative.
	LevelErrorDB float64 `json:"levelErrorDB"`
	// DecayLogRatio is ln(T60_ref / T60_candidate), signed: positive means the
	// candidate rings shorter. Zero when either side's fit did not converge on
	// a decay, which is also how the decay term treats it.
	DecayLogRatio float64 `json:"decayLogRatio"`
}

// Explain scores a candidate exactly as Distance does, and additionally reports
// which candidate partial was identified with which reference partial.
//
// It is the same computation: Explain and Distance call one shared body, so
// Explain(...).Terms is Distance(...) and cannot become something else.
func Explain(reference, candidate Features, weights Weights) Explanation {
	terms, pairs, usedRef, usedCand := distance(reference, candidate, weights)

	explanation := Explanation{
		Terms: terms,
		Pairs: make([]Pair, 0, len(pairs)),
	}

	for window := range reference.Windows {
		errors, _ := BandErrors(reference, candidate, window)
		explanation.BandErrorsDB = append(explanation.BandErrorsDB, errors)
	}

	for _, matched := range pairs {
		explanation.Pairs = append(explanation.Pairs, Pair{
			RefIndex:      matched.refIndex,
			CandIndex:     matched.candIndex,
			CentsError:    matched.cents,
			LevelErrorDB:  matched.candidate.LevelDB - matched.reference.LevelDB,
			DecayLogRatio: decayLogRatio(matched.reference.T60Seconds, matched.candidate.T60Seconds),
		})
	}

	for index, used := range usedRef {
		if !used {
			explanation.UnmatchedRefIndices = append(explanation.UnmatchedRefIndices, index)
		}
	}

	// The same span spuriousAudibilityShare charges within, so the two lists
	// below partition the unclaimed candidates the way the term does.
	low, high := referenceSpan(reference.Partials)

	for index, used := range usedCand {
		if used {
			continue
		}

		frequency := candidate.Partials[index].FrequencyHz
		if low <= high && frequency >= low && frequency <= high {
			explanation.SpuriousCandIndices = append(explanation.SpuriousCandIndices, index)

			continue
		}

		explanation.UnclaimedOutsideBandIndices = append(
			explanation.UnclaimedOutsideBandIndices, index,
		)
	}

	return explanation
}

// referenceSpan is the frequency range the reference demonstrably resolves,
// low > high when it resolves nothing.
func referenceSpan(reference []Partial) (low, high float64) {
	low, high = math.Inf(1), math.Inf(-1)

	for _, refPartial := range reference {
		if refPartial.FrequencyHz <= 0 {
			continue
		}

		low, high = min(low, refPartial.FrequencyHz), max(high, refPartial.FrequencyHz)
	}

	return low, high
}

// decayLogRatio is the signed per-pair decay error, zero when either side has
// no converged fit — the same treatment partialDecayError gives it.
func decayLogRatio(referenceT60, candidateT60 float64) float64 {
	if referenceT60 <= 0 || candidateT60 <= 0 {
		return 0
	}

	return math.Log(referenceT60 / candidateT60)
}

// OverGates restates a score as the nine ratios it is the sum of: each term
// divided by the weight set's own gate for it.
//
// This is the reading AGENTS.md asks every report to use. weight = 1/gate, so a
// term over its gate *is* its additive contribution to the total, a ratio of
// 1.0 is a term sitting exactly at the objective's measured reproducibility
// floor, and anything below 1.0 has not moved in a sense that means anything.
// Total carries the sum, which is Terms.Total again and is checked to be so.
//
// It exists because the arithmetic looks trivial and is easy to get silently
// wrong across a language boundary: Terms is keyed by unit — partialFrequency
// *Cents*, partialLevel *DB* — and Weights is keyed by term name, so the
// obvious JSON-object division yields undefined for all nine and a chart of
// blanks. Doing it here means the pairing is made once, in the package that
// defines both.
func OverGates(terms Terms, weights Weights) Terms {
	return Terms{
		PartialFrequency: terms.PartialFrequency * weights.PartialFrequency,
		PartialLevel:     terms.PartialLevel * weights.PartialLevel,
		PartialDecay:     terms.PartialDecay * weights.PartialDecay,
		SpectralEnvelope: terms.SpectralEnvelope * weights.SpectralEnvelope,
		Envelope:         terms.Envelope * weights.Envelope,
		Glide:            terms.Glide * weights.Glide,
		AttackBalance:    terms.AttackBalance * weights.AttackBalance,
		Unmatched:        terms.Unmatched * weights.Unmatched,
		Spurious:         terms.Spurious * weights.Spurious,
		Pitch:            terms.Pitch * weights.Pitch,
		Total:            terms.Total,
	}
}

// Trace is one partial's decay as the objective measured it, curves included.
//
// It is what Features.Partials reports for that partial, plus the two envelopes
// the numbers were read off. A picture drawn from these is a picture of the fit
// that scored, not a reconstruction of it.
type Trace struct {
	// FrequencyHz is the detected partial this trace belongs to, which is the
	// nearest detection to the frequency asked for and not that frequency.
	FrequencyHz float64 `json:"frequencyHz"`
	// CutoffHz is the heterodyne low-pass the envelope was measured through,
	// set by the distance to the nearest neighbouring partial.
	CutoffHz float64 `json:"cutoffHz"`

	// WindowStartSeconds and WindowEndSeconds bound the fit window, measured
	// from the onset the analysis was aligned to.
	WindowStartSeconds float64 `json:"windowStartSeconds"`
	WindowEndSeconds   float64 `json:"windowEndSeconds"`

	// TimesSeconds and LevelsDB are the envelope truncated at
	// Options.DecayFitFloorDB below its own peak — the trace the log-linear
	// seed was fitted over.
	TimesSeconds []float64 `json:"timesSeconds"`
	LevelsDB     []float64 `json:"levelsDB"`
	// RefinementTimesSeconds and RefinementLevelsDB are the same envelope
	// decimated and *not* truncated, which the exponential-plus-floor
	// refinement was fitted over. It runs past the truncation on purpose: in
	// that model the noise floor is a parameter to identify rather than
	// something to cut away.
	RefinementTimesSeconds []float64 `json:"refinementTimesSeconds"`
	RefinementLevelsDB     []float64 `json:"refinementLevelsDB"`

	// SlopeDBPerSecond and InterceptDB are the fitted line, in dB of power.
	// The intercept is the level the partial is reported at: the fit
	// extrapolated back to the strike.
	SlopeDBPerSecond float64 `json:"slopeDBPerSecond"`
	InterceptDB      float64 `json:"interceptDB"`
	// FloorDB is the fitted stationary noise floor, the horizontal asymptote
	// the curve settles onto. Only meaningful when Refined is true.
	FloorDB float64 `json:"floorDB"`
	// Refined reports whether the exponential-plus-floor refinement converged.
	// False means every number here is the log-linear seed's, which is the
	// conservative fallback measureDecays also takes.
	Refined bool `json:"refined"`

	// T60Seconds, FitQuality and DecayRangeDB are exactly the fields the
	// corresponding Features.Partials entry carries, when Rejection is empty.
	T60Seconds   float64 `json:"t60Seconds"`
	FitQuality   float64 `json:"fitQuality"`
	DecayRangeDB float64 `json:"decayRangeDB"`

	// Rejection is empty when the fit was accepted. Otherwise it names the
	// admissibility guard that discarded it, and the partial is absent from
	// Features.Partials for that reason — the curve is still returned, because
	// seeing why a partial was refused is the point of asking.
	Rejection string `json:"rejection,omitempty"`
}

// DecayTrace measures one partial's decay and returns the envelope it was read
// off, alongside the fit.
//
// frequencyHz selects a partial by proximity: the signal is put through the
// same onset alignment and the same detection the objective runs, and the
// detected partial nearest the requested frequency is the one traced. That
// indirection is deliberate — the heterodyne bandwidth is set by the distance to
// the *nearest neighbouring detection*, so tracing an arbitrary frequency
// through an invented neighbourhood would measure a different decay than the
// objective did. The frequency actually traced is reported back.
//
// For an accepted partial, T60Seconds, FitQuality and DecayRangeDB equal the
// corresponding Features.Partials entry exactly, which
// TestDecayTraceAgreesWithExtract pins.
func DecayTrace(samples []float64, sampleRateHz float64, options Options, frequencyHz float64) (Trace, error) {
	if err := options.validate(sampleRateHz); err != nil {
		return Trace{}, err
	}

	if frequencyHz <= 0 {
		return Trace{}, fmt.Errorf("%w: frequency %v", ErrInvalidOptions, frequencyHz)
	}

	work := acquireExtractScratch()
	defer releaseExtractScratch(work)

	hit, _, err := onsetAlignedHitInto(work, samples, sampleRateHz, options)
	if err != nil {
		return Trace{}, err
	}

	partials, err := detectPartials(work, hit, sampleRateHz, options)
	if err != nil {
		return Trace{}, err
	}

	index := nearestPartialIndex(partials, frequencyHz)
	if index < 0 {
		return Trace{}, fmt.Errorf("%w: no partial detected near %v Hz",
			ErrInvalidReference, frequencyHz)
	}

	floorRatio := math.Exp(options.DecayFitFloorDB * amplitudePerDecibel)

	data, ok := buildDecayTrace(work, hit, sampleRateHz, options, partials, index, floorRatio*floorRatio)
	if !ok {
		return Trace{}, fmt.Errorf("%w: partial at %v Hz has too little trace to fit",
			ErrInvalidReference, partials[index].FrequencyHz)
	}

	reading := readDecay(data, sampleRateHz)

	secondsPerSample := 1 / sampleRateHz

	trace := Trace{
		FrequencyHz:        partials[index].FrequencyHz,
		CutoffHz:           data.cutoffHz,
		WindowStartSeconds: float64(data.startSample) * secondsPerSample,
		WindowEndSeconds:   float64(data.endSample) * secondsPerSample,
		// Cloned: every slice in data belongs to the scratch, which goes back
		// to the pool the moment this function returns.
		TimesSeconds:           slices.Clone(data.times),
		LevelsDB:               slices.Clone(data.trace),
		RefinementTimesSeconds: slices.Clone(data.fullTimes),
		RefinementLevelsDB:     slices.Clone(data.fullTrace),
		SlopeDBPerSecond:       reading.slopeDBPerSecond,
		InterceptDB:            reading.interceptDB,
		Refined:                reading.refined,
		FitQuality:             reading.fitQuality,
		DecayRangeDB:           reading.rangeDB,
		Rejection:              string(reading.rejection),
	}

	if reading.refined {
		// rangeDB is 10*log10(P0/N) and the intercept is 10*log10(P0), so the
		// floor is their difference. It is derived rather than plumbed out of
		// the fit because that keeps decayFit's own shape unchanged.
		trace.FloorDB = reading.interceptDB - reading.rangeDB
	}

	if reading.rejection == decayAccepted {
		trace.T60Seconds = t60From(reading.slopeDBPerSecond)
	}

	return trace, nil
}

// nearestPartialIndex is the index of the detected partial closest to frequencyHz in
// cents, or -1 when nothing was detected. Cents rather than hertz because the
// detections are spread over three decades and a hertz distance would always
// pick the low ones.
func nearestPartialIndex(partials []Partial, frequencyHz float64) int {
	best, bestDistance := -1, math.Inf(1)

	for index, partial := range partials {
		if partial.FrequencyHz <= 0 {
			continue
		}

		if distance := math.Abs(math.Log2(partial.FrequencyHz / frequencyHz)); distance < bestDistance {
			best, bestDistance = index, distance
		}
	}

	return best
}

// SpectrumResult is one magnitude spectrum of an analysis window.
type SpectrumResult struct {
	// FrequenciesHz labels MagnitudeDB, from DC to Nyquist inclusive.
	FrequenciesHz []float64 `json:"frequenciesHz"`
	// MagnitudeDB is relative to the strongest bin, so it survives any gain —
	// the same convention Partial.LevelDB uses. Bins at exactly zero are
	// reported at FloorDB rather than at negative infinity.
	MagnitudeDB []float64 `json:"magnitudeDB"`
	// FloorDB is the value substituted for an empty bin.
	FloorDB float64 `json:"floorDB"`

	// BinHz is the spacing of FrequenciesHz. It is the sample rate over the
	// transform length — Options.FFTSize, or longer when the window is — which is finer than the resolution the window actually
	// achieved whenever the segment is shorter than the transform — the
	// zero padding interpolates, it does not resolve.
	BinHz float64 `json:"binHz"`
	// SegmentSamples is how much audio went in before zero padding, and
	// ResolutionHz is what that length can genuinely separate: the Hann
	// window's main lobe is four bins of the *segment*, not of the transform.
	SegmentSamples int     `json:"segmentSamples"`
	ResolutionHz   float64 `json:"resolutionHz"`
}

// spectrumFloorDB is what an empty bin is reported at. Well below anything the
// detector considers — Options.PartialFloorDB is -42 relative — so it cannot be
// mistaken for content, and finite, so a plot does not have to special-case it.
const spectrumFloorDB = -180

// Spectrum is the magnitude spectrum of one window of a hit, over the same
// alignment, Hann window and zero padding the peak picker runs on.
//
// offsetSeconds is measured from the onset, not from the start of samples: the
// signal is onset-aligned and peak-normalized first, exactly as Extract does it,
// so a spectrum drawn here lines up with the partials Extract reported. Asking
// for Options.SustainStartSecs and SustainEndSecs-SustainStartSecs reproduces
// the sustain transform the detection is mostly made from.
func Spectrum(samples []float64, sampleRateHz float64, options Options,
	offsetSeconds, windowSeconds float64,
) (SpectrumResult, error) {
	if err := options.validate(sampleRateHz); err != nil {
		return SpectrumResult{}, err
	}

	if windowSeconds <= 0 {
		return SpectrumResult{}, fmt.Errorf("%w: window %v s", ErrInvalidOptions, windowSeconds)
	}

	work := acquireExtractScratch()
	defer releaseExtractScratch(work)

	hit, _, err := onsetAlignedHitInto(work, samples, sampleRateHz, options)
	if err != nil {
		return SpectrumResult{}, err
	}

	start := clampIndex(int(offsetSeconds*sampleRateHz), len(hit))

	end := clampIndex(int((offsetSeconds+windowSeconds)*sampleRateHz), len(hit))
	if end-start < 2 {
		return SpectrumResult{}, fmt.Errorf(
			"%w: window %v s at %v s covers %d samples of a %d-sample hit",
			ErrInvalidOptions, windowSeconds, offsetSeconds, end-start, len(hit),
		)
	}

	segment := hit[start:end]

	fftSize := transformSize(len(segment), options.FFTSize)

	magnitude, err := work.spectrum(segment, fftSize)
	if err != nil {
		return SpectrumResult{}, err
	}

	peak := 0.0
	for _, value := range magnitude {
		peak = max(peak, value)
	}

	binHz := sampleRateHz / float64(fftSize)

	result := SpectrumResult{
		FrequenciesHz:  make([]float64, len(magnitude)),
		MagnitudeDB:    make([]float64, len(magnitude)),
		FloorDB:        spectrumFloorDB,
		BinHz:          binHz,
		SegmentSamples: len(segment),
		// A periodic Hann's main lobe spans four bins of the transform it fills,
		// and the segment fills len(segment) of them — so the honest resolution
		// is set by the audio, and zero padding does not improve it.
		ResolutionHz: 4 * sampleRateHz / float64(len(segment)),
	}

	reciprocal := 0.0
	if peak > 0 {
		reciprocal = 1 / peak
	}

	for index, value := range magnitude {
		result.FrequenciesHz[index] = float64(index) * binHz

		if value <= 0 || reciprocal == 0 {
			result.MagnitudeDB[index] = spectrumFloorDB

			continue
		}

		result.MagnitudeDB[index] = max(spectrumFloorDB,
			decibelsPerAmplitude*math.Log(value*reciprocal))
	}

	return result, nil
}
