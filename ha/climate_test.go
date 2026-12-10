package ha

import (
	"testing"

	"github.com/billbatista/ha-daikin-smart-ac-br/daikin"
)

func TestParsePreset(t *testing.T) {
	tests := map[string]daikin.Port{
		PresetNone:    {},
		PresetBoost:   {Powerchill: 1},
		PresetEco:     {Econo: 1},
		PresetComfort: {Coanda: 1},
	}
	for want, port := range tests {
		if got := parsePreset(port); got != want {
			t.Errorf("parsePreset(%+v) = %q, want %q", port, got, want)
		}
	}
}

func TestPresetState(t *testing.T) {
	tests := map[string][3]int{ // powerchill, econo, coanda
		PresetNone:    {0, 0, 0},
		PresetBoost:   {1, 0, 0},
		PresetEco:     {0, 1, 0},
		PresetComfort: {0, 0, 1},
	}
	for preset, want := range tests {
		state, ok := presetState(preset)
		if !ok {
			t.Fatalf("presetState(%q) not ok", preset)
		}
		got := [3]int{*state.Powerchill, *state.Econo, *state.Coanda}
		if got != want {
			t.Errorf("presetState(%q) = %v, want %v", preset, got, want)
		}
	}
	if _, ok := presetState("bogus"); ok {
		t.Error("presetState(bogus) should not be ok")
	}
}

func TestParseFanModeQuiet(t *testing.T) {
	c := &Climate{}
	if got := c.parseFanMode(18); got != FanModeQuiet {
		t.Errorf("parseFanMode(18) = %q, want %q", got, FanModeQuiet)
	}
}
