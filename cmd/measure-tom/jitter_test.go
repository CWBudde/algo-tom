package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func jitterGroups() []JitterManifestGroup {
	groups := make([]JitterManifestGroup, 3)
	for group, name := range []string{"soft", "medium", "hard"} {
		groups[group].Name = name
		for hit := range jitterMinimumGroupHits {
			groups[group].Files = append(groups[group].Files,
				fmt.Sprintf("%s-%02d.wav", name, hit+1))
		}
	}

	return groups
}

func syntheticJitterHits(groups []JitterManifestGroup, modeHz []float64,
	read func(group, hit, mode int, peakDB float64) (cents, channelErrorCents float64),
) []jitterHit {
	var hits []jitterHit
	groupPeaks := []float64{-30, -20, -10}

	for group, descriptor := range groups {
		for hit, file := range descriptor.Files {
			peakDB := groupPeaks[group] + (float64(hit)-5.5)*0.5
			left := Take{Format: Format{Channels: 2, SampleRateHz: 48_000, BitDepth: 24}}
			right := left
			left.Health.PeakAmplitude = math.Pow(10, peakDB/20)
			right.Health.PeakAmplitude = left.Health.PeakAmplitude

			for mode, baseHz := range modeHz {
				cents, errorCents := read(group, hit, mode, peakDB)
				leftHz := baseHz * math.Exp2((cents+errorCents)/1200)
				rightHz := baseHz * math.Exp2((cents-errorCents)/1200)
				left.Partials = append(left.Partials, Row{FrequencyHz: leftHz})
				right.Partials = append(right.Partials, Row{FrequencyHz: rightHz})
				if mode == 0 {
					left.BaseHz = leftHz
					right.BaseHz = rightHz
				}
			}

			hits = append(hits, jitterHit{
				group: group, path: file, fileName: file, peakDB: peakDB,
				left: left, right: right,
			})
		}
	}

	return hits
}

func TestJitterAnalysisRejectsLevelDependentCommonDetune(t *testing.T) {
	t.Parallel()

	groups := jitterGroups()
	hits := syntheticJitterHits(groups, []float64{150, 240, 360, 510},
		func(group, hit, mode int, peakDB float64) (float64, float64) {
			groupCentre := []float64{-30, -20, -10}[group]
			common := float64(group-1)*12 + 1.5*(peakDB-groupCentre)
			estimator := 0.2
			if (hit+mode)%2 == 0 {
				estimator = -estimator
			}

			return common, estimator
		})

	report, err := analyzeJitter(groups, hits, 7.5)
	if err != nil {
		t.Fatalf("analyzeJitter() error = %v", err)
	}

	if report.Supported {
		t.Fatalf("common detune was accepted as jitter: %+v", report)
	}
	if report.RecommendedJitterSDCents > 0.1 {
		t.Errorf("recommended jitter = %.3f cents, want approximately zero", report.RecommendedJitterSDCents)
	}
	if report.EstimatorSDCents <= 0 {
		t.Errorf("estimator floor = %.3f cents, want the planted channel disagreement", report.EstimatorSDCents)
	}
}

func TestJitterAnalysisRecoversIndependentModeVariationAndResistsAnOutlier(t *testing.T) {
	t.Parallel()

	groups := jitterGroups()
	modes := []float64{150, 240, 360, 510, 690, 870, 1080}
	state := uint64(0xD1B54A32D192ED03)
	offsets := make([][][]float64, len(groups))
	for group := range groups {
		offsets[group] = make([][]float64, jitterMinimumGroupHits)
		for hit := range jitterMinimumGroupHits {
			offsets[group][hit] = make([]float64, len(modes))
			for mode := range modes {
				state = state*6364136223846793005 + 1442695040888963407
				uniform := float64(state>>11)/float64(uint64(1)<<53)*2 - 1
				sd := 5.0
				if mode == len(modes)-1 {
					sd = 30 // one bad mode must not set the calibrated median.
				}
				offsets[group][hit][mode] = uniform * math.Sqrt(3) * sd
			}
		}
	}

	hits := syntheticJitterHits(groups, modes,
		func(group, hit, mode int, peakDB float64) (float64, float64) {
			common := 1.2 * (peakDB - []float64{-30, -20, -10}[group])
			estimator := 0.25
			if (group+hit+mode)%2 == 0 {
				estimator = -estimator
			}

			return common + offsets[group][hit][mode], estimator
		})

	report, err := analyzeJitter(groups, hits, 7.5)
	if err != nil {
		t.Fatalf("analyzeJitter() error = %v", err)
	}

	if !report.Supported {
		t.Fatalf("planted jitter was refused: %s", report.Decision)
	}
	if report.RecommendedJitterSDCents < 2.5 || report.RecommendedJitterSDCents > 8 {
		t.Errorf("recommended jitter = %.2f cents, want the planted 5-cent scale", report.RecommendedJitterSDCents)
	}
	if report.RecommendedJitterSDCents >= 15 {
		t.Errorf("the 30-cent outlier set the recommendation to %.2f", report.RecommendedJitterSDCents)
	}
	if report.ConfidenceLow95Cents <= 0 {
		t.Errorf("bootstrap lower bound = %.2f, want positive", report.ConfidenceLow95Cents)
	}
}

func TestJitterManifestIsVersionedAndPortable(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	groups := jitterGroups()
	manifest := JitterManifest{Version: jitterManifestVersion, Groups: groups}
	raw, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "jitter.json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}

	decoded, err := loadJitterManifest(path)
	if err != nil {
		t.Fatalf("loadJitterManifest() error = %v", err)
	}
	if len(decoded.Groups) != 3 || len(decoded.Groups[0].Files) != 12 {
		t.Fatalf("decoded manifest = %+v", decoded)
	}

	groups[2].Files[0] = "../outside.wav"
	raw, err = json.Marshal(JitterManifest{Version: jitterManifestVersion, Groups: groups})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadJitterManifest(path); err == nil || !strings.Contains(err.Error(), "escapes") {
		t.Fatalf("escaping manifest error = %v", err)
	}
}

func TestJitterCaptureRequiresCoincidentStereo24Bit(t *testing.T) {
	t.Parallel()

	floor := -60.0
	valid := Take{
		Format: Format{Channels: 2, SampleRateHz: 48_000, BitDepth: 24},
		Health: Health{
			PeakAmplitude: 0.5, PreOnsetSeconds: 0.75, PreOnsetFloorDB: &floor,
			AnalyzedSeconds: matchDefaults().AnalysisSeconds,
		},
	}
	if err := validateJitterTake(valid); err != nil {
		t.Fatalf("valid capture rejected: %v", err)
	}

	mono := valid
	mono.Format.Channels = 1
	if err := validateJitterTake(mono); err == nil || !strings.Contains(err.Error(), "stereo") {
		t.Fatalf("mono capture error = %v", err)
	}

	lowResolution := valid
	lowResolution.Format.BitDepth = 16
	if err := validateJitterTake(lowResolution); err == nil || !strings.Contains(err.Error(), "24-bit") {
		t.Fatalf("16-bit capture error = %v", err)
	}
}

// TestBootstrapIntervalHasWidthAtEveryModeCount covers the counts where the
// resampler used to be degenerate. Indexing by the low bits of a power-of-two
// LCG cycles through all n values in turn when n is a power of two, so every
// resample was the original sample and the interval had zero width — which reads
// as certainty.
func TestBootstrapIntervalHasWidthAtEveryModeCount(t *testing.T) {
	t.Parallel()

	for count := jitterMinimumModes; count <= 16; count++ {
		values := make([]float64, count)
		for index := range values {
			values[index] = float64(index + 1)
		}

		low, high := bootstrapMedianCI(values)
		if centre := median(values); low >= centre || high <= centre {
			t.Errorf("%d modes: interval %.2f-%.2f does not bracket the median %.2f",
				count, low, high, centre)
		}
	}
}

// TestJitterEstimateIsUnbiased averages the recommendation over many synthetic
// captures with a known spread. Three group means, a level slope and a per-hit
// common shift are all fitted out of the same residuals, and each takes some of
// the variation being measured with it.
func TestJitterEstimateIsUnbiased(t *testing.T) {
	t.Parallel()

	const (
		plantedCents = 5.0
		captures     = 300
	)

	groups := jitterGroups()

	for _, modes := range [][]float64{
		{150, 240, 360},
		{150, 240, 360, 510},
		{150, 240, 360, 510, 690, 870, 1080},
	} {
		rng := rand.New(rand.NewSource(1))
		sum := 0.0

		for range captures {
			hits := syntheticJitterHits(groups, modes,
				func(_, _, _ int, _ float64) (float64, float64) {
					return plantedCents * rng.NormFloat64(), 0
				})

			report, err := analyzeJitter(groups, hits, 7.5)
			if err != nil {
				t.Fatal(err)
			}

			sum += report.RecommendedJitterSDCents
		}

		if got := sum / captures; math.Abs(got-plantedCents) > 0.04*plantedCents {
			t.Errorf("%d modes: mean estimate %.2f cents, want the planted %.2f",
				len(modes), got, plantedCents)
		}
	}
}

// TestJitterPairingSurvivesAMisreadBase gives a third of the hits one channel
// whose base is the second mode, which is what happens on a real take whenever
// the fundamental falls outside the base window in one microphone.
func TestJitterPairingSurvivesAMisreadBase(t *testing.T) {
	t.Parallel()

	groups := jitterGroups()
	modes := []float64{150, 240, 360, 510}
	hits := syntheticJitterHits(groups, modes,
		func(_, _, _ int, _ float64) (float64, float64) { return 0, 0 })

	for index := range hits {
		if index%3 == 0 {
			hits[index].left.BaseHz = hits[index].left.Partials[1].FrequencyHz
		}
	}

	report, err := analyzeJitter(groups, hits, 7.5)
	if err != nil {
		t.Fatalf("analyzeJitter() error = %v", err)
	}

	if report.ReliableModes != len(modes) {
		t.Errorf("%d reliable modes, want all %d", report.ReliableModes, len(modes))
	}
}

func TestJitterCaptureRefusesASpacedPair(t *testing.T) {
	t.Parallel()

	floor := -60.0
	spaced := Take{
		Format: Format{
			Channels: 2, SampleRateHz: 48_000, BitDepth: 24,
			ChannelDelaySamples: -3, ChannelCorrelation: 0.9,
		},
		Health: Health{
			PeakAmplitude: 0.5, PreOnsetSeconds: 0.75, PreOnsetFloorDB: &floor,
			AnalyzedSeconds: matchDefaults().AnalysisSeconds,
		},
	}

	if err := validateJitterTake(spaced); err == nil || !strings.Contains(err.Error(), "spaced") {
		t.Fatalf("spaced pair error = %v", err)
	}
}
