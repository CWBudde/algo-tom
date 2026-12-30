package physical

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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

		want := DefaultPhysicalDrum().Attack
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
		legacy := DefaultPhysicalDrum()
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
