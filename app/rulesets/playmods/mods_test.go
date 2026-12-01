package playmods

import (
	"testing"

	"github.com/wieku/danser-go/app/beatmap"
	"github.com/wieku/rplpa"
)

func TestFixedRateAndPitch(t *testing.T) {
	c, err := Parse(beatmap.ModeTaiko, []rplpa.ModInfo{{Acronym: "NC", Settings: map[string]any{"speed_change": 1.35}}})
	if err != nil || c.Rate != 1.35 || c.Pitch != 1.5 {
		t.Fatalf("NC: %+v, %v", c, err)
	}
	for _, list := range [][]rplpa.ModInfo{
		{{Acronym: "NC"}, {Acronym: "HT"}}, {{Acronym: "DT", Settings: map[string]any{"speed_change": 0.75}}}, {{Acronym: "DA"}},
	} {
		if _, err := Parse(beatmap.ModeTaiko, list); err == nil {
			t.Errorf("accepted %v", list)
		}
	}
}
