package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"os"

	"github.com/cwbudde/algo-dsp/measure/loudness"
	"github.com/cwbudde/algo-tom/physical"
	"github.com/cwbudde/algo-tom/tomparams"
	"github.com/cwbudde/wav"
)

const (
	sampleRateHz = 48_000

	// oldPickupRadius01 is where v0.2.0 put the microphone. The knob's default said so
	// and not the drum's, so the frozen document has another number.
	oldPickupRadius01 = 0.32

	// pitchWindowDB is match.DefaultOptions' GlidePartialWindowDB, the window every
	// pitch in this repository is read through.
	pitchWindowDB = 20

	// clipPeak is what the louder of a pair peaks at.
	clipPeak = 0.9

	// fadeSeconds takes the ring out before the clip ends, so that no click does.
	fadeSeconds = 0.3
)

// phrase is what is heard: a soft stroke and a full one, because some of the changes
// speak only when the drum is struck hard and one alters how it answers strength.
var phrase = []struct{ velocity, seconds float64 }{{0.4, 1.2}, {1, 2}}

// change is one item of PLAN.md that altered the shipped sound.
type change struct {
	ID    string
	Title string
	// takeBack sets everything the item changed to what it was in old.
	takeBack func(drum *physical.PhysicalDrum, old physical.PhysicalDrum)
}

// changes are N23 to N27. TestTheFiveChangesAreAllThatChanged holds them against the
// drum of v0.2.0, so a setting cannot be missing from all five.
var changes = []change{
	{ID: "N23", Title: "air spring, mass of the air and stiffness of the film", takeBack: func(drum *physical.PhysicalDrum, old physical.PhysicalDrum) {
		drum.Cavity.StiffnessScale = old.Cavity.StiffnessScale
		drum.AirLoad.MassScale = old.AirLoad.MassScale
		drum.Batter.BendingStiffnessNM = old.Batter.BendingStiffnessNM
		drum.Resonant.BendingStiffnessNM = old.Resonant.BendingStiffnessNM
		// The tensions went up to keep the pitch under the heavier air.
		drum.Batter.TensionNPerM = old.Batter.TensionNPerM
		drum.Resonant.TensionNPerM = old.Resonant.TensionNPerM
	}},
	{ID: "N24", Title: "losses: how long each partial rings", takeBack: func(drum *physical.PhysicalDrum, old physical.PhysicalDrum) {
		drum.AirLoad.RadiationScale = old.AirLoad.RadiationScale
		drum.Cavity.LossPerSecond = old.Cavity.LossPerSecond
		takeBackLosses(&drum.Batter, old.Batter)
		takeBackLosses(&drum.Resonant, old.Resonant)
	}},
	{ID: "N25", Title: "the stroke: pulse shape, rebound and strength", takeBack: func(drum *physical.PhysicalDrum, old physical.PhysicalDrum) {
		drum.Strike = old.Strike
	}},
	{ID: "N26", Title: "pitch bend and coupling between the modes", takeBack: func(drum *physical.PhysicalDrum, old physical.PhysicalDrum) {
		drum.Nonlinearity = old.Nonlinearity
	}},
	{ID: "N27", Title: "microphone and attack noise", takeBack: func(drum *physical.PhysicalDrum, old physical.PhysicalDrum) {
		gain := drum.Pickup.OutputGain
		drum.Pickup, drum.Attack = old.Pickup, old.Attack
		drum.Pickup.OutputGain = gain
	}},
}

func takeBackLosses(head *physical.Head, old physical.Head) {
	head.Loss0PerSecond = old.Loss0PerSecond
	head.Loss1MPerSecond = old.Loss1MPerSecond
	head.Loss2M2PerSecond = old.Loss2M2PerSecond
	head.RadiationLossPerSecond = old.RadiationLossPerSecond
	head.ModeDecayCorrections = old.ModeDecayCorrections
}

// loadDrums returns the drum that ships and the one that did until v0.2.0.
func loadDrums(oldPath string) (shipped, old physical.PhysicalDrum, err error) {
	shipped, err = tomparams.Config(tomparams.Defaults(), tomparams.NeutralDecayAmount, sampleRateHz)
	if err != nil {
		return shipped, old, fmt.Errorf("the shipped drum: %w", err)
	}

	document, err := os.ReadFile(oldPath)
	if err != nil {
		return shipped, old, fmt.Errorf("the drum of v0.2.0 (run this from the repository root): %w", err)
	}

	old, err = physical.DecodeConfig(document)
	if err != nil {
		return shipped, old, fmt.Errorf("%s: %w", oldPath, err)
	}

	old.Pickup.Radius01 = oldPickupRadius01

	return shipped, old, nil
}

// variant is the shipped drum with one change taken back and its pitch kept.
func variant(shipped, old physical.PhysicalDrum, taken change) (physical.PhysicalDrum, error) {
	drum := shipped
	taken.takeBack(&drum, old)

	want, err := physical.PitchHz(shipped, pitchWindowDB)
	if err != nil {
		return drum, fmt.Errorf("%s: %w", taken.ID, err)
	}

	got, err := physical.PitchHz(drum, pitchWindowDB)
	if err != nil {
		return drum, fmt.Errorf("%s: %w", taken.ID, err)
	}

	if got == want {
		return drum, nil
	}

	tension := drum.Batter.TensionNPerM

	drum.Batter.TensionNPerM, err = physical.TensionForPitch(drum, want, pitchWindowDB, tension/2, tension*2)
	if err != nil {
		return drum, fmt.Errorf("%s: %w", taken.ID, err)
	}

	return drum, nil
}

// soundPair is one phrase on two drums, equally loud.
type soundPair struct{ after, before []float64 }

func renderPair(after, before physical.PhysicalDrum) (soundPair, error) {
	var pair soundPair

	for _, side := range []struct {
		drum    physical.PhysicalDrum
		samples *[]float64
	}{{after, &pair.after}, {before, &pair.before}} {
		samples, err := play(side.drum)
		if err != nil {
			return pair, err
		}

		level, err := integratedLoudness(samples)
		if err != nil {
			return pair, err
		}

		scale(samples, math.Pow(10, -level/20))
		*side.samples = samples
	}

	common := clipPeak / max(peak(pair.after), peak(pair.before))
	scale(pair.after, common)
	scale(pair.before, common)

	return pair, nil
}

func play(drum physical.PhysicalDrum) ([]float64, error) {
	model, err := physical.NewDoubleHead(drum)
	if err != nil {
		return nil, err
	}

	var samples []float64

	for _, stroke := range phrase {
		ring := make([]float64, int(stroke.seconds*sampleRateHz))

		if err := model.Trigger(stroke.velocity); err != nil {
			return nil, err
		}

		model.Render(ring)
		samples = append(samples, ring...)
	}

	const fade = int(fadeSeconds * sampleRateHz)
	for i := range fade {
		samples[len(samples)-1-i] *= float64(i) / float64(fade)
	}

	return samples, nil
}

// integratedLoudness is the level a listener hears, in LUFS (ITU-R BS.1770).
func integratedLoudness(samples []float64) (float64, error) {
	meter, err := loudness.NewIntegratedAnalyzer(loudness.IntegratedConfig{
		SampleRate: sampleRateHz, Channels: 1, MaxFrames: int64(len(samples)),
	})
	if err != nil {
		return 0, err
	}

	const block = 65_536 // the most the meter takes at once

	for start := 0; start < len(samples); start += block {
		end := min(start+block, len(samples))
		if err := meter.ProcessPlanar([][]float64{samples[start:end]}); err != nil {
			return 0, err
		}
	}

	if _, err := meter.FinishStep(math.MaxInt32); err != nil {
		return 0, err
	}

	result, err := meter.Result()

	return result.LUFS, err
}

func peak(samples []float64) float64 {
	loudest := 0.0
	for _, sample := range samples {
		loudest = max(loudest, math.Abs(sample))
	}

	return loudest
}

func scale(samples []float64, factor float64) {
	for i := range samples {
		samples[i] *= factor
	}
}

// clipPair is a soundPair as the WAV files the browser plays.
type clipPair struct{ after, before []byte }

func (pair soundPair) encode() (clipPair, error) {
	after, err := encodeWAV(pair.after)
	if err != nil {
		return clipPair{}, err
	}

	before, err := encodeWAV(pair.before)

	return clipPair{after: after, before: before}, err
}

func encodeWAV(samples []float64) ([]byte, error) {
	var file memoryFile

	if err := wav.EncodeSamples(&file, samples, sampleRateHz, 16, 1, 1); err != nil {
		return nil, err
	}

	return bytes.Clone(file.content), nil
}

// memoryFile is the io.WriteSeeker the encoder needs to go back to its header.
type memoryFile struct {
	content []byte
	at      int
}

func (f *memoryFile) Write(data []byte) (int, error) {
	if missing := f.at + len(data) - len(f.content); missing > 0 {
		f.content = append(f.content, make([]byte, missing)...)
	}

	f.at += copy(f.content[f.at:], data)

	return len(data), nil
}

func (f *memoryFile) Seek(offset int64, whence int) (int64, error) {
	switch whence {
	case io.SeekCurrent:
		offset += int64(f.at)
	case io.SeekEnd:
		offset += int64(len(f.content))
	}

	if offset < 0 {
		return 0, errors.New("seek before the start")
	}

	f.at = int(offset)

	return offset, nil
}
