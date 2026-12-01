package beatmap

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"

	"github.com/wieku/danser-go/app/lazer"
)

const (
	ModeCatch = 2
	ModeMania = 3
)

func RulesetID(name string) int64 {
	switch name {
	case "osu":
		return 0
	case "taiko":
		return ModeTaiko
	case "fruits", "catch":
		return ModeCatch
	case "mania":
		return ModeMania
	default:
		return -1
	}
}

// ReadNativeBeatMap parses a chart with its original media mapping intact.
func ReadNativeBeatMap(path string, chart *lazer.Chart) (*BeatMap, error) {
	b := NewBeatMap()
	if chart != nil {
		path = chart.Path()
		b.LazerChart, b.pathCache = chart, chart.Media()
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	b.chartPath, b.File, b.Dir = path, filepath.Base(path), filepath.Dir(path)
	b.SliderMultiplier, b.Timings.SliderMult, b.Timings.TickRate = 1, 1, 1
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	hash := md5.Sum(data)
	b.MD5 = hex.EncodeToString(hash[:])
	if err := ParseBeatMap(b); err != nil {
		return nil, fmt.Errorf("parse beatmap %q: %w", path, err)
	}
	return b, nil
}
