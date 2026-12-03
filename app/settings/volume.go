package settings

import (
	"fmt"
	"os"
)

// AudioVolumeChanges holds the fields explicitly adjusted during gameplay.
// A missing field leaves the value in the active settings profile intact.
type AudioVolumeChanges struct {
	General, Music, Samples *float64
}

func SaveAudioVolumes(changes AudioVolumeChanges) error {
	if changes == (AudioVolumeChanges{}) {
		return nil
	}
	config, err := readVolumeProfile(filePath)
	if err != nil {
		return err
	}
	audio := config.Audio
	if changes.General != nil {
		audio.GeneralVolume = *changes.General
	}
	if changes.Music != nil {
		audio.MusicVolume = *changes.Music
	}
	if changes.Samples != nil {
		audio.SampleVolume = *changes.Samples
	}
	config.Save("", false)
	return nil
}

// ReloadAudioVolumes synchronizes the launcher's open profile with gameplay.
func (config *Config) ReloadAudioVolumes() error {
	saved, err := readVolumeProfile(config.srcPath)
	if err != nil {
		return err
	}
	config.Audio.GeneralVolume = saved.Audio.GeneralVolume
	config.Audio.MusicVolume = saved.Audio.MusicVolume
	config.Audio.SampleVolume = saved.Audio.SampleVolume
	return nil
}

func readVolumeProfile(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	config, err := LoadConfig(file)
	if err == nil && config.Audio == nil {
		return nil, fmt.Errorf("profile %q has no audio settings", path)
	}
	return config, err
}
