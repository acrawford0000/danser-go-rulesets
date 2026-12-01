package keysfruit

import (
	"bufio"
	"cmp"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/wieku/danser-go/app/audio"
	"github.com/wieku/danser-go/app/beatmap/difficulty"
	"github.com/wieku/danser-go/app/beatmap/objects"
	"github.com/wieku/danser-go/app/rulesets/playmods"
)

func (c *Chart) readMania(mirror bool) error {
	c.Keys = int(math.Round(c.Metadata.Diff.GetBaseCS()))
	if c.Keys < 1 || c.Keys > 10 {
		return fmt.Errorf("this Mania build supports charts with one stage and 1–10 keys, found %d", c.Keys)
	}
	file, err := os.Open(c.Metadata.ChartPath())
	if err != nil {
		return err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	inObjects := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "[") {
			inObjects = line == "[HitObjects]"
			continue
		}
		if !inObjects || line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		fields := strings.SplitN(line, ",", 6)
		if len(fields) < 5 {
			return fmt.Errorf("invalid Mania object %q", line)
		}
		x, xErr := strconv.ParseFloat(fields[0], 64)
		start, tErr := strconv.ParseFloat(fields[2], 64)
		flags, fErr := strconv.Atoi(fields[3])
		if xErr != nil || tErr != nil || fErr != nil || math.IsNaN(x) || math.IsNaN(start) || math.IsInf(start, 0) {
			return fmt.Errorf("invalid Mania coordinates or time: %q", line)
		}
		lane := min(c.Keys-1, max(0, int(x*float64(c.Keys)/512)))
		if mirror {
			lane = c.Keys - 1 - lane
		}
		end := start
		var sample string
		if flags&128 != 0 {
			if len(fields) < 6 {
				return fmt.Errorf("Mania hold is missing its end time")
			}
			raw, info, _ := strings.Cut(fields[5], ":")
			end, err = strconv.ParseFloat(raw, 64)
			if err != nil || end < start || math.IsNaN(end) || math.IsInf(end, 0) {
				return fmt.Errorf("invalid Mania hold end %q", raw)
			}
			sample = info
		} else if flags&1 != 0 {
			if len(fields) > 5 {
				sample = fields[5]
			}
		} else {
			return fmt.Errorf("unsupported native Mania object type %d", flags)
		}
		hitSound, _ := strconv.Atoi(fields[4])
		c.Objects = append(c.Objects, Object{Time: start, End: end, Lane: lane, X: float64(lane), Kind: Note, Sample: audio.HitSound{Sample: hitSound, Info: objects.ParseHitSoundInfo(sample)}})
	}
	slices.SortStableFunc(c.Objects, func(a, b Object) int { return cmp.Compare(a.Time, b.Time) })
	return scanner.Err()
}

func maniaWindows(od float64, m playmods.Config) [6]float64 {
	mult := m.Rate
	if m.Easy {
		mult *= 1.4
	}
	if m.HardRock {
		mult /= 1.4
	}
	var windows [6]float64
	if m.Classic {
		extra := 3 * min(10, max(0, 10-od))
		windows = [6]float64{16, 34 + extra, 67 + extra, 97 + extra, 121 + extra, 158 + extra}
	} else {
		rates := [6][3]float64{{22.4, 19.4, 13.9}, {64, 49, 34}, {97, 82, 67}, {127, 112, 97}, {151, 136, 121}, {188, 173, 158}}
		for i, r := range rates {
			windows[i] = difficulty.DifficultyRate(od, r[0], r[1], r[2])
		}
	}
	for i := range windows {
		windows[i] = math.Floor(windows[i]*mult) + 0.5
	}
	return windows
}
