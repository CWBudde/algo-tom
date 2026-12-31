package physical

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// The documents under testdata were written by the encoders that shipped each
// schema, not by marshalling today's struct under an old version number. That
// difference is the point: today's struct always writes an attack block, so a
// test built from it cannot notice that versions 1 to 7 never had one.
func decodeStoredConfig(t *testing.T, version int) PhysicalDrum {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(
		"testdata",
		fmt.Sprintf("config-v%02d.json", version),
	))
	if err != nil {
		t.Fatal(err)
	}

	config, err := DecodeConfig(data)
	if err != nil {
		t.Fatalf("DecodeConfig(v%d) error = %v", version, err)
	}

	return config
}

func TestDecodeConfigReadsEveryStoredVersion(t *testing.T) {
	t.Parallel()

	for version := legacyConfigVersion; version < ConfigVersion; version++ {
		t.Run(fmt.Sprintf("v%d", version), func(t *testing.T) {
			t.Parallel()

			config := decodeStoredConfig(t, version)
			if config.Version != ConfigVersion {
				t.Fatalf("version = %d, want %d", config.Version, ConfigVersion)
			}

			model, err := NewDoubleHead(config)
			if err != nil {
				t.Fatal(err)
			}

			if err := model.Trigger(1); err != nil {
				t.Fatal(err)
			}

			buffer := make([]float64, 2048)
			model.Render(buffer)

			if index := firstNonFinite(buffer); index >= 0 {
				t.Fatalf("sample %d is not finite", index)
			}
		})
	}
}

// The attack layer arrived with version 8. A document from before it must not
// acquire a noise burst nobody saved, but what it does acquire has to be a layer
// that works once somebody switches it on.
func TestDecodeConfigLeavesTheAttackOffWhereThereWasNone(t *testing.T) {
	t.Parallel()

	for version := legacyConfigVersion; version <= fittedCavityConfigVersion; version++ {
		attack := decodeStoredConfig(t, version).Attack

		want := earlierDrum().Attack
		want.Enabled = false

		if attack != want {
			t.Errorf("v%d attack = %#v, want %#v", version, attack, want)
		}
	}

	if !decodeStoredConfig(t, radiatedAccelerationVersion).Attack.Enabled {
		t.Error("v8 stored an enabled attack and lost it")
	}
}

// TestOldDocumentsKeepTheGainOfTheirStrike pins the gain the migrations write. It
// was fitted to a full strike of 3 m/s, which is what those documents carry, so it
// must not follow the default when a harder strike moves that.
func TestOldDocumentsKeepTheGainOfTheirStrike(t *testing.T) {
	t.Parallel()

	for version := legacyConfigVersion; version <= fittedCavityConfigVersion; version++ {
		legacy := earlierDrum()
		legacy.Version = version
		legacy.Strike.VelocityMPerS = 3
		legacy.Pickup.OutputGain = 0.6

		data, err := json.Marshal(legacy)
		if err != nil {
			t.Fatal(err)
		}

		decoded, err := DecodeConfig(data)
		if err != nil {
			t.Fatalf("version %d: %v", version, err)
		}

		if decoded.Pickup.OutputGain != 0.0048 {
			t.Errorf("version %d: output gain = %v, want 0.0048", version, decoded.Pickup.OutputGain)
		}
	}
}

// TestStoredDocumentsDecodeToTheirOldValues compares every field with what v0.2.0
// decoded the same documents to, so that no default that moves later can move an old
// drum with it. The reference file was written by that release's own decoder.
func TestStoredDocumentsDecodeToTheirOldValues(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile(filepath.Join("testdata", "config-decoded-v0.2.0.json"))
	if err != nil {
		t.Fatal(err)
	}

	var decodedThen map[string]json.RawMessage
	if err := json.Unmarshal(data, &decodedThen); err != nil {
		t.Fatal(err)
	}

	for version := legacyConfigVersion; version < ConfigVersion; version++ {
		var want PhysicalDrum
		if err := json.Unmarshal(decodedThen[fmt.Sprintf("v%02d", version)], &want); err != nil {
			t.Fatal(err)
		}

		if got := decodeStoredConfig(t, version); !reflect.DeepEqual(got, want) {
			t.Errorf("v%d decodes to\n%#v\nbut was\n%#v", version, got, want)
		}
	}
}

// TestDocumentsOfV020KeepTheirDrum covers the documents the version number cannot tell
// apart: v0.2.0 wrote version 11 too, without the fields that came later. Their absence
// has to mean the model of that release, all of it. The file is its encoded default.
func TestDocumentsOfV020KeepTheirDrum(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile(filepath.Join("testdata", "config-v11-v0.2.0.json"))
	if err != nil {
		t.Fatal(err)
	}

	got, err := DecodeConfig(data)
	if err != nil {
		t.Fatal(err)
	}

	if want := earlierDrum(); !reflect.DeepEqual(got, want) {
		t.Errorf("a v0.2.0 document decodes to\n%#v\nwant\n%#v", got, want)
	}

	for name, isAbsent := range map[string]bool{
		"airLoad":                   got.AirLoad == AirLoad{},
		"strike.restitution01":      got.Strike.Restitution01 == 0,
		"strike.contact.pulse":      got.Strike.Contact.Pulse == ContactPulseHalfSine,
		"nonlinearity.tensionLimit": got.Nonlinearity.TensionLimit == TensionLimitConfigured,
		"nonlinearity.coupling.form": got.Nonlinearity.Coupling.Form ==
			CouplingLocalQuartic,
		"attack.strengthExponent": got.Attack.StrengthExponent == 0,
		"attack.tiltDbPerOctave":  got.Attack.TiltDBPerOctave == 0,
		"pickup.model":            got.Pickup.Model == PickupTwoTerm,
	} {
		if !isAbsent {
			t.Errorf("a v0.2.0 document acquired %s", name)
		}
	}
}
