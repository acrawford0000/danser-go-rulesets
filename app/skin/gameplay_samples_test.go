package skin

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/wieku/danser-go/framework/bass"
	"github.com/wieku/danser-go/framework/files"
)

func TestGameplaySampleSourceOrder(t *testing.T) {
	bass.Init(true)

	newSource := func(label string, names ...string) gameplaySampleSource {
		t.Helper()
		dir := t.TempDir()
		// A short but valid silent WAV must stop the lookup just like any other sample.
		wav := make([]byte, 384)
		copy(wav, "RIFF")
		binary.LittleEndian.PutUint32(wav[4:], uint32(len(wav)-8))
		copy(wav[8:], "WAVEfmt ")
		binary.LittleEndian.PutUint32(wav[16:], 16)
		binary.LittleEndian.PutUint16(wav[20:], 1)
		binary.LittleEndian.PutUint16(wav[22:], 1)
		binary.LittleEndian.PutUint32(wav[24:], 44100)
		binary.LittleEndian.PutUint32(wav[28:], 88200)
		binary.LittleEndian.PutUint16(wav[32:], 2)
		binary.LittleEndian.PutUint16(wav[34:], 16)
		copy(wav[36:], "data")
		binary.LittleEndian.PutUint32(wav[40:], uint32(len(wav)-44))
		for _, name := range names {
			path := filepath.Join(dir, name+".wav")
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, wav, 0644); err != nil {
				t.Fatal(err)
			}
		}
		media, err := files.NewFileMap(dir)
		if err != nil {
			t.Fatal(err)
		}
		return newGameplaySampleSource(label, media)
	}
	resolver := &GameplaySampleResolver{
		beatmap: newSource("beatmap", "taiko-normal-hitnormal2", "taiko-normal-hitnormal"),
		skins: []gameplaySampleSource{
			newSource("skin", "taiko-hitnormal", "drum-hitclap", "taiko-normal-hitclap2", "Gameplay/normal-keypress", "normal-keypress"),
			newSource("Classic", "Gameplay/taiko-normal-hitnormal", "taiko-normal-hitclap"),
		},
	}
	for _, tc := range []struct {
		request GameplaySample
		want    string
	}{
		{GameplaySample{"hitnormal", "normal", "taiko-", 2}, "beatmap taiko-normal-hitnormal2.wav"},
		{GameplaySample{"hitnormal", "normal", "taiko-", 1}, "beatmap taiko-normal-hitnormal.wav"},
		{GameplaySample{"hitnormal", "normal", "taiko-", 0}, "skin taiko-hitnormal.wav"},
		{GameplaySample{"hitnormal", "normal", "taiko-", 3}, "skin taiko-hitnormal.wav"},
		{GameplaySample{"hitclap", "normal", "taiko-", 2}, "Classic taiko-normal-hitclap.wav"},
		{GameplaySample{"keypress", "normal", "", 0}, "skin Gameplay/normal-keypress.wav"},
	} {
		sample, source := resolver.Find(tc.request)
		if sample == nil || source != tc.want {
			t.Errorf("%+v resolved to %q, want %q", tc.request, source, tc.want)
		}
	}
}
