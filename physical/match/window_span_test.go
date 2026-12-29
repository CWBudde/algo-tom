package match

import (
	"errors"
	"math"
	"testing"
)

// TestTailWindowHearsItsWholeSpan plants energy that starts after the first
// 16384-sample transform length of the tail window has passed. The window runs
// from 0.4 to 2.0 s, and until the transform was sized from the segment it
// silently read only the first 0.341 s of that at 48 kHz.
func TestTailWindowHearsItsWholeSpan(t *testing.T) {
	const (
		sampleRateHz = 48_000.0
		lateSeconds  = 1.0
		lateHz       = 2000.0
	)

	options := DefaultOptions()
	plain := synthesize(wellSeparatedTones(), sampleRateHz, 2.5)
	late := make([]float64, len(plain))
	copy(late, plain)

	for index := int(lateSeconds * sampleRateHz); index < len(late); index++ {
		late[index] += 0.05 * math.Sin(2*math.Pi*lateHz*float64(index)/sampleRateHz)
	}

	band := func(samples []float64) float64 {
		features, err := Extract(samples, sampleRateHz, options)
		if err != nil {
			t.Fatal(err)
		}

		tail := features.Windows[len(features.Windows)-1]
		if tail.Name != "tail" {
			t.Fatalf("last window is %q, want the tail", tail.Name)
		}

		nearest, distance := 0, math.Inf(1)

		for index, centre := range features.BandCentresHz {
			if octaves := math.Abs(math.Log2(centre / lateHz)); octaves < distance {
				nearest, distance = index, octaves
			}
		}

		return tail.BandDB[nearest]
	}

	if rise := band(late) - band(plain); rise < 10 {
		t.Errorf("a 2 kHz tone entering at %.1f s raised the tail's 2 kHz band by %.2f dB, want at least 10",
			lateSeconds, rise)
	}
}

// TestSpectrumRefusesToTruncate pins that a transform shorter than its segment
// is an error. It used to be a silent min(), which is how the tail window came
// to measure a fifth of what it was named for.
func TestSpectrumRefusesToTruncate(t *testing.T) {
	if _, err := magnitudeSpectrum(make([]float64, 1025), 1024); !errors.Is(err, ErrInvalidOptions) {
		t.Errorf("error = %v, want ErrInvalidOptions", err)
	}
}

// TestSustainSpectrumCoversItsWindowAtHighRates holds the resolution the caller
// is told against the audio it asked for: at 96 kHz the 0.8 s sustain window is
// longer than FFTSize.
func TestSustainSpectrumCoversItsWindowAtHighRates(t *testing.T) {
	const (
		sampleRateHz  = 96_000.0
		windowSeconds = 0.8
	)

	result, err := Spectrum(synthesize(wellSeparatedTones(), sampleRateHz, 2.5),
		sampleRateHz, DefaultOptions(), 0.05, windowSeconds)
	if err != nil {
		t.Fatal(err)
	}

	if want := 4 / windowSeconds; math.Abs(result.ResolutionHz-want) > 0.01 {
		t.Errorf("resolution = %.3f Hz, want %.3f Hz from the whole window", result.ResolutionHz, want)
	}
}
