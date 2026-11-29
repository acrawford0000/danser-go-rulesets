package audio

import (
	"slices"
	"testing"
)

func TestTaikoStrongStrikeRequiresOppositeHandOfSameColour(t *testing.T) {
	previous := taikoStrike{time: 100}
	for _, test := range []struct {
		hit    taikoStrike
		strong bool
	}{
		{taikoStrike{time: 100, right: true}, true},
		{taikoStrike{time: 130, right: true}, true},
		{taikoStrike{time: 130.01, right: true}, false},
		{taikoStrike{time: 110, right: false}, false},
		{taikoStrike{time: 110, right: true, rim: true}, false},
		{taikoStrike{time: 99, right: true}, false},
	} {
		if got := test.hit.followsOppositeHand(previous); got != test.strong {
			t.Errorf("strike %+v: strong=%v; want %v", test.hit, got, test.strong)
		}
	}
}

func TestTaikoStrongLayers(t *testing.T) {
	if got := taikoStrikeSounds(false, true); !slices.Equal(got, []taikoSound{taikoDon, taikoFinish}) {
		t.Fatalf("strong centre layers = %v", got)
	}
	if got := taikoStrikeSounds(true, true); !slices.Equal(got, []taikoSound{taikoKat, taikoWhistle}) {
		t.Fatalf("strong rim layers = %v", got)
	}
	if got := taikoStrikeSounds(true, false); !slices.Equal(got, []taikoSound{taikoKat}) {
		t.Fatalf("ordinary rim layers = %v", got)
	}
}
