package skin

import (
	"bufio"
	"strings"
	"testing"
)

func TestModeINIUsesTheMatchingManiaSection(t *testing.T) {
	input := "[General]\nName: Example\n[Mania]\nKeys: 4\nHitPosition: 400\n[Mania]\nKeys: 7\nHitPosition: 460 // pixels\n[CatchTheBeat]\nHyperDash: 255,0,0\n"
	if got := readModeINI(bufio.NewScanner(strings.NewReader(input)), "Mania", "7"); got["hitposition"] != "460" {
		t.Fatalf("wrong 7K section: %v", got)
	}
	if got := readModeINI(bufio.NewScanner(strings.NewReader(input)), "CatchTheBeat", ""); got["hyperdash"] != "255,0,0" {
		t.Fatalf("wrong Catch section: %v", got)
	}
}
