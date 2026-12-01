package app

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"

	"github.com/wieku/danser-go/app/rulesets/keysfruit"
	"github.com/wieku/danser-go/app/rulesets/playmods"
	"github.com/wieku/danser-go/app/rulesets/taiko"
	"github.com/wieku/rplpa"
)

func openKeysFruit(mode int64, path, hash, profile string, header *rplpa.Replay, mods playmods.Config) (*keysfruit.Session, error) {
	if path != "" {
		return keysfruit.Open(mode, path, nil, header, mods)
	}
	config, err := inspectionConfig(profile)
	if err != nil {
		return nil, err
	}
	lib, libErr := config.General.LazerLibrary()
	if chart := lib.Chart(hash); chart != nil {
		return keysfruit.Open(mode, "", chart, header, mods)
	}
	if config.General.HasStableSongs() && hash != "" {
		decoded, err := hex.DecodeString(hash)
		if err != nil || len(decoded) != md5.Size {
			return nil, fmt.Errorf("invalid beatmap MD5 %q", hash)
		}
		path, _, err = taiko.FindBeatmap(config.General.GetSongsDir(), [md5.Size]byte(decoded))
		if err != nil {
			return nil, err
		}
		return keysfruit.Open(mode, path, nil, header, mods)
	}
	if libErr != nil {
		return nil, libErr
	}
	return nil, fmt.Errorf("no chart with MD5 %s in the configured libraries", hash)
}
