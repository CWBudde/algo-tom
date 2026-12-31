package main

import (
	"testing"

	"github.com/cwbudde/algo-tom/physical"
	"github.com/cwbudde/algo-tom/tomparams"
)

// TestSeedErrorReadsTheDrumsOwnFrequencies holds the shortcuts modeFrequencyError takes
// to what they claim: none of them moves a mode.
func TestSeedErrorReadsTheDrumsOwnFrequencies(t *testing.T) {
	t.Parallel()

	config, err := tomparams.Config(defaultBank(t), tomparams.NeutralDecayAmount, 44100)
	if err != nil {
		t.Fatal(err)
	}

	want, err := physical.GenerateDrumModes(config)
	if err != nil {
		t.Fatal(err)
	}

	got, err := physical.GenerateDrumModes(frequenciesOnly(config))
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != len(want) {
		t.Fatalf("%d modes, the drum has %d", len(got), len(want))
	}

	for index := range want {
		if got[index].FrequencyHz != want[index].FrequencyHz {
			t.Errorf("mode %d at %v Hz, the drum has it at %v Hz",
				index, got[index].FrequencyHz, want[index].FrequencyHz)
		}
	}
}
