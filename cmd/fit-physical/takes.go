package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/cwbudde/algo-tom/physical/match"
)

// pathsFlag collects a repeatable file path, keeping the order it was given in.
//
// -reference used to be a single string and reads the same way when it is given
// once. Repeating it is what asks for a joint fit: one bank against every take,
// each with its own free velocity. The order is preserved so the report and the
// summary name the takes the way the caller listed them — which for a velocity
// series is the file order, and is the thing the fitted velocities are then
// compared against.
type pathsFlag struct {
	paths []string
}

func (p *pathsFlag) String() string {
	return strings.Join(p.paths, " ")
}

func (p *pathsFlag) Set(text string) error {
	path := strings.TrimSpace(text)
	if path == "" {
		return fmt.Errorf("%w: empty reference path", errInvalidFitOption)
	}

	p.paths = append(p.paths, path)

	return nil
}

// duplicate names the first path given twice, or "" when they are all distinct.
//
// A repeated take would be scored twice and would weight that hit double in the
// mean, silently. Refused rather than deduplicated: a caller who listed a file
// twice meant something, and neither guess is safe.
//
// Checked here rather than in Set because flag wraps a Set error with %v, which
// severs the chain errors.Is walks — the caller would get an unidentifiable
// error instead of an invalid option.
func (p *pathsFlag) duplicate() string {
	seen := make(map[string]bool, len(p.paths))

	for _, path := range p.paths {
		if seen[path] {
			return path
		}

		seen[path] = true
	}

	return ""
}

// ReferenceInfo records what was measured, so a report can be read a year
// later without the file beside it.
type ReferenceInfo struct {
	Path         string  `json:"path"`
	Channel      string  `json:"channel"`
	SampleRateHz float64 `json:"sampleRateHz"`
	Channels     int     `json:"channels"`
	BitDepth     int     `json:"bitDepth"`
	Frames       int     `json:"frames"`
}

// loadTakes reads and measures recordings that have to share one sample rate.
func loadTakes(paths []string, channel match.Channel, chosen bool, options match.Options) (
	[]ReferenceInfo, []match.Features, float64, error,
) {
	var (
		info         = make([]ReferenceInfo, len(paths))
		targets      = make([]match.Features, len(paths))
		sampleRateHz float64
	)

	for index, path := range paths {
		reference, err := match.LoadReferenceExplicit(path, channel, chosen)
		if err != nil {
			if errors.Is(err, match.ErrChannelNotChosen) {
				return nil, nil, 0, fmt.Errorf("%w: %w", errInvalidFitOption, err)
			}

			return nil, nil, 0, err
		}

		// Every take is rendered from one buffer at one rate, and a resampler
		// is not allowed anywhere in the measurement path on either side. A
		// series recorded at two rates is therefore refused rather than
		// converted — and in practice means two different sessions have been
		// listed as one drum, which is the more useful thing to be told.
		if index == 0 {
			sampleRateHz = reference.SampleRateHz
		} else if reference.SampleRateHz != sampleRateHz {
			return nil, nil, 0, fmt.Errorf("%w: %s is %g Hz but %s is %g Hz",
				errInvalidFitOption, path, reference.SampleRateHz, paths[0], sampleRateHz)
		}

		target, err := match.Extract(reference.Samples, reference.SampleRateHz, options)
		if err != nil {
			return nil, nil, 0, fmt.Errorf("measure reference %s: %w", path, err)
		}

		info[index] = ReferenceInfo{
			Path:         path,
			Channel:      string(channel),
			SampleRateHz: reference.SampleRateHz,
			Channels:     reference.Channels,
			BitDepth:     reference.BitDepth,
			Frames:       len(reference.Samples),
		}
		targets[index] = target
	}

	return info, targets, sampleRateHz, nil
}
