package keysfruit

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/wieku/danser-go/app/audio"
	"github.com/wieku/danser-go/app/beatmap"
	"github.com/wieku/danser-go/app/beatmap/difficulty"
	"github.com/wieku/danser-go/app/beatmap/objects"
	"github.com/wieku/danser-go/app/lazer"
	"github.com/wieku/danser-go/app/rulesets/playmods"
	"github.com/wieku/rplpa"
)

type Kind uint8

const (
	Note Kind = iota
	Fruit
	Droplet
	TinyDroplet
	Banana
)

type Object struct {
	Time, End, X float64
	Lane         int
	Kind         Kind
	HyperTarget  int
	Sample       audio.HitSound
}

type Chart struct {
	Metadata   *beatmap.BeatMap
	Objects    []Object
	Keys       int
	CatchWidth float64
}

type Session struct {
	Chart  *Chart
	Replay *rplpa.Replay
	Mods   playmods.Config
	Frames []Frame
}

func Open(mode int64, path string, source *lazer.Chart, header *rplpa.Replay, mods playmods.Config) (*Session, error) {
	if path == "" && source == nil {
		return nil, fmt.Errorf("matching chart not found in the song library")
	}
	mapInfo, err := beatmap.ReadNativeBeatMap(path, source)
	if err != nil {
		return nil, err
	}
	if mapInfo.Mode != mode && !(mode == beatmap.ModeCatch && mapInfo.Mode == 0 && header != nil) {
		return nil, fmt.Errorf("chart mode %d cannot be used for ruleset %d", mapInfo.Mode, mode)
	}
	if header != nil && mapInfo.MD5 != header.BeatmapMD5 {
		return nil, fmt.Errorf("chart hash %s differs from replay hash %s", mapInfo.MD5, header.BeatmapMD5)
	}
	if source != nil && mapInfo.MD5 != source.MD5 {
		return nil, fmt.Errorf("chart contents differ from the library hash")
	}
	if mode == beatmap.ModeMania && header != nil && header.OsuVersion < 30000000 {
		mods.Classic = true
	}
	chart := &Chart{Metadata: mapInfo}
	switch mode {
	case beatmap.ModeMania:
		if err := chart.readMania(mods.Mirror); err != nil {
			return nil, err
		}
	case beatmap.ModeCatch:
		chart.readCatch(mods)
	default:
		return nil, fmt.Errorf("unsupported ruleset %d", mode)
	}
	if len(chart.Objects) == 0 {
		return nil, fmt.Errorf("chart contains no playable objects")
	}
	for _, obj := range chart.Objects {
		mapInfo.Length = max(mapInfo.Length, int(math.Ceil(obj.End)))
	}
	frames, err := decodeFrames(header, chart.Keys)
	if err != nil {
		return nil, err
	}
	return &Session{Chart: chart, Replay: header, Mods: mods, Frames: frames}, nil
}

func (c *Chart) readCatch(mods playmods.Config) {
	beatmap.ParseObjects(c.Metadata, true, false)
	cs := c.Metadata.Diff.GetBaseCS()
	if mods.Easy {
		cs *= 0.5
	}
	c.CatchWidth = 106.75 * 0.8 * (1 - 0.7*difficulty.DifficultyRate(cs, -1, 0, 1))
	rng := catchRandom{1337, 842502087, 3579807591, 273326509}
	for _, source := range c.Metadata.HitObjects {
		switch obj := source.(type) {
		case *objects.Slider:
			c.addJuiceStream(obj, &rng)
		case *objects.Spinner:
			spacing := obj.GetDuration()
			for spacing > 100 {
				spacing /= 2
			}
			if spacing <= 0 {
				continue
			}
			for at := math.Trunc(obj.GetStartTime()); at <= math.Trunc(obj.GetEndTime()); at += spacing {
				c.addFruit(at, rng.next()*512, Banana, audio.HitSound{Info: obj.BasicHitSound})
				for range 3 {
					rng.next()
				}
			}
		case *objects.Circle:
			c.addFruit(obj.GetStartTime(), obj.GetStartPosition().X64(), Fruit, obj.HitSound())
		}
	}
	slices.SortStableFunc(c.Objects, func(a, b Object) int { return cmp.Compare(a.Time, b.Time) })
	if mods.Mirror {
		for i := range c.Objects {
			c.Objects[i].X = 512 - c.Objects[i].X
		}
	}
	c.markHyperdash()
}

func (c *Chart) addFruit(time, x float64, kind Kind, sample audio.HitSound) {
	c.Objects = append(c.Objects, Object{Time: time, End: time, X: min(512, max(0, x)), Kind: kind, HyperTarget: -1, Sample: sample})
}

func (c *Chart) addJuiceStream(slider *objects.Slider, rng *catchRandom) {
	start := slider.GetStartTime()
	previous := start
	c.addFruit(start, slider.GetStartPosition().X64(), Fruit, slider.EdgeHitSound(0))
	edgeIndex := 1
	addTiny := func(end float64) {
		gap := math.Trunc(end) - math.Trunc(previous)
		if gap > 80 {
			step := gap
			for step > 100 {
				step /= 2
			}
			for offset := step; offset < gap; offset += step {
				at := previous + offset
				x := slider.PositionAtLazer(at).X64()
				c.addFruit(at, x+math.Trunc(-20+rng.next()*40), TinyDroplet, audio.HitSound{})
			}
		}
		previous = end
	}
	for _, event := range slider.ScorePointsLazer {
		if event.LastPoint {
			legacyAt := max(start+(event.Time-start)/2, event.Time-36)
			addTiny(legacyAt)
		}
		addTiny(event.Time)
		kind := Fruit
		sample := slider.EdgeHitSound(edgeIndex)
		if !event.LastPoint && !event.IsReverse {
			kind = Droplet
			sample = audio.HitSound{Info: slider.BasicHitSound}
			rng.next()
		} else {
			edgeIndex++
		}
		c.addFruit(event.Time, slider.PositionAtLazer(event.Time).X64(), kind, sample)
	}
}

func (c *Chart) markHyperdash() {
	last, direction := -1, 0
	halfWidth := c.CatchWidth / 1.6
	excess := halfWidth
	for i, obj := range c.Objects {
		if obj.Kind != Fruit && obj.Kind != Droplet {
			continue
		}
		if last >= 0 {
			from := &c.Objects[last]
			dir := -1
			if obj.X > from.X {
				dir = 1
			}
			reach := halfWidth
			if dir == direction {
				reach = excess
			}
			remaining := math.Trunc(obj.Time) - math.Trunc(from.Time) - 1000.0/240 - (math.Abs(obj.X-from.X) - reach)
			if remaining < 0 {
				from.HyperTarget = i
				excess = halfWidth
			} else {
				excess = min(halfWidth, remaining)
			}
			direction = dir
		}
		last = i
	}
}

type catchRandom struct{ x, y, z, w uint32 }

func (r *catchRandom) next() float64 {
	t := r.x ^ (r.x << 11)
	r.x, r.y, r.z, r.w = r.y, r.z, r.w, r.w^(r.w>>19)^t^(t>>8)
	return float64(r.w&0x7fffffff) / 2147483648
}
