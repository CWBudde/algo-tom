package match

import (
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// exploreFeatures extracts a synthetic hit, so every test below runs against a
// signal whose partials are known rather than against another extraction.
func exploreFeatures(t *testing.T, tones []tone) Features {
	t.Helper()

	const sampleRate = 44100

	features, err := Extract(synthesize(tones, sampleRate, 2), sampleRate, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	return features
}

// TestExplainAgreesWithDistance is the guarantee the whole exploration surface
// rests on: the demo shows the score that the fit computes, not a second
// opinion about it. The two share one body, so this is a regression against a
// future refactor separating them rather than a check that they happen to
// agree today.
func TestExplainAgreesWithDistance(t *testing.T) {
	t.Parallel()

	reference := exploreFeatures(t, wellSeparatedTones())

	// A candidate deliberately wrong in every term: shifted, quieter, ringing
	// differently, and with one partial the reference has no counterpart for.
	candidate := exploreFeatures(t, []tone{
		{frequencyHz: 124, amplitude: 1.0, t60Seconds: 0.90},
		{frequencyHz: 205, amplitude: 0.30, t60Seconds: 0.80},
		{frequencyHz: 268, amplitude: 0.20, t60Seconds: 0.60},
		{frequencyHz: 515, amplitude: 0.15, t60Seconds: 0.30},
	})

	for _, weights := range []struct {
		name string
		set  Weights
	}{
		{"default", DefaultWeights()},
		{"gates", AdoptionGates()},
	} {
		if got, want := Explain(reference, candidate, weights.set).Terms,
			Distance(reference, candidate, weights.set); !reflect.DeepEqual(got, want) {
			t.Errorf("%s weights: Explain(...).Terms = %+v, Distance(...) = %+v",
				weights.name, got, want)
		}
	}

	// Both directions, and the degenerate ones: a reference with no partials at
	// all is the case matchPartials short-circuits, and it is the one where a
	// separate implementation would most easily disagree.
	empty := Features{SampleRateHz: 44100}

	for _, pair := range []struct {
		name          string
		first, second Features
	}{
		{"reversed", candidate, reference},
		{"empty reference", empty, reference},
		{"empty candidate", reference, empty},
		{"both empty", empty, empty},
	} {
		if got, want := Explain(pair.first, pair.second, DefaultWeights()).Terms,
			Distance(pair.first, pair.second, DefaultWeights()); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: Explain(...).Terms = %+v, Distance(...) = %+v", pair.name, got, want)
		}
	}
}

// TestExplainAccountsForEveryPartial pins that the report is a partition rather
// than a sample. Every reference partial is either matched or named unmatched,
// and every candidate partial is either matched, charged as spurious, or named
// as sitting outside the band the reference can judge — with nothing appearing
// in two lists.
func TestExplainAccountsForEveryPartial(t *testing.T) {
	t.Parallel()

	reference := exploreFeatures(t, wellSeparatedTones())
	candidate := exploreFeatures(t, []tone{
		{frequencyHz: 121, amplitude: 1.0, t60Seconds: 1.10},
		{frequencyHz: 260, amplitude: 0.40, t60Seconds: 0.70},
		{frequencyHz: 900, amplitude: 0.30, t60Seconds: 0.50},
	})

	explanation := Explain(reference, candidate, DefaultWeights())

	seenRef := make([]int, len(reference.Partials))
	seenCand := make([]int, len(candidate.Partials))

	for _, pair := range explanation.Pairs {
		seenRef[pair.RefIndex]++
		seenCand[pair.CandIndex]++
	}

	for _, index := range explanation.UnmatchedRefIndices {
		seenRef[index]++
	}

	for _, index := range explanation.SpuriousCandIndices {
		seenCand[index]++
	}

	for _, index := range explanation.UnclaimedOutsideBandIndices {
		seenCand[index]++
	}

	for index, count := range seenRef {
		if count != 1 {
			t.Errorf("reference partial %d (%.1f Hz) accounted for %d times, want once",
				index, reference.Partials[index].FrequencyHz, count)
		}
	}

	for index, count := range seenCand {
		if count != 1 {
			t.Errorf("candidate partial %d (%.1f Hz) accounted for %d times, want once",
				index, candidate.Partials[index].FrequencyHz, count)
		}
	}
}

// TestExplainPairErrorsMatchTheirPartials keeps the per-pair columns honest:
// each is stated to be a difference between two named rows, and this is what
// says it is that difference and not some other one.
func TestExplainPairErrorsMatchTheirPartials(t *testing.T) {
	t.Parallel()

	reference := exploreFeatures(t, wellSeparatedTones())
	candidate := exploreFeatures(t, []tone{
		{frequencyHz: 126, amplitude: 1.0, t60Seconds: 0.90},
		{frequencyHz: 199, amplitude: 0.55, t60Seconds: 0.70},
		{frequencyHz: 330, amplitude: 0.20, t60Seconds: 0.60},
		{frequencyHz: 520, amplitude: 0.10, t60Seconds: 0.35},
	})

	explanation := Explain(reference, candidate, DefaultWeights())
	if len(explanation.Pairs) == 0 {
		t.Fatal("no pairs matched; the test signals are too far apart to exercise anything")
	}

	for _, pair := range explanation.Pairs {
		ref := reference.Partials[pair.RefIndex]
		cand := candidate.Partials[pair.CandIndex]

		cents := math.Abs(1200 * math.Log2(cand.FrequencyHz/ref.FrequencyHz))
		if math.Abs(cents-pair.CentsError) > 1e-9 {
			t.Errorf("pair %d/%d: CentsError %v, computed %v",
				pair.RefIndex, pair.CandIndex, pair.CentsError, cents)
		}

		if want := cand.LevelDB - ref.LevelDB; math.Abs(want-pair.LevelErrorDB) > 1e-9 {
			t.Errorf("pair %d/%d: LevelErrorDB %v, want %v",
				pair.RefIndex, pair.CandIndex, pair.LevelErrorDB, want)
		}

		want := 0.0
		if ref.T60Seconds > 0 && cand.T60Seconds > 0 {
			want = math.Log(ref.T60Seconds / cand.T60Seconds)
		}

		if math.Abs(want-pair.DecayLogRatio) > 1e-9 {
			t.Errorf("pair %d/%d: DecayLogRatio %v, want %v",
				pair.RefIndex, pair.CandIndex, pair.DecayLogRatio, want)
		}
	}
}

// TestOverGatesSumsToTheTotal is the property that makes the nine-bar chart a
// statement about the score rather than a decoration beside it: the ratios are
// the total's own addends, so a bar twice as tall really did cost twice as much.
func TestOverGatesSumsToTheTotal(t *testing.T) {
	t.Parallel()

	reference := exploreFeatures(t, wellSeparatedTones())
	candidate := exploreFeatures(t, []tone{
		{frequencyHz: 131, amplitude: 1.0, t60Seconds: 0.70},
		{frequencyHz: 210, amplitude: 0.20, t60Seconds: 1.10},
		{frequencyHz: 640, amplitude: 0.30, t60Seconds: 0.30},
	})

	weights := DefaultWeights()
	terms := Distance(reference, candidate, weights)
	ratios := OverGates(terms, weights)

	sum := ratios.PartialFrequency + ratios.PartialLevel + ratios.PartialDecay +
		ratios.SpectralEnvelope + ratios.Envelope + ratios.Glide +
		ratios.AttackBalance + ratios.Unmatched + ratios.Spurious

	if math.Abs(sum-terms.Total) > 1e-9*math.Max(1, math.Abs(terms.Total)) {
		t.Errorf("the nine ratios sum to %v, total is %v", sum, terms.Total)
	}

	if ratios.Total != terms.Total {
		t.Errorf("OverGates(...).Total = %v, want the untouched %v", ratios.Total, terms.Total)
	}

	// A term at exactly its gate contributes exactly 1.0. That is the whole
	// meaning of the reference line the chart draws, so it is asserted rather
	// than assumed from the reciprocal relationship.
	gates := AdoptionGates()
	atGate := OverGates(Terms{
		PartialFrequency: gates.PartialFrequency,
		PartialLevel:     gates.PartialLevel,
		PartialDecay:     gates.PartialDecay,
		SpectralEnvelope: gates.SpectralEnvelope,
		Envelope:         gates.Envelope,
		Glide:            gates.Glide,
		AttackBalance:    gates.AttackBalance,
		Unmatched:        gates.Unmatched,
		Spurious:         gates.Spurious,
	}, weights)

	for name, value := range map[string]float64{
		"partialFrequency": atGate.PartialFrequency,
		"partialLevel":     atGate.PartialLevel,
		"partialDecay":     atGate.PartialDecay,
		"spectralEnvelope": atGate.SpectralEnvelope,
		"envelope":         atGate.Envelope,
		"glide":            atGate.Glide,
		"attackBalance":    atGate.AttackBalance,
		"unmatched":        atGate.Unmatched,
		"spurious":         atGate.Spurious,
	} {
		if math.Abs(value-1) > 1e-12 {
			t.Errorf("%s at its gate contributes %v, want 1", name, value)
		}
	}
}

// TestDecayTraceAgreesWithExtract is the equivalent guarantee for the decay
// curves: what the demo plots is the fit the objective read its ring time from,
// bit for bit, and not a redrawing of it. Extract and DecayTrace run one
// buildDecayTrace and one readDecay, which is what makes exact equality the
// right assertion rather than a tolerance.
func TestDecayTraceAgreesWithExtract(t *testing.T) {
	t.Parallel()

	const sampleRate = 44100

	tones := wellSeparatedTones()
	samples := synthesize(tones, sampleRate, 2)
	options := DefaultOptions()

	features, err := Extract(samples, sampleRate, options)
	if err != nil {
		t.Fatal(err)
	}

	if len(features.Partials) == 0 {
		t.Fatal("extraction found no partials")
	}

	for _, partial := range features.Partials {
		trace, err := DecayTrace(samples, sampleRate, options, partial.FrequencyHz)
		if err != nil {
			t.Fatalf("%.1f Hz: %v", partial.FrequencyHz, err)
		}

		if trace.Rejection != "" {
			t.Errorf("%.1f Hz survived extraction but DecayTrace rejects it: %s",
				partial.FrequencyHz, trace.Rejection)

			continue
		}

		if trace.FrequencyHz != partial.FrequencyHz {
			t.Errorf("traced %.6f Hz, want the detected %.6f Hz",
				trace.FrequencyHz, partial.FrequencyHz)
		}

		if trace.T60Seconds != partial.T60Seconds {
			t.Errorf("%.1f Hz: T60 %v, Extract reported %v",
				partial.FrequencyHz, trace.T60Seconds, partial.T60Seconds)
		}

		if trace.FitQuality != partial.FitQuality {
			t.Errorf("%.1f Hz: FitQuality %v, Extract reported %v",
				partial.FrequencyHz, trace.FitQuality, partial.FitQuality)
		}

		if trace.DecayRangeDB != partial.DecayRangeDB {
			t.Errorf("%.1f Hz: DecayRangeDB %v, Extract reported %v",
				partial.FrequencyHz, trace.DecayRangeDB, partial.DecayRangeDB)
		}

		// The level Extract reports is the fitted line extrapolated back to the
		// strike, relative to the strongest partial. The intercept is that same
		// line before the normalization, so the two must differ by one constant
		// across the whole table — which is what makes it safe to draw the
		// intercept on the same axes as the level.
		if len(trace.TimesSeconds) < 16 {
			t.Errorf("%.1f Hz: trace has %d points, too few to have been fitted",
				partial.FrequencyHz, len(trace.TimesSeconds))
		}

		if len(trace.TimesSeconds) != len(trace.LevelsDB) {
			t.Errorf("%.1f Hz: %d times against %d levels",
				partial.FrequencyHz, len(trace.TimesSeconds), len(trace.LevelsDB))
		}

		if len(trace.RefinementTimesSeconds) != len(trace.RefinementLevelsDB) {
			t.Errorf("%.1f Hz: %d refinement times against %d levels", partial.FrequencyHz,
				len(trace.RefinementTimesSeconds), len(trace.RefinementLevelsDB))
		}

		if trace.Refined && trace.FloorDB >= trace.InterceptDB {
			t.Errorf("%.1f Hz: fitted floor %v is not below the intercept %v",
				partial.FrequencyHz, trace.FloorDB, trace.InterceptDB)
		}
	}
}

// TestDecayTraceIsRepeatable guards the scratch pool: every slice a Trace
// carries is cloned out of a pooled buffer, and a missing clone would show up
// as one call corrupting the next rather than as a wrong answer.
func TestDecayTraceIsRepeatable(t *testing.T) {
	t.Parallel()

	const sampleRate = 44100

	samples := synthesize(wellSeparatedTones(), sampleRate, 2)
	options := DefaultOptions()

	first, err := DecayTrace(samples, sampleRate, options, 120)
	if err != nil {
		t.Fatal(err)
	}

	// Two unrelated extractions in between, both of which take and return the
	// same pooled scratch the trace above was built in.
	if _, err := Extract(samples, sampleRate, options); err != nil {
		t.Fatal(err)
	}

	if _, err := DecayTrace(samples, sampleRate, options, 512); err != nil {
		t.Fatal(err)
	}

	second, err := DecayTrace(samples, sampleRate, options, 120)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(first, second) {
		t.Error("DecayTrace is not repeatable: a pooled buffer is being handed out unc" +
			"loned, or the extraction between the two calls perturbed it")
	}
}

func TestDecayTraceRejectsNonsense(t *testing.T) {
	t.Parallel()

	const sampleRate = 44100

	samples := synthesize(wellSeparatedTones(), sampleRate, 2)

	if _, err := DecayTrace(samples, sampleRate, DefaultOptions(), 0); err == nil {
		t.Error("a frequency of zero was accepted")
	}

	if _, err := DecayTrace(nil, sampleRate, DefaultOptions(), 120); err == nil {
		t.Error("an empty signal was accepted")
	}
}

// TestSpectrumSeesWhatTheDetectorSees checks the one property the overlay
// depends on: a partial the extractor found has a peak in the spectrum drawn
// over the same window, at the same place. If the two disagreed, the picture
// would be of a different signal than the table beside it.
func TestSpectrumSeesWhatTheDetectorSees(t *testing.T) {
	t.Parallel()

	const sampleRate = 44100

	tones := wellSeparatedTones()
	samples := synthesize(tones, sampleRate, 2)
	options := DefaultOptions()

	features, err := Extract(samples, sampleRate, options)
	if err != nil {
		t.Fatal(err)
	}

	// The sustain window is the one the detection is mostly made from.
	result, err := Spectrum(samples, sampleRate, options,
		options.SustainStartSecs, options.SustainEndSecs-options.SustainStartSecs)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.FrequenciesHz) != len(result.MagnitudeDB) {
		t.Fatalf("%d frequencies against %d magnitudes",
			len(result.FrequenciesHz), len(result.MagnitudeDB))
	}

	if got, want := result.BinHz, sampleRate/float64(options.FFTSize); got != want {
		t.Errorf("BinHz %v, want %v", got, want)
	}

	// Relative to the strongest bin, so the maximum is exactly 0 dB.
	peak := math.Inf(-1)
	for _, level := range result.MagnitudeDB {
		peak = max(peak, level)
	}

	if math.Abs(peak) > 1e-9 {
		t.Errorf("strongest bin is %v dB, want 0 — the spectrum is not peak-relative", peak)
	}

	for _, partial := range features.Partials {
		bin := int(math.Round(partial.FrequencyHz / result.BinHz))
		if bin < 1 || bin >= len(result.MagnitudeDB)-1 {
			continue
		}

		// A local maximum within one bin either side. The detector interpolates
		// parabolically between bins, so its frequency need not land exactly on
		// one — but there must be a peak there to have interpolated.
		local := max(result.MagnitudeDB[bin-1], result.MagnitudeDB[bin], result.MagnitudeDB[bin+1])
		neighbourhood := math.Inf(-1)

		for offset := -6; offset <= 6; offset++ {
			index := bin + offset
			if index < 0 || index >= len(result.MagnitudeDB) {
				continue
			}

			neighbourhood = max(neighbourhood, result.MagnitudeDB[index])
		}

		if local < neighbourhood {
			t.Errorf("no peak at the detected %.1f Hz: %.1f dB there against %.1f dB nearby",
				partial.FrequencyHz, local, neighbourhood)
		}
	}
}

func TestSpectrumRejectsAnEmptyWindow(t *testing.T) {
	t.Parallel()

	const sampleRate = 44100

	samples := synthesize(wellSeparatedTones(), sampleRate, 2)

	if _, err := Spectrum(samples, sampleRate, DefaultOptions(), 0, 0); err == nil {
		t.Error("a zero-length window was accepted")
	}

	if _, err := Spectrum(samples, sampleRate, DefaultOptions(), 10, 0.5); err == nil {
		t.Error("a window starting past the end of the hit was accepted")
	}
}

// TestDecodeReferenceMatchesLoadReference pins that the exported reader form is
// the same decoder the file form is, rather than a second one that happens to
// read WAVs. The browser has no filesystem and takes only this path, so a
// divergence here would mean the demo fitted a different signal than the
// command line does — on the same file.
func TestDecodeReferenceMatchesLoadReference(t *testing.T) {
	t.Parallel()

	const sampleRate = 44100

	tones := wellSeparatedTones()
	mono := synthesize(tones, sampleRate, 1)

	// A spaced stereo pair, so the alignment path inside the decoder runs too
	// and is compared rather than skipped.
	frames := make([][]float64, len(mono))
	for index := range mono {
		delayed := 0.0
		if index >= 69 {
			delayed = mono[index-69]
		}

		frames[index] = []float64{mono[index], delayed}
	}

	path := filepath.Join(t.TempDir(), "pair.wav")
	if err := os.WriteFile(path, encodeWAV(t, frames, sampleRate).data, 0o600); err != nil {
		t.Fatal(err)
	}

	for _, channel := range []Channel{ChannelMono, ChannelLeft, ChannelRight} {
		fromPath, err := LoadReference(path, channel)
		if err != nil {
			t.Fatalf("%s: %v", channel, err)
		}

		file, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}

		fromReader, err := DecodeReference(file, channel)
		_ = file.Close()

		if err != nil {
			t.Fatalf("%s: %v", channel, err)
		}

		if !reflect.DeepEqual(fromPath, fromReader) {
			t.Errorf("%s: LoadReference and DecodeReference disagree", channel)
		}
	}
}
