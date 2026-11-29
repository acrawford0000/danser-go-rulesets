package settings

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var Skin = initSkin()

func initSkin() *skin {
	return &skin{
		CurrentSkin:       "default",
		FallbackSkin:      "default",
		UseColorsFromSkin: false,
		UseBeatmapColors:  false,
		Cursor: &skinCursor{
			UseSkinCursor:    false,
			Scale:            1.0,
			TrailScale:       1.0,
			ForceLongTrail:   false,
			LongTrailLength:  2048,
			LongTrailDensity: 1.0,
		},
	}
}

type skin struct {
	CurrentSkin       string `combo:"true" comboSrc:"SkinOptions" search:"true" liveedit:"false"`
	FallbackSkin      string `combo:"true" comboSrc:"SkinOptions" search:"true" liveedit:"false"`
	UseColorsFromSkin bool
	UseBeatmapColors  bool
	TaikoSampleDir    string `path:"Select the default Taiko sample folder" label:"Taiko sample folder" liveedit:"false"`

	Cursor *skinCursor
}

var skinPath string
var skinCache []string

func (d *defaultsFactory) SkinOptions() []string {
	if General.GetSkinsDir() != skinPath {
		skinPath = General.GetSkinsDir()

		skinCache = []string{}

		fs, err := ioutil.ReadDir(skinPath)
		if err == nil {
			for _, f := range fs {
				if f.IsDir() || strings.EqualFold(filepath.Ext(f.Name()), ".osk") {
					skinCache = append(skinCache, filepath.Base(f.Name()))
				}
			}

			sort.Slice(skinCache, func(i, j int) bool {
				return strings.ToLower(skinCache[i]) < strings.ToLower(skinCache[j])
			})
		}

	}

	options := append([]string{"default"}, skinCache...)
	lib, _ := General.LazerLibrary()
	if lib != nil {
		seen := make(map[string]bool)
		for _, entry := range lib.Skins {
			if len(entry.Files) == 0 || entry.ID == "" || entry.Hash != "" && seen[entry.Hash] {
				continue
			}
			seen[entry.Hash] = true
			label := strings.ReplaceAll(entry.Name, "|", " ") + " (lazer)"
			options = append(options, "lazer:"+entry.ID+"|"+label)
		}
	}
	if data, _ := General.GetLazerDataDir(); data != "" {
		folder := filepath.Join(data, "exports")
		if entries, err := os.ReadDir(folder); err == nil {
			for _, entry := range entries {
				name := entry.Name()
				if !entry.IsDir() && strings.EqualFold(filepath.Ext(name), ".osk") && !strings.Contains(name, "|") {
					options = append(options, filepath.Join(folder, name)+"|"+name+" (lazer export)")
				}
			}
		}
	}
	sort.SliceStable(options[1:], func(i, j int) bool {
		label := func(s string) string {
			if _, name, ok := strings.Cut(s, "|"); ok {
				return strings.ToLower(name)
			}
			return strings.ToLower(s)
		}
		return label(options[i+1]) < label(options[j+1])
	})
	return options
}

type skinCursor struct {
	UseSkinCursor    bool
	Scale            float64 `max:"2"`
	TrailScale       float64 `max:"2"`
	ForceLongTrail   bool
	LongTrailLength  int64   `max:"10000"`
	LongTrailDensity float64 `min:"0.1" max:"3"`
}
