package skin

import (
	"encoding/json"
	"testing"
)

func TestLazerRankDebounceAndCompletion(t *testing.T) {
	var rank LazerRank
	assets := LazerHUDAssets{}
	rank.Update(0, "SS", false, assets, false)
	rank.Update(1499, "S", false, assets, false)
	if rank.current != "SS" || rank.previous != "" {
		t.Fatalf("initial rank changed too early: %+v", rank)
	}
	rank.Update(1500, "S", false, assets, false)
	if rank.current != "S" || rank.previous != "SS" {
		t.Fatalf("debounced rank transition was lost: %+v", rank)
	}
	rank.Update(1550, "A", true, assets, false)
	if rank.current != "A" || rank.previous != "S" {
		t.Fatalf("completion did not apply the final rank: %+v", rank)
	}
	rank.Update(1600, "F", false, assets, false)
	if rank.current != "F" || rank.previous != "A" {
		t.Fatalf("failure did not replace the current rank: %+v", rank)
	}
	rank.Update(0, "SS", false, assets, true)
	if rank.previous != "" || rank.current != "SS" {
		t.Fatalf("restart retained a pending transition: %+v", rank)
	}
}

func TestRankSampleAndArgonSettings(t *testing.T) {
	var c LazerComponent
	if err := json.Unmarshal([]byte(`{"Type":"DefaultRankDisplay","Settings":{"play_samples":false,"wireframe_opacity":0,"bar_height":18,"invert_shear":true}}`), &c); err != nil {
		t.Fatal(err)
	}
	if c.PlaysRankSamples() || c.Settings.WireframeOpacity == nil || *c.Settings.WireframeOpacity != 0 ||
		c.Settings.BarHeight == nil || *c.Settings.BarHeight != 18 || !c.Settings.InvertShear {
		t.Fatalf("explicit widget settings were lost: %+v", c.Settings)
	}
	if !(LazerComponent{Type: "LegacyRankDisplay"}).PlaysRankSamples() {
		t.Fatal("legacy rank samples should be enabled when the setting is omitted")
	}
}
