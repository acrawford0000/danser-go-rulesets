package taiko

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/wieku/danser-go/app/beatmap"
	"github.com/wieku/danser-go/app/lazer"
	"github.com/wieku/danser-go/app/rulesets/playmods"
	"github.com/wieku/danser-go/framework/files"
	"github.com/wieku/rplpa"
)

type DrumAction uint8

const (
	LeftCentre DrumAction = 1 << iota
	LeftRim
	RightCentre
	RightRim
)

// ActionChange records all changes in one replay frame. Multiple keys can change together.
type ActionChange struct {
	Time     float64 // Map time in milliseconds.
	Pressed  DrumAction
	Released DrumAction
}

// Presses iterates in lazer's Taiko replay action order.
func (change ActionChange) Presses(yield func(DrumAction) bool) {
	for _, key := range [...]DrumAction{LeftRim, RightRim, LeftCentre, RightCentre} {
		if change.Pressed&key != 0 && !yield(key) {
			return
		}
	}
}

type Replay struct {
	Header      *rplpa.Replay
	Map         *beatmap.TaikoMap
	BeatmapPath string
	Actions     []ActionChange
	Live        bool
	Media       *files.FileMap
	Mods        playmods.Config
}

func (r *Replay) ApplyMods(mods playmods.Config) {
	r.Mods = mods
	if mods.Swap {
		for i := range r.Map.Notes {
			note := &r.Map.Notes[i]
			switch note.Kind {
			case beatmap.TaikoCentre:
				note.Kind = beatmap.TaikoRim
			case beatmap.TaikoRim:
				note.Kind = beatmap.TaikoCentre
			}
		}
	}
}

func LoadLazerLive(chart *lazer.Chart) (*Replay, error) {
	if chart == nil || chart.Mode != "taiko" {
		return nil, fmt.Errorf("native Taiko chart was not found in the osu!lazer library")
	}
	replay, err := LoadLive(chart.Path())
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(replay.Map.Metadata.MD5, chart.MD5) {
		return nil, fmt.Errorf("osu!lazer chart contents do not match library hash %s", chart.MD5)
	}
	replay.Media = chart.Media()
	return replay, nil
}

// LoadLive opens a native Taiko chart for local play.
func LoadLive(beatmapPath string) (*Replay, error) {
	path, err := filepath.Abs(beatmapPath)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read Taiko beatmap: %w", err)
	}
	parsed, err := beatmap.ReadTaikoMap(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("parse Taiko beatmap %q: %w", path, err)
	}
	hash := md5.Sum(data)
	parsed.Metadata.MD5 = hex.EncodeToString(hash[:])
	return &Replay{
		Header: &rplpa.Replay{PlayMode: beatmap.ModeTaiko, OsuVersion: 30000000},
		Map:    parsed, BeatmapPath: path, Live: true,
	}, nil
}

func LoadReplay(replayPath, beatmapPath, songsDir string) (*Replay, error) {
	data, err := os.ReadFile(replayPath)
	if err != nil {
		return nil, fmt.Errorf("read replay: %w", err)
	}
	header, err := rplpa.ParseReplay(data)
	if err != nil {
		return nil, fmt.Errorf("parse replay: %w", err)
	}
	return LoadReplayData(header, beatmapPath, songsDir)
}

func LoadReplayData(header *rplpa.Replay, beatmapPath, songsDir string) (*Replay, error) {
	return LoadReplayFromLibrary(header, beatmapPath, songsDir, nil)
}

func LoadReplayFromLibrary(header *rplpa.Replay, beatmapPath, songsDir string, lib *lazer.Library) (*Replay, error) {
	if header.PlayMode != beatmap.ModeTaiko {
		return nil, fmt.Errorf("expected a Taiko replay (mode 1), found mode %d", header.PlayMode)
	}
	decodedHash, err := hex.DecodeString(header.BeatmapMD5)
	if err != nil || len(decodedHash) != md5.Size {
		return nil, fmt.Errorf("replay has an invalid beatmap hash")
	}
	var mapHash [md5.Size]byte
	copy(mapHash[:], decodedHash)
	actions, err := decodeActions(header.ReplayData)
	if err != nil {
		return nil, err
	}

	var data []byte
	var media *files.FileMap
	if chart := lib.Chart(header.BeatmapMD5); beatmapPath == "" && chart != nil && chart.Mode == "taiko" {
		if raw, readErr := os.ReadFile(chart.Path()); readErr == nil && md5.Sum(raw) == mapHash {
			beatmapPath, data, media = chart.Path(), raw, chart.Media()
		}
	}
	if data == nil {
		if beatmapPath == "" {
			if songsDir == "" {
				return nil, fmt.Errorf("no native Taiko beatmap matching MD5 %x in the configured libraries", mapHash)
			}
			beatmapPath, data, err = FindBeatmap(songsDir, mapHash)
		} else {
			data, err = os.ReadFile(beatmapPath)
			if err == nil && md5.Sum(data) != mapHash {
				return nil, fmt.Errorf("beatmap file does not match replay hash %x", mapHash)
			}
		}
		if err != nil {
			return nil, fmt.Errorf("read matching beatmap: %w", err)
		}
	}

	parsedMap, err := beatmap.ReadTaikoMap(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("parse beatmap %q: %w", beatmapPath, err)
	}
	parsedMap.Metadata.MD5 = hex.EncodeToString(mapHash[:])
	return &Replay{Header: header, Map: parsedMap, BeatmapPath: beatmapPath, Actions: actions, Media: media}, nil
}

func FindBeatmap(songsDir string, hash [md5.Size]byte) (string, []byte, error) {
	var matchedPath string
	var matchedData []byte
	// Search original file bytes. A re-export or edit can change the hash even if the title matches.
	err := filepath.WalkDir(songsDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(path), ".osu") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if md5.Sum(data) == hash {
			matchedPath, matchedData = path, data
			return fs.SkipAll
		}
		return nil
	})
	if err != nil {
		return "", nil, err
	}
	if matchedPath == "" {
		return "", nil, fmt.Errorf("no .osu file with replay hash %x in %q; use -beatmap-file to supply the exact file", hash, songsDir)
	}
	return matchedPath, matchedData, nil
}

func decodeActions(frames []*rplpa.ReplayData) ([]ActionChange, error) {
	type drumFrame struct {
		time    float64
		held    DrumAction
		prelude bool
	}
	decoded := make([]drumFrame, 0, len(frames))
	var time float64
	for i, frame := range frames {
		if frame == nil || frame.KeyPressed == nil {
			return nil, fmt.Errorf("replay frame %d is missing input data", i)
		}
		if frame.Time == -12345 { // Replay seed marker, independent of the map clock.
			continue
		}
		time += frame.Time
		if math.IsNaN(time) || math.IsInf(time, 0) {
			return nil, fmt.Errorf("replay frame %d has an invalid timestamp", i)
		}

		// These rplpa fields expose four independent bits for Taiko. See ppy/osu's TaikoReplayFrame.
		keys := frame.KeyPressed
		var held DrumAction
		if keys.LeftClick {
			held |= LeftCentre
		}
		if keys.RightClick {
			held |= LeftRim
		}
		if keys.Key1 {
			held |= RightCentre
		}
		if keys.Key2 {
			held |= RightRim
		}
		decoded = append(decoded, drumFrame{time, held, frame.MouseX == 256 && frame.MouseY == -500})
	}
	// Stable can prepend two skip-boundary frames. Apply the legacy decoder's
	// opening timestamp correction before removing these position markers.
	if len(decoded) >= 2 && decoded[1].time < decoded[0].time {
		decoded[0].time, decoded[1].time = 0, decoded[0].time
	}
	if len(decoded) >= 3 && decoded[0].time > decoded[2].time {
		decoded[0].time, decoded[1].time = decoded[2].time, decoded[2].time
	}

	var changes []ActionChange
	var previous DrumAction
	lastTime := math.Inf(-1)
	for i, frame := range decoded {
		if (i < 2 && frame.prelude) || frame.time < lastTime {
			continue
		}
		if frame.held != previous {
			changes = append(changes, ActionChange{Time: frame.time, Pressed: frame.held &^ previous, Released: previous &^ frame.held})
		}
		previous = frame.held
		lastTime = frame.time
	}
	if math.IsInf(lastTime, -1) {
		return nil, fmt.Errorf("replay has no playable input frames")
	}
	return changes, nil
}
