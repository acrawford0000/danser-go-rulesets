package playmods

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/wieku/danser-go/app/beatmap"
	"github.com/wieku/danser-go/app/beatmap/difficulty"
	"github.com/wieku/rplpa"
)

type Config struct {
	Rate, Pitch                           float64
	Easy, HardRock, Mirror, Swap, Classic bool
	Official                              []rplpa.ModInfo
}

func Supported(mode int64) []string {
	switch mode {
	case beatmap.ModeTaiko:
		return []string{"EZ", "HR", "DT", "NC", "HT", "DC", "SW"}
	case beatmap.ModeMania:
		return []string{"EZ", "HR", "DT", "NC", "HT", "DC", "MR", "CL"}
	case beatmap.ModeCatch:
		return []string{"EZ", "DT", "NC", "HT", "DC", "MR"}
	}
	return nil
}

func ReplayList(header *rplpa.Replay) []rplpa.ModInfo {
	if header.ScoreInfo != nil && len(header.ScoreInfo.Mods) > 0 {
		var list []rplpa.ModInfo
		for _, mod := range header.ScoreInfo.Mods {
			if mod != nil {
				list = append(list, *mod)
			}
		}
		return list
	}
	return difficulty.Modifier(header.Mods).ConvertToModInfoList()
}

func Parse(mode int64, list []rplpa.ModInfo) (Config, error) {
	c := Config{Rate: 1, Pitch: 1, Official: slices.Clone(list)}
	hasRate := false
	supported := Supported(mode)
	for _, mod := range list {
		name := strings.ToUpper(mod.Acronym)
		if !slices.Contains(supported, name) {
			return Config{}, fmt.Errorf("mod %s is not supported for this ruleset yet", name)
		}
		switch name {
		case "EZ":
			c.Easy = true
		case "HR":
			c.HardRock = true
		case "MR":
			c.Mirror = true
		case "SW":
			c.Swap = true
		case "CL":
			c.Classic = true
		case "DT", "NC", "HT", "DC":
			if hasRate {
				return Config{}, fmt.Errorf("select only one rate mod")
			}
			hasRate = true
			faster := name == "DT" || name == "NC"
			defaultRate, low, high := 0.75, 0.5, 0.99
			if faster {
				defaultRate, low, high = 1.5, 1.01, 2
			}
			c.Rate = defaultRate
			if value, exists := mod.Settings["speed_change"]; exists {
				speed, ok := value.(float64)
				if !ok || math.IsNaN(speed) || speed < low || speed > high {
					return Config{}, fmt.Errorf("%s speed must be between %.2f and %.2f", name, low, high)
				}
				c.Rate = speed
			}
			if name == "NC" || name == "DC" {
				c.Pitch = defaultRate
			} else if value, exists := mod.Settings["adjust_pitch"]; exists {
				adjust, ok := value.(bool)
				if !ok {
					return Config{}, fmt.Errorf("%s adjust_pitch must be true or false", name)
				}
				if adjust {
					c.Pitch = c.Rate
				}
			}
		}
		for key := range mod.Settings {
			if (name == "DT" || name == "NC" || name == "HT" || name == "DC") && (key == "speed_change" || key == "adjust_pitch") {
				continue
			}
			return Config{}, fmt.Errorf("setting %s for mod %s is not supported yet", key, name)
		}
	}
	if c.Easy && c.HardRock {
		return Config{}, fmt.Errorf("Easy and Hard Rock cannot be combined")
	}
	return c, nil
}
