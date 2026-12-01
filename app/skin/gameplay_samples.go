package skin

import (
	"strconv"

	"github.com/wieku/danser-go/app/settings"
	"github.com/wieku/danser-go/framework/bass"
	"github.com/wieku/danser-go/framework/files"
)

// GameplaySample describes one hit sound. Rulesets supply the name, bank, and
// filename prefix, while the resolver handles precedence and legacy naming.
type GameplaySample struct {
	Name, Bank, Prefix string
	CustomIndex        int
}

func (s GameplaySample) lookupNames(beatmap bool) []string {
	banked := s.Prefix + s.Bank + "-" + s.Name
	if beatmap && s.CustomIndex > 1 {
		banked += strconv.Itoa(s.CustomIndex)
		return []string{"Gameplay/" + banked, banked, s.Name}
	}

	unbanked := s.Prefix + s.Name
	names := []string{"Gameplay/" + banked, banked, "Gameplay/" + unbanked, unbanked}
	if s.Prefix != "" {
		names = append(names, s.Name)
	}
	return names
}

type gameplaySampleSource struct {
	label   string
	files   *files.FileMap
	samples map[string]*bass.Sample
}

func newGameplaySampleSource(label string, media *files.FileMap) gameplaySampleSource {
	return gameplaySampleSource{label, media, make(map[string]*bass.Sample)}
}

func (s *gameplaySampleSource) find(names []string) (*bass.Sample, string) {
	if s.files == nil {
		return nil, ""
	}
	for _, name := range names {
		for _, ext := range []string{".wav", ".ogg", ".mp3"} {
			filename := name + ext
			sample, cached := s.samples[filename]
			if !cached {
				if path, err := s.files.GetFile(filename); err == nil {
					sample = bass.LoadSample(path)
				}
				s.samples[filename] = sample
			}
			if sample != nil {
				return sample, s.label + " " + filename
			}
		}
	}
	return nil, ""
}

// GameplaySampleResolver resolves legacy gameplay sounds before ruleset defaults.
// Each provider tries all its names before the lookup advances to the next source.
type GameplaySampleResolver struct {
	beatmap gameplaySampleSource
	skins   []gameplaySampleSource
}

func NewGameplaySampleResolver(beatmap, classic *files.FileMap) *GameplaySampleResolver {
	checkInit()

	r := &GameplaySampleResolver{beatmap: newGameplaySampleSource("beatmap", beatmap)}
	if settings.Audio.UseSkinHitsounds && CurrentSkin != defaultName && skinPathCache != nil {
		r.skins = append(r.skins, newGameplaySampleSource("skin", skinPathCache))
	}
	if settings.Audio.UseSkinHitsounds && FallbackSkin != CurrentSkin && FallbackSkin != defaultName && fallbackPathCache != nil {
		r.skins = append(r.skins, newGameplaySampleSource("fallback skin", fallbackPathCache))
	}
	if classic != nil {
		r.skins = append(r.skins, newGameplaySampleSource("Classic", classic))
	}
	return r
}

// GetGameplaySample keeps stock gameplay audio available when skin samples are disabled.
func GetGameplaySample(name string) *bass.Sample {
	if settings.Audio.UseSkinHitsounds {
		return GetSample(name)
	}
	return tryLoad(name, LOCAL)
}

func (r *GameplaySampleResolver) Find(s GameplaySample) (*bass.Sample, string) {
	if r.beatmap.files != nil && s.CustomIndex >= 1 {
		if sample, source := r.beatmap.find(s.lookupNames(true)); sample != nil {
			return sample, source
		}
	}
	names := s.lookupNames(false)
	for i := range r.skins {
		if sample, source := r.skins[i].find(names); sample != nil {
			return sample, source
		}
	}
	return nil, ""
}
