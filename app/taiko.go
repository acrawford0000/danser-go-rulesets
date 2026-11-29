package app

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/wieku/danser-go/app/beatmap"
	"github.com/wieku/danser-go/app/rulesets/taiko"
	"github.com/wieku/danser-go/app/settings"
	"github.com/wieku/danser-go/framework/env"
)

func printTaikoInspection(replayPath, beatmapPath, profile string) error {
	if replayPath == "" {
		return fmt.Errorf("-inspect-taiko requires -replay")
	}
	var songsDir string
	if beatmapPath == "" {
		var err error
		songsDir, err = inspectionSongsDir(profile)
		if err != nil {
			return err
		}
	}
	replay, err := taiko.LoadReplay(replayPath, beatmapPath, songsDir)
	if err != nil {
		return err
	}

	metadata := replay.Map.Metadata
	var notes [4]int
	var strong int
	for _, note := range replay.Map.Notes {
		notes[note.Kind]++
		if note.Strong {
			strong++
		}
	}
	var presses [4]int
	for _, change := range replay.Actions {
		for i, action := range [...]taiko.DrumAction{taiko.LeftCentre, taiko.LeftRim, taiko.RightCentre, taiko.RightRim} {
			if change.Pressed&action != 0 {
				presses[i]++
			}
		}
	}
	log.Printf("Taiko beatmap: %s - %s [%s] (format v%d)", metadata.Artist, metadata.Name, metadata.Difficulty, metadata.Version)
	log.Printf("Matched beatmap: %s (MD5 %s)", replay.BeatmapPath, metadata.MD5)
	log.Printf("Notes: %d centre, %d rim, %d drumrolls, %d swells (%d strong)", notes[beatmap.TaikoCentre], notes[beatmap.TaikoRim], notes[beatmap.TaikoDrumroll], notes[beatmap.TaikoSwell], strong)
	log.Printf("Replay version %d: %d left centre, %d left rim, %d right centre and %d right rim presses", replay.Header.OsuVersion, presses[0], presses[1], presses[2], presses[3])
	return nil
}

func inspectionSongsDir(profile string) (string, error) {
	if profile == "credentials" || profile == "launcher" {
		return "", fmt.Errorf("invalid settings profile %q", profile)
	}
	name := profile
	if name == "" {
		name = "default"
	}
	file, err := os.Open(filepath.Join(env.ConfigDir(), name+".json"))
	if profile == "" && errors.Is(err, os.ErrNotExist) {
		return settings.General.GetSongsDir(), nil
	}
	if err != nil {
		return "", fmt.Errorf("open settings profile: %w", err)
	}
	defer file.Close()
	config, err := settings.LoadConfig(file)
	if err != nil {
		return "", err
	}
	if config.General == nil {
		return "", fmt.Errorf("settings profile %q has no General settings", name)
	}
	return config.General.GetSongsDir(), nil
}
