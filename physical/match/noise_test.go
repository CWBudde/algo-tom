package match

import (
	"errors"
	"math"
	"math/rand/v2"
	"testing"
)

const noiseTestRate = 48000

// noiseTestHit is a mode that rings, over white noise, and faded out from 1.7 s on.
func noiseTestHit(t *testing.T, noise float64, seed uint64) []float64 {
	t.Helper()

	random := rand.New(rand.NewPCG(seed, 1))
	samples := make([]float64, 2*noiseTestRate+400)

	for i := range samples {
		seconds := float64(i) / noiseTestRate
		fade := max(0, min(1, (2-seconds)/0.3))
		samples[i] = fade * (math.Exp(-6.9*seconds)*math.Cos(2*math.Pi*250*seconds) +
			0.5*math.Exp(-40*seconds)*math.Cos(2*math.Pi*2100*seconds) +
			noise*random.NormFloat64())
	}

	return samples
}

func noiseTestFeatures(t *testing.T, samples []float64, read NoiseOptions) Features {
	t.Helper()

	options := DefaultOptions()
	options.Noise = read

	features, err := Extract(samples, noiseTestRate, options)
	if err != nil {
		t.Fatal(err)
	}

	return features
}

func TestNoiseIsReadAtItsOwnLevel(t *testing.T) {
	const amplitude = 1e-4

	features := noiseTestFeatures(t, noiseTestHit(t, amplitude, 1), RecordedNoise())
	if len(features.NoisePower) != len(features.BandCentresHz) {
		t.Fatalf("noise in %d bands, want %d", len(features.NoisePower), len(features.BandCentresHz))
	}

	// A third octave is 0.2316 of its centre wide. White noise spreads its power over
	// half the sample rate, of which the transform returns one of two equal sides.
	peak := 1.5

	for band, centre := range features.BandCentresHz {
		if centre < 1000 {
			continue
		}

		want := 10 * math.Log10(amplitude*amplitude/(peak*peak)*centre*0.2316/noiseTestRate)
		if got := 10 * math.Log10(features.NoisePower[band]); math.Abs(got-want) > 1.5 {
			t.Errorf("%.0f Hz: noise %.1f dB, want %.1f", centre, got, want)
		}
	}

	// The band of the ringing mode is covered by it, and gets what the others have.
	for band, centre := range features.BandCentresHz {
		if level := 10 * math.Log10(features.NoisePower[band]); centre > 220 && centre < 280 && level > -85 {
			t.Errorf("%.0f Hz: a ringing mode was read as noise at %.1f dB", centre, level)
		}
	}
}

func TestARenderHasNoNoise(t *testing.T) {
	if features := noiseTestFeatures(t, noiseTestHit(t, 0, 1), RecordedNoise()); features.NoisePower != nil {
		t.Errorf("noise %v read off a hit without any", features.NoisePower)
	}
}

func TestNoNoiseIsReadOffAShortHit(t *testing.T) {
	samples := noiseTestHit(t, 1e-4, 1)[:noiseTestRate]
	if features := noiseTestFeatures(t, samples, RecordedNoise()); features.NoisePower != nil {
		t.Error("noise read off a hit that ends before the spans do")
	}
}

// TestTheRightDrumIsRightAboveTheNoise is what the noise is read for.
func TestTheRightDrumIsRightAboveTheNoise(t *testing.T) {
	recording, render := noiseTestHit(t, 1e-4, 1), noiseTestHit(t, 0, 1)

	score := func(read NoiseOptions) float64 {
		return Distance(noiseTestFeatures(t, recording, read), noiseTestFeatures(t, render, read),
			DefaultWeights()).SpectralEnvelope
	}

	without, with := score(NoiseOptions{}), score(RecordedNoise())
	if without < 10 {
		t.Errorf("without the noise the right drum scores %.2f dB, too little to test anything", without)
	}

	if with > 1.5 {
		t.Errorf("with the noise the right drum scores %.2f dB, was %.2f", with, without)
	}
}

// TestASecondRecordingIsNotGivenNoiseTwice: one that has the noise already is compared
// as it was before.
func TestASecondRecordingIsNotGivenNoiseTwice(t *testing.T) {
	first, second := noiseTestHit(t, 1e-4, 1), noiseTestHit(t, 1e-4, 2)

	plain := Distance(noiseTestFeatures(t, first, NoiseOptions{}), noiseTestFeatures(t, second, NoiseOptions{}), DefaultWeights())
	with := Distance(noiseTestFeatures(t, first, RecordedNoise()), noiseTestFeatures(t, second, RecordedNoise()), DefaultWeights())

	if math.Abs(plain.SpectralEnvelope-with.SpectralEnvelope) > 0.3 {
		t.Errorf("two recordings: %.3f dB without the noise, %.3f with", plain.SpectralEnvelope, with.SpectralEnvelope)
	}

	same := noiseTestFeatures(t, first, RecordedNoise())
	if got := Distance(same, same, DefaultWeights()).SpectralEnvelope; got > 1e-9 {
		t.Errorf("a recording differs from itself by %v dB", got)
	}
}

func TestNoiseSpansAreValidated(t *testing.T) {
	options := DefaultOptions()
	options.Noise = RecordedNoise()
	options.Noise.LaterStartSecs = 1

	if err := options.validate(noiseTestRate); err == nil {
		t.Error("overlapping spans were accepted")
	}

	for name, field := range map[string]func(*NoiseOptions) *float64{
		"earlier start": func(n *NoiseOptions) *float64 { return &n.EarlierStartSecs },
		"earlier end":   func(n *NoiseOptions) *float64 { return &n.EarlierEndSecs },
		"later start":   func(n *NoiseOptions) *float64 { return &n.LaterStartSecs },
		"later end":     func(n *NoiseOptions) *float64 { return &n.LaterEndSecs },
		"resting dB":    func(n *NoiseOptions) *float64 { return &n.RestingDB },
		"resting share": func(n *NoiseOptions) *float64 { return &n.RestingShare },
	} {
		for _, value := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
			options.Noise = RecordedNoise()
			*field(&options.Noise) = value

			if _, err := Extract(noiseTestHit(t, 1e-4, 1), noiseTestRate, options); !errors.Is(err, ErrInvalidOptions) {
				t.Errorf("%s of %v: got %v, want ErrInvalidOptions", name, value, err)
			}
		}
	}
}

// TestAnEmptyBandGetsNoNoise: a file without anything above 5 kHz has no noise up there,
// however much there is below.
func TestAnEmptyBandGetsNoNoise(t *testing.T) {
	samples := make([]float64, 2*noiseTestRate)
	samples[0] = 1

	// Steady tones on whole bins of the transform, so that they do not leak upwards.
	const binHz = noiseTestRate / 32768.0

	for bin := 40; bin < 3000; bin += 20 {
		for i := range samples {
			samples[i] += 1e-5 * math.Sin(2*math.Pi*float64(bin)*binHz*float64(i)/noiseTestRate)
		}
	}

	features := noiseTestFeatures(t, samples, RecordedNoise())
	if features.NoisePower == nil {
		t.Fatal("no noise was read at all")
	}

	for band, centre := range features.BandCentresHz {
		if level := features.NoisePower[band]; centre > 6000 && level > 1e-14 {
			t.Errorf("%.0f Hz: an empty band was given noise of %.0f dB", centre, 10*math.Log10(level))
		}
	}
}

// TestOneBandAtRestIsNotNoise: a low mode that hardly decays looks like noise in its
// own band, and must not lend its level to the rest.
func TestOneBandAtRestIsNotNoise(t *testing.T) {
	samples := noiseTestHit(t, 0, 1)
	for i := range samples {
		samples[i] += 1e-3 * math.Cos(2*math.Pi*63*float64(i)/noiseTestRate)
	}

	if features := noiseTestFeatures(t, samples, RecordedNoise()); features.NoisePower != nil {
		t.Errorf("noise %v read off one steady band", features.NoisePower)
	}
}

// TestExplainDrawsTheErrorsTheScoreCharges: the demo draws these, and its picture has to
// be the score's.
func TestExplainDrawsTheErrorsTheScoreCharges(t *testing.T) {
	recording := noiseTestFeatures(t, noiseTestHit(t, 1e-4, 1), RecordedNoise())
	render := noiseTestFeatures(t, noiseTestHit(t, 0, 1), RecordedNoise())

	explained := Explain(recording, render, DefaultWeights())
	if len(explained.BandErrorsDB) != len(recording.Windows) {
		t.Fatalf("%d windows drawn, want %d", len(explained.BandErrorsDB), len(recording.Windows))
	}

	mean := 0.0

	for _, window := range explained.BandErrorsDB {
		squares := 0.0
		for _, difference := range window {
			squares += difference * difference / float64(len(window))
		}

		mean += math.Sqrt(squares) / float64(len(explained.BandErrorsDB))
	}

	if math.Abs(mean-explained.Terms.SpectralEnvelope) > 1e-9 {
		t.Errorf("the drawn errors amount to %v dB, the term is %v", mean, explained.Terms.SpectralEnvelope)
	}
}
