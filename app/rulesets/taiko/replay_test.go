package taiko

import (
	"crypto/md5"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/wieku/danser-go/app/beatmap"
	"github.com/wieku/rplpa"
)

func TestLoadNativeReplay(t *testing.T) {
	mapData := []byte(`osu file format v14
[General]
Mode: 1
AudioFilename: audio.ogg
[Metadata]
Title:Fixture
[Difficulty]
SliderMultiplier:1.4
[TimingPoints]
0,500,4,1,0,100,1,0
400,-50,4,1,0,100,0,0
500,300,4,1,0,100,1,0
[HitObjects]
256,192,1000,8,0,1500,0:0:0:0:
256,192,450,2,4,L|300:192,2,140,0|0|0,0:0|0:0|0:0,0:0:0:0:roll.wav
256,192,200,5,12,0:0:0:0:
256,192,200,1,0,0:0:0:0:
`)
	dir := t.TempDir()
	mapPath := filepath.Join(dir, "map.OSU")
	if err := os.WriteFile(mapPath, mapData, 0600); err != nil {
		t.Fatal(err)
	}
	replay := &rplpa.Replay{
		PlayMode:   beatmap.ModeTaiko,
		OsuVersion: 20250301,
		BeatmapMD5: fmt.Sprintf("%X", md5.Sum(mapData)),
		ReplayData: []*rplpa.ReplayData{
			{Time: 0, KeyPressed: &rplpa.KeyPressed{LeftClick: true}},
			{Time: 10, KeyPressed: &rplpa.KeyPressed{}},
		},
	}
	replayPath := writeReplay(t, dir, replay)
	loaded, err := LoadReplay(replayPath, "", dir)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.BeatmapPath != mapPath || loaded.Map.Metadata.Name != "Fixture" || loaded.Map.Metadata.Length != 1500 {
		t.Fatalf("unexpected beatmap: %s, title %q, length %d", loaded.BeatmapPath, loaded.Map.Metadata.Name, loaded.Map.Metadata.Length)
	}
	wantNotes := []beatmap.TaikoNote{
		{Kind: beatmap.TaikoRim, StartTime: 200, EndTime: 200, Strong: true, HitSound: 12, HitSample: "0:0:0:0:"},
		{Kind: beatmap.TaikoCentre, StartTime: 200, EndTime: 200, HitSample: "0:0:0:0:"},
		{Kind: beatmap.TaikoDrumroll, StartTime: 450, EndTime: 950, Strong: true, HitSound: 4, HitSample: "0:0:0:0:roll.wav"},
		{Kind: beatmap.TaikoSwell, StartTime: 1000, EndTime: 1500, HitSample: "0:0:0:0:"},
	}
	if !reflect.DeepEqual(loaded.Map.Notes, wantNotes) {
		t.Fatalf("notes = %+v, want %+v", loaded.Map.Notes, wantNotes)
	}
	if want := []ActionChange{{Time: 0, Pressed: LeftCentre}, {Time: 10, Released: LeftCentre}}; !reflect.DeepEqual(loaded.Actions, want) {
		t.Fatalf("actions = %+v, want %+v", loaded.Actions, want)
	}

	if err := os.WriteFile(mapPath, append(mapData, '\n'), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadReplay(replayPath, mapPath, ""); err == nil || !strings.Contains(err.Error(), "does not match replay hash") {
		t.Fatalf("expected an explicit hash mismatch, got %v", err)
	}
	if _, err := LoadReplay(replayPath, "", dir); err == nil || !strings.Contains(err.Error(), "no .osu file") {
		t.Fatalf("expected a missing map error, got %v", err)
	}
	replay.PlayMode = 0
	if _, err := LoadReplay(writeReplay(t, dir, replay), mapPath, ""); err == nil || !strings.Contains(err.Error(), "expected a Taiko replay") {
		t.Fatalf("expected wrong replay mode error, got %v", err)
	}
	standardMap := []byte(strings.Replace(string(mapData), "Mode: 1", "Mode: 0", 1))
	if err := os.WriteFile(mapPath, standardMap, 0600); err != nil {
		t.Fatal(err)
	}
	replay.PlayMode = beatmap.ModeTaiko
	replay.BeatmapMD5 = fmt.Sprintf("%x", md5.Sum(standardMap))
	if _, err := LoadReplay(writeReplay(t, dir, replay), "", dir); err == nil || !strings.Contains(err.Error(), "standard-to-Taiko converts") {
		t.Fatalf("expected unsupported conversion error, got %v", err)
	}
}

func TestDecodeActionsPreservesSimultaneousAndTiedChanges(t *testing.T) {
	frames := []*rplpa.ReplayData{
		{Time: 0, MouseX: 256, MouseY: -500, KeyPressed: &rplpa.KeyPressed{}},
		{Time: 90, MouseX: 256, MouseY: -500, KeyPressed: &rplpa.KeyPressed{}},
		{Time: 10, KeyPressed: &rplpa.KeyPressed{LeftClick: true, Key1: true}},
		{Time: 0, KeyPressed: &rplpa.KeyPressed{LeftClick: true, RightClick: true, Key2: true}},
		{Time: 7, KeyPressed: &rplpa.KeyPressed{LeftClick: true, RightClick: true, Key2: true}},
		{Time: -12345, KeyPressed: &rplpa.KeyPressed{}},
		{Time: 3, KeyPressed: &rplpa.KeyPressed{}},
	}
	want := []ActionChange{
		{Time: 100, Pressed: LeftCentre | RightCentre},
		{Time: 100, Pressed: LeftRim | RightRim, Released: RightCentre},
		{Time: 110, Released: LeftCentre | LeftRim | RightRim},
	}
	actions, err := decodeActions(frames)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(actions, want) {
		t.Fatalf("actions = %+v, want %+v", actions, want)
	}
}

func TestDecodeActionsRejectsMissingFrames(t *testing.T) {
	if _, err := decodeActions(nil); err == nil {
		t.Fatal("expected an error for an empty replay")
	}
}

func writeReplay(t *testing.T, dir string, replay *rplpa.Replay) string {
	t.Helper()
	data, err := rplpa.WriteReplay(replay)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "fixture.osr")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
