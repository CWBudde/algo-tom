package main

import (
	"fmt"

	"github.com/cwbudde/algo-tom/physical/match"
)

// readRecordings measures the takes of a report again, with their noise.
func readRecordings(read report) ([]match.Features, error) {
	options := read.Options
	options.Noise = match.RecordedNoise()

	recordings := make([]match.Features, len(read.References))

	for take, named := range read.References {
		loaded, err := match.LoadReference(named.Path, match.ChannelMono)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", named.Path, err)
		}

		recordings[take], err = match.Extract(loaded.Samples, loaded.SampleRateHz, options)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", named.Path, err)
		}
	}

	return recordings, nil
}

// noisyShares is, for each window and band, the share of takes in which at least half
// of the energy is noise.
func noisyShares(recordings []match.Features) grid {
	shares := make(grid, len(recordings[0].Windows))

	for window := range shares {
		shares[window] = make([]float64, len(recordings[0].BandCentresHz))

		for _, take := range recordings {
			for band, noise := range take.NoisePower {
				if noise >= noiseShare*take.Windows[window].BandPower[band] {
					shares[window][band] += 1 / float64(len(recordings))
				}
			}
		}
	}

	return shares
}
