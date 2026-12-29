package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/cwbudde/algo-tom/physical/match"
)

const (
	jitterManifestVersion   = 1
	jitterMinimumGroups     = 3
	jitterMinimumGroupHits  = 12
	jitterReliableFraction  = 0.8
	jitterMinimumModes      = 3
	jitterMinimumEffectCent = 1
	jitterBootstrapSamples  = 2000
	jitterMinimumPreRoll    = 0.5

	// jitterBaseTolerance is how far a hit's base may sit from the capture's
	// before it is taken to be another partial: 4 % is 68 cents, which holds the
	// level-dependent shift of a hard hit and not the neighbouring mode.
	jitterBaseTolerance = 0.04
)

// JitterManifest names repeated-hit groups without making filename order carry
// experimental meaning. Paths are relative to the manifest, so the capture can
// be moved as one directory without rewriting its evidence.
type JitterManifest struct {
	Version int                   `json:"version"`
	Groups  []JitterManifestGroup `json:"groups"`
}

type JitterManifestGroup struct {
	Name  string   `json:"name"`
	Files []string `json:"files"`
}

// JitterReport separates three things a raw frequency spread conflates: the
// level-dependent common movement of a struck head, channel disagreement in the
// estimator, and the residual per-mode event variation N10 proposes modelling.
type JitterReport struct {
	ManifestPath string              `json:"manifestPath"`
	Groups       []JitterGroupReport `json:"groups"`
	Modes        []JitterModeReport  `json:"modes"`

	ReliableModes              int     `json:"reliableModes"`
	CommonDetuneSDCents        float64 `json:"commonDetuneSDCents"`
	RawResidualSDCents         float64 `json:"rawResidualSDCents"`
	EstimatorSDCents           float64 `json:"estimatorSDCents"`
	RecommendedJitterSDCents   float64 `json:"recommendedJitterSDCents"`
	ConfidenceLow95Cents       float64 `json:"confidenceLow95Cents"`
	ConfidenceHigh95Cents      float64 `json:"confidenceHigh95Cents"`
	Supported                  bool    `json:"supported"`
	Decision                   string  `json:"decision"`
	BootstrapSamples           int     `json:"bootstrapSamples"`
	MinimumReliableModePairs   int     `json:"minimumReliableModePairsPerGroup"`
	EstimatorVarianceRule      string  `json:"estimatorVarianceRule"`
	CommonDetuneReduction      string  `json:"commonDetuneReduction"`
	StrikeStrengthCompensation string  `json:"strikeStrengthCompensation"`
}

type JitterGroupReport struct {
	Name  string   `json:"name"`
	Files []string `json:"files"`
	Hits  int      `json:"hits"`
}

type JitterModeReport struct {
	MeanFrequencyHz         float64           `json:"meanFrequencyHz"`
	Pairs                   int               `json:"pairedHits"`
	GroupPairs              []JitterGroupPair `json:"groupPairs"`
	LevelSlopeCentsPerDB    float64           `json:"levelSlopeCentsPerDB"`
	RawResidualSDCents      float64           `json:"rawResidualSDCents"`
	EstimatorSDCents        float64           `json:"estimatorSDCents"`
	PhysicalResidualSDCents float64           `json:"physicalResidualSDCents"`
}

type JitterGroupPair struct {
	Name  string `json:"name"`
	Pairs int    `json:"pairs"`
}

type jitterHit struct {
	group    int
	path     string
	peakDB   float64
	left     Take
	right    Take
	fileName string
}

type jitterObservation struct {
	hit         int
	channel     int
	hz          float64
	alignmentHz float64
}

type jitterModeSeries struct {
	report    JitterModeReport
	residuals map[int]float64
	diffs     []float64
}

func measureJitterManifest(path string, options match.Options, base BaseRule) (JitterReport, error) {
	manifest, err := loadJitterManifest(path)
	if err != nil {
		return JitterReport{}, err
	}

	report := JitterReport{ManifestPath: path}
	hits := make([]jitterHit, 0, jitterMinimumGroups*jitterMinimumGroupHits)
	manifestDir := filepath.Dir(path)

	for groupIndex, group := range manifest.Groups {
		groupReport := JitterGroupReport{Name: group.Name, Files: slices.Clone(group.Files), Hits: len(group.Files)}
		report.Groups = append(report.Groups, groupReport)

		for _, relative := range group.Files {
			resolved := filepath.Join(manifestDir, filepath.FromSlash(relative))

			left, right, pairErr := measureJitterPair(resolved, options, base)
			if pairErr != nil {
				return JitterReport{}, pairErr
			}

			peakDB := 10 * math.Log10(left.Health.PeakAmplitude*right.Health.PeakAmplitude)
			hits = append(hits, jitterHit{
				group: groupIndex, path: resolved, peakDB: peakDB,
				left: left, right: right, fileName: relative,
			})
		}
	}

	measured, err := analyzeJitter(manifest.Groups, hits, options.MinSeparationHz/2)
	if err != nil {
		return JitterReport{}, err
	}

	measured.ManifestPath = path
	measured.Groups = report.Groups

	return measured, nil
}

func loadJitterManifest(path string) (JitterManifest, error) {
	file, err := os.Open(path)
	if err != nil {
		return JitterManifest{}, fmt.Errorf("open jitter manifest %s: %w", path, err)
	}
	defer file.Close() //nolint:errcheck // the decoder's read is the operation that can fail meaningfully.

	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()

	var manifest JitterManifest
	if err := decoder.Decode(&manifest); err != nil {
		return JitterManifest{}, fmt.Errorf("decode jitter manifest %s: %w", path, err)
	}

	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return JitterManifest{}, fmt.Errorf("decode jitter manifest %s: trailing JSON", path)
	}

	if manifest.Version != jitterManifestVersion {
		return JitterManifest{}, fmt.Errorf("jitter manifest version %d, want %d",
			manifest.Version, jitterManifestVersion)
	}

	if len(manifest.Groups) != jitterMinimumGroups {
		return JitterManifest{}, fmt.Errorf("jitter manifest has %d groups, want exactly %d",
			len(manifest.Groups), jitterMinimumGroups)
	}

	names := make(map[string]bool, len(manifest.Groups))
	files := make(map[string]bool, jitterMinimumGroups*jitterMinimumGroupHits)

	for _, group := range manifest.Groups {
		name := strings.TrimSpace(group.Name)
		if name == "" || names[name] {
			return JitterManifest{}, fmt.Errorf("jitter manifest group name %q is empty or duplicated", group.Name)
		}

		names[name] = true

		if len(group.Files) < jitterMinimumGroupHits {
			return JitterManifest{}, fmt.Errorf("jitter group %q has %d files, want at least %d",
				name, len(group.Files), jitterMinimumGroupHits)
		}

		for _, path := range group.Files {
			if path == "" || filepath.IsAbs(path) {
				return JitterManifest{}, fmt.Errorf("jitter group %q path %q must be non-empty and relative", name, path)
			}

			clean := filepath.Clean(filepath.FromSlash(path))
			if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) || files[clean] {
				return JitterManifest{}, fmt.Errorf("jitter manifest path %q escapes the capture or is duplicated", path)
			}

			files[clean] = true
		}
	}

	return manifest, nil
}

func measureJitterPair(path string, options match.Options, base BaseRule) (Take, Take, error) {
	left, err := measureTake(path, match.ChannelLeft, true, options, base, nil)
	if err != nil {
		return Take{}, Take{}, err
	}

	right, err := measureTake(path, match.ChannelRight, true, options, base, nil)
	if err != nil {
		return Take{}, Take{}, err
	}

	if err := validateJitterTake(left); err != nil {
		return Take{}, Take{}, fmt.Errorf("%s left channel: %w", path, err)
	}

	if err := validateJitterTake(right); err != nil {
		return Take{}, Take{}, fmt.Errorf("%s right channel: %w", path, err)
	}

	if left.Format.SampleRateHz != right.Format.SampleRateHz ||
		left.Format.BitDepth != right.Format.BitDepth || left.Format.Frames != right.Format.Frames {
		return Take{}, Take{}, fmt.Errorf("%s: channel formats disagree", path)
	}

	return left, right, nil
}

func validateJitterTake(take Take) error {
	if take.Format.Channels != 2 {
		return fmt.Errorf("capture has %d channels, want coincident stereo", take.Format.Channels)
	}

	if delay := take.Format.ChannelDelaySamples; max(delay, -delay) > match.CoincidentMaxDelaySamples {
		return fmt.Errorf("channels are %d samples apart, so this is a spaced pair and not coincident stereo", delay)
	}

	if take.Format.SampleRateHz != 48_000 || take.Format.BitDepth != 24 {
		return fmt.Errorf("capture is %.0f Hz/%d-bit, want 48000 Hz/24-bit",
			take.Format.SampleRateHz, take.Format.BitDepth)
	}

	if take.Health.PreOnsetSeconds < jitterMinimumPreRoll {
		return fmt.Errorf("pre-roll is %.3f s, want at least %.1f s",
			take.Health.PreOnsetSeconds, jitterMinimumPreRoll)
	}

	if take.Health.PreOnsetFloorDB == nil || *take.Health.PreOnsetFloorDB > quietFloorDB {
		return fmt.Errorf("pre-onset floor is absent or above %d dB", quietFloorDB)
	}

	if take.Health.ClippedSamples != 0 {
		return fmt.Errorf("capture has %d clipped samples", take.Health.ClippedSamples)
	}

	if take.Health.AnalyzedSeconds < match.DefaultOptions().AnalysisSeconds {
		return fmt.Errorf("capture has only %.3f s after onset", take.Health.AnalyzedSeconds)
	}

	if take.Health.PeakAmplitude <= 0 {
		return fmt.Errorf("capture has no measurable peak")
	}

	return nil
}

func analyzeJitter(groups []JitterManifestGroup, hits []jitterHit, toleranceHz float64) (JitterReport, error) {
	if len(groups) != jitterMinimumGroups {
		return JitterReport{}, fmt.Errorf("jitter analysis needs %d groups", jitterMinimumGroups)
	}

	observations, err := flattenJitterPartials(hits)
	if err != nil {
		return JitterReport{}, err
	}

	clusters := clusterJitterPartials(observations, toleranceHz)
	series := make([]jitterModeSeries, 0, len(clusters))
	requiredPairs := make([]int, len(groups))

	for index, group := range groups {
		requiredPairs[index] = max(10, int(math.Ceil(float64(len(group.Files))*jitterReliableFraction)))
	}

	for _, cluster := range clusters {
		candidate, ok := jitterSeries(cluster, groups, hits, requiredPairs)
		if ok {
			series = append(series, candidate)
		}
	}

	if len(series) < jitterMinimumModes {
		return JitterReport{}, fmt.Errorf("only %d modes are paired reliably across all groups, want at least %d",
			len(series), jitterMinimumModes)
	}

	var (
		common         = make([]float64, len(hits))
		retained       = make([]float64, len(hits))
		commonMeasured = make([]float64, 0, len(hits))
	)
	for hit := range hits {
		values := make([]float64, 0, len(series))
		for _, mode := range series {
			if value, ok := mode.residuals[hit]; ok {
				values = append(values, value)
			}
		}

		if len(values) != 0 {
			common[hit] = median(values)
			retained[hit] = varianceLeftByMedian(len(values))
			commonMeasured = append(commonMeasured, common[hit])
		}
	}

	physical := make([]float64, 0, len(series))
	raw := make([]float64, 0, len(series))
	estimator := make([]float64, 0, len(series))
	modes := make([]JitterModeReport, 0, len(series))

	for _, mode := range series {
		residuals := make([]float64, 0, len(mode.residuals))
		share := 0.0

		for hit, value := range mode.residuals {
			residuals = append(residuals, value-common[hit])
			share += retained[hit]
		}

		mode.report.RawResidualSDCents = jitterResidualSD(residuals, share, len(groups))
		mode.report.EstimatorSDCents = standardDeviation(mode.diffs) / 2
		variance := mode.report.RawResidualSDCents*mode.report.RawResidualSDCents -
			mode.report.EstimatorSDCents*mode.report.EstimatorSDCents
		mode.report.PhysicalResidualSDCents = math.Sqrt(max(0, variance))

		raw = append(raw, mode.report.RawResidualSDCents)
		estimator = append(estimator, mode.report.EstimatorSDCents)
		physical = append(physical, mode.report.PhysicalResidualSDCents)
		modes = append(modes, mode.report)
	}

	slices.SortFunc(modes, func(left, right JitterModeReport) int {
		return cmpFloat(left.MeanFrequencyHz, right.MeanFrequencyHz)
	})

	low, high := bootstrapMedianCI(physical)
	recommended := median(physical)
	rawMedian := median(raw)
	estimatorMedian := median(estimator)
	supported := recommended >= jitterMinimumEffectCent && low > 0 && rawMedian >= 2*estimatorMedian

	decision := fmt.Sprintf(
		"refuse jitter: median residual %.2f cents, 95%% CI %.2f-%.2f, estimator %.2f cents",
		recommended, low, high, estimatorMedian,
	)
	if supported {
		decision = fmt.Sprintf(
			"support a fixed %.2f-cent SD per-mode jitter: 95%% CI %.2f-%.2f, estimator %.2f cents",
			recommended, low, high, estimatorMedian,
		)
	}

	return JitterReport{
		Modes:                      modes,
		ReliableModes:              len(modes),
		CommonDetuneSDCents:        standardDeviation(commonMeasured),
		RawResidualSDCents:         rawMedian,
		EstimatorSDCents:           estimatorMedian,
		RecommendedJitterSDCents:   recommended,
		ConfidenceLow95Cents:       low,
		ConfidenceHigh95Cents:      high,
		Supported:                  supported,
		Decision:                   decision,
		BootstrapSamples:           jitterBootstrapSamples,
		MinimumReliableModePairs:   slices.Max(requiredPairs),
		EstimatorVarianceRule:      "variance of the left/right mean is variance(left-right)/4",
		CommonDetuneReduction:      "median level-corrected shift across reliable modes per hit",
		StrikeStrengthCompensation: "one cents-per-peak-dB slope per mode with a separate intercept per group",
	}, nil
}

// jitterResidualSD is the spread of one mode's residuals, corrected for what was
// fitted out of them. A mean per group and one level slope cost len(groups)+1
// degrees of freedom, and subtracting each hit's median leaves only part of the
// variance behind; share is the sum of that part over the hits. Uncorrected the
// estimate reads 11 to 16 % low at 36 hits, against a 1-cent decision threshold.
func jitterResidualSD(residuals []float64, share float64, groups int) float64 {
	freedom := len(residuals) - groups - 1
	if freedom < 1 || share <= 0 {
		return 0
	}

	average := mean(residuals)
	sum := 0.0

	for _, residual := range residuals {
		sum += (residual - average) * (residual - average)
	}

	return math.Sqrt(sum / (share * float64(freedom) / float64(len(residuals))))
}

// varianceLeftByMedian is the fraction of a unit variance that survives
// subtracting the median of count independent normal values from each of them:
// 1 - 2/count + var(median). The covariance of a value with the median is
// exactly 1/count; the variance of the median is its asymptote with a small-count
// offset that is within 0.01 of the tabulated values from three values up.
func varianceLeftByMedian(count int) float64 {
	offset := math.Pi/2 - 1
	if count%2 == 0 {
		offset = 1.3
	}

	size := float64(count)

	return 1 - 2/size + math.Pi/2/(size+offset)
}

// jitterAlignment is each hit's base frequency, as one number for both channels.
//
// It is only used to line partials up into modes. Taking every channel's own
// BaseHz for it let one microphone that missed the fundamental shift its whole
// table by the ratio of two modes, and no mode paired on that hit. Here the
// capture's median base is found again in each channel, and a hit where neither
// channel has it is left unscaled.
func jitterAlignment(hits []jitterHit) (float64, []float64, error) {
	logs := make([]float64, 0, 2*len(hits))

	for _, measurement := range hits {
		if measurement.left.BaseHz <= 0 || measurement.right.BaseHz <= 0 {
			return 0, nil, fmt.Errorf("%s has no base frequency in one or both channels", measurement.path)
		}

		logs = append(logs, math.Log2(measurement.left.BaseHz), math.Log2(measurement.right.BaseHz))
	}

	anchor := median(logs)
	bases := make([]float64, len(hits))

	for hit, measurement := range hits {
		found := make([]float64, 0, 2)

		for _, take := range []Take{measurement.left, measurement.right} {
			nearest := math.Inf(1)

			for _, row := range take.Partials {
				if offset := math.Log2(row.FrequencyHz) - anchor; math.Abs(offset) < math.Abs(nearest) {
					nearest = offset
				}
			}

			if math.Abs(nearest) <= math.Log2(1+jitterBaseTolerance) {
				found = append(found, nearest)
			}
		}

		bases[hit] = math.Exp2(anchor)
		if len(found) != 0 {
			bases[hit] = math.Exp2(anchor + mean(found))
		}
	}

	return math.Exp2(anchor), bases, nil
}

func flattenJitterPartials(hits []jitterHit) ([]jitterObservation, error) {
	anchorHz, bases, err := jitterAlignment(hits)
	if err != nil {
		return nil, err
	}

	var out []jitterObservation

	for hit, measurement := range hits {
		for _, row := range measurement.left.Partials {
			out = append(out, jitterObservation{
				hit: hit, channel: 0, hz: row.FrequencyHz,
				alignmentHz: row.FrequencyHz / bases[hit] * anchorHz,
			})
		}

		for _, row := range measurement.right.Partials {
			out = append(out, jitterObservation{
				hit: hit, channel: 1, hz: row.FrequencyHz,
				alignmentHz: row.FrequencyHz / bases[hit] * anchorHz,
			})
		}
	}

	sort.Slice(out, func(first, second int) bool {
		if out[first].alignmentHz != out[second].alignmentHz {
			return out[first].alignmentHz < out[second].alignmentHz
		}

		if out[first].hit != out[second].hit {
			return out[first].hit < out[second].hit
		}

		return out[first].channel < out[second].channel
	})

	return out, nil
}

func clusterJitterPartials(observations []jitterObservation, toleranceHz float64) [][]jitterObservation {
	var (
		clusters [][]jitterObservation
		current  []jitterObservation
		sum      float64
	)

	flush := func() {
		if len(current) != 0 {
			clusters = append(clusters, current)
		}

		current = nil
		sum = 0
	}

	for _, observation := range observations {
		meanHz := sum / float64(max(1, len(current)))

		duplicate := slices.ContainsFunc(current, func(existing jitterObservation) bool {
			return existing.hit == observation.hit && existing.channel == observation.channel
		})
		if len(current) != 0 && (math.Abs(observation.alignmentHz-meanHz) > toleranceHz || duplicate) {
			flush()
		}

		current = append(current, observation)
		sum += observation.alignmentHz
	}

	flush()

	return clusters
}

func jitterSeries(cluster []jitterObservation, groups []JitterManifestGroup, hits []jitterHit,
	required []int,
) (jitterModeSeries, bool) {
	pairs := make(map[int][2]float64)
	for _, observation := range cluster {
		pair := pairs[observation.hit]
		pair[observation.channel] = observation.hz
		pairs[observation.hit] = pair
	}

	counts := make([]int, len(groups))

	var logs []float64

	for hit, pair := range pairs {
		if pair[0] <= 0 || pair[1] <= 0 {
			continue
		}

		counts[hits[hit].group]++

		logs = append(logs, (math.Log2(pair[0])+math.Log2(pair[1]))/2)
	}

	for group, count := range counts {
		if count < required[group] {
			return jitterModeSeries{}, false
		}
	}

	meanLog := mean(logs)
	centsByHit := make(map[int]float64, len(logs))
	diffs := make([]float64, 0, len(logs))

	for hit, pair := range pairs {
		if pair[0] <= 0 || pair[1] <= 0 {
			continue
		}

		centsByHit[hit] = 600 * (math.Log2(pair[0]) + math.Log2(pair[1]) - 2*meanLog)
		diffs = append(diffs, 1200*math.Log2(pair[0]/pair[1]))
	}

	groupX := make([][]float64, len(groups))
	groupY := make([][]float64, len(groups))

	for hit, value := range centsByHit {
		group := hits[hit].group
		groupX[group] = append(groupX[group], hits[hit].peakDB)
		groupY[group] = append(groupY[group], value)
	}

	meanX := make([]float64, len(groups))
	meanY := make([]float64, len(groups))

	for group := range groups {
		meanX[group] = mean(groupX[group])
		meanY[group] = mean(groupY[group])
	}

	numerator, denominator := 0.0, 0.0

	for hit, value := range centsByHit {
		group := hits[hit].group
		dx := hits[hit].peakDB - meanX[group]
		numerator += dx * (value - meanY[group])
		denominator += dx * dx
	}

	slope := 0.0
	if denominator > 0 {
		slope = numerator / denominator
	}

	residuals := make(map[int]float64, len(centsByHit))

	for hit, value := range centsByHit {
		group := hits[hit].group
		residuals[hit] = value - meanY[group] - slope*(hits[hit].peakDB-meanX[group])
	}

	groupPairs := make([]JitterGroupPair, len(groups))
	for group := range groups {
		groupPairs[group] = JitterGroupPair{Name: groups[group].Name, Pairs: counts[group]}
	}

	return jitterModeSeries{
		report: JitterModeReport{
			MeanFrequencyHz:      math.Exp2(meanLog),
			Pairs:                len(logs),
			GroupPairs:           groupPairs,
			LevelSlopeCentsPerDB: slope,
		},
		residuals: residuals,
		diffs:     diffs,
	}, true
}

func bootstrapMedianCI(values []float64) (float64, float64) {
	if len(values) == 0 {
		return 0, 0
	}

	// Seeded, so a report is reproducible. Not a bare LCG reduced modulo the
	// count: its low bits cycle, which at a power-of-two count returns the
	// original sample every time and an interval of zero width.
	rng := rand.New(rand.NewPCG(0x9E3779B97F4A7C15, 0))
	medians := make([]float64, jitterBootstrapSamples)
	sample := make([]float64, len(values))

	for iteration := range medians {
		for index := range sample {
			sample[index] = values[rng.IntN(len(values))]
		}

		medians[iteration] = median(sample)
	}

	slices.Sort(medians)
	low := medians[int(0.025*float64(len(medians)-1))]
	high := medians[int(0.975*float64(len(medians)-1))]

	return low, high
}

func printJitter(writer io.Writer, report JitterReport) {
	_, _ = fmt.Fprintf(writer, "== trigger-frequency jitter across %d reliable modes\n", report.ReliableModes)
	for _, group := range report.Groups {
		_, _ = fmt.Fprintf(writer, "   %s: %d coincident-stereo hits\n", group.Name, group.Hits)
	}

	_, _ = fmt.Fprintf(writer,
		"   common detune SD %.2f cents; residual SD %.2f; estimator SD %.2f\n",
		report.CommonDetuneSDCents, report.RawResidualSDCents, report.EstimatorSDCents)

	_, _ = fmt.Fprintf(writer,
		"   recommended %.2f cents SD (95%% bootstrap %.2f-%.2f): %s\n",
		report.RecommendedJitterSDCents, report.ConfidenceLow95Cents,
		report.ConfidenceHigh95Cents, report.Decision)

	table := tabwriter.NewWriter(writer, 0, 0, 2, ' ', 0)

	_, _ = fmt.Fprintln(table, "   f (Hz)\tpairs\tlevel slope (cent/dB)\traw SD\testimator SD\tphysical SD")
	for _, mode := range report.Modes {
		_, _ = fmt.Fprintf(table, "   %.2f\t%d\t%+.3f\t%.2f\t%.2f\t%.2f\n",
			mode.MeanFrequencyHz, mode.Pairs, mode.LevelSlopeCentsPerDB,
			mode.RawResidualSDCents, mode.EstimatorSDCents, mode.PhysicalResidualSDCents)
	}

	_ = table.Flush()
}
