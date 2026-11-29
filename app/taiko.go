package app

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/wieku/danser-go/app/beatmap"
	"github.com/wieku/danser-go/app/lazer"
	"github.com/wieku/danser-go/app/rulesets/taiko"
	"github.com/wieku/danser-go/app/settings"
	"github.com/wieku/danser-go/framework/env"
	"github.com/wieku/rplpa"
)

func printTaikoInspection(replayPath, beatmapPath, profile string) error {
	if replayPath == "" {
		return fmt.Errorf("-inspect-taiko requires -replay")
	}
	data, err := os.ReadFile(replayPath)
	if err != nil {
		return err
	}
	header, err := rplpa.ParseReplay(data)
	if err != nil {
		return err
	}
	replay, err := loadTaikoReplay(header, beatmapPath, profile)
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

func loadTaikoReplay(header *rplpa.Replay, explicit, profile string) (*taiko.Replay, error) {
	if explicit != "" {
		return taiko.LoadReplayData(header, explicit, "")
	}
	config, err := inspectionConfig(profile)
	if err != nil {
		return nil, err
	}
	lib, libraryErr := config.General.LazerLibrary()
	songs := ""
	if config.General.HasStableSongs() {
		songs = config.General.GetSongsDir()
	}
	replay, err := taiko.LoadReplayFromLibrary(header, "", songs, lib)
	if err != nil && libraryErr != nil {
		err = errors.Join(err, libraryErr)
	}
	return replay, err
}

func taikoLibrary(profile string) (*lazer.Library, error) {
	config, err := inspectionConfig(profile)
	if err != nil {
		return nil, err
	}
	return config.General.LazerLibrary()
}

func inspectionConfig(profile string) (*settings.Config, error) {
	if profile == "credentials" || profile == "launcher" {
		return nil, fmt.Errorf("invalid settings profile %q", profile)
	}
	name := profile
	if name == "" {
		name = "default"
	}
	file, err := os.Open(filepath.Join(env.ConfigDir(), name+".json"))
	if profile == "" && errors.Is(err, os.ErrNotExist) {
		return settings.NewConfigFile(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("open settings profile: %w", err)
	}
	defer file.Close()
	config, err := settings.LoadConfig(file)
	if err != nil {
		return nil, err
	}
	if config.General == nil {
		return nil, fmt.Errorf("settings profile %q has no General settings", name)
	}
	return config, nil
}
