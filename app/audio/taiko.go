package audio

import (
	"encoding/binary"
	"log"
	"math"
	"path/filepath"
	"strings"

	"github.com/wieku/danser-go/app/lazer"
	"github.com/wieku/danser-go/app/settings"
	"github.com/wieku/danser-go/app/skin"
	"github.com/wieku/danser-go/framework/bass"
	"github.com/wieku/danser-go/framework/env"
	"github.com/wieku/danser-go/framework/files"
)

const taikoStrongWindow = 30 // milliseconds, matching lazer's drum input window

type taikoSound uint8

const (
	taikoDon taikoSound = iota
	taikoKat
	taikoFinish
	taikoWhistle
)

var taikoSounds = [...]string{"hitnormal", "hitclap", "hitfinish", "hitwhistle"}

type taikoStrike struct {
	time       float64
	rim, right bool
}

func (hit taikoStrike) followsOppositeHand(previous taikoStrike) bool {
	delta := hit.time - previous.time
	return delta >= 0 && delta <= taikoStrongWindow && hit.rim == previous.rim && hit.right != previous.right
}

func taikoStrikeSounds(rim, strong bool) []taikoSound {
	base, accent := taikoDon, taikoFinish
	if rim {
		base, accent = taikoKat, taikoWhistle
	}
	if strong {
		return []taikoSound{base, accent}
	}
	return []taikoSound{base}
}

type taikoSampleKey struct {
	bank, index int
	sound       taikoSound
}

type TaikoDrums struct {
	skinSamples                       *skin.GameplaySampleResolver
	stockFiles                        *files.FileMap
	classicSamples                    map[string]*bass.Sample
	cache                             map[taikoSampleKey]*bass.Sample
	generated                         [len(taikoSounds)]*bass.Sample
	voices                            [2][]*bass.SampleChannel
	last                              taikoStrike
	lastInfo                          HitSoundInfo
	hasLast                           bool
	StrongCentreCount, StrongRimCount int
}

func NewTaikoDrums(media *files.FileMap) *TaikoDrums {
	drums := &TaikoDrums{cache: make(map[taikoSampleKey]*bass.Sample)}
	if dir := strings.TrimSpace(settings.Skin.TaikoSampleDir); dir != "" {
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(env.DataDir(), dir)
		}
		var err error
		drums.stockFiles, err = files.NewFileMap(dir)
		if err != nil {
			log.Printf("Taiko sample bank: %v", err)
		}
	}
	if settings.Audio.IgnoreBeatmapSamples {
		media = nil
	}
	drums.skinSamples = skin.NewGameplaySampleResolver(media, drums.stockFiles)
	if samples, err := lazer.ClassicTaikoSamples(settings.General.GetLazerInstallDir()); err != nil {
		log.Printf("osu!lazer Classic Taiko samples unavailable: %v", err)
	} else {
		drums.classicSamples = make(map[string]*bass.Sample, len(samples))
		for name, data := range samples {
			drums.classicSamples[name] = bass.NewSampleData(data)
		}
	}
	return drums
}

func (d *TaikoDrums) Reset() {
	for i := range d.voices {
		for _, voice := range d.voices[i] {
			bass.StopSample(voice)
		}
		d.voices[i] = d.voices[i][:0]
	}
	d.hasLast = false
	d.StrongCentreCount, d.StrongRimCount = 0, 0
}

func (d *TaikoDrums) Play(time float64, rim, right bool, info HitSoundInfo) {
	hit := taikoStrike{time, rim, right}
	strong := d.hasLast && hit.followsOppositeHand(d.last)
	pan := -0.2
	if right {
		pan = 0.2
	}
	group := 0
	if rim {
		group = 1
	}
	playing := d.voices[group][:0]
	if strong {
		// The strong strike replaces live voices of this colour, then uses
		// a centred base strike and its finish or whistle layer.
		pan = 0
		info = d.lastInfo
		if rim {
			d.StrongRimCount++
		} else {
			d.StrongCentreCount++
		}
	}
	for _, voice := range d.voices[group] {
		if !voice.IsMixed() {
			continue
		}
		if strong {
			bass.StopSample(voice)
		} else {
			playing = append(playing, voice)
		}
	}
	d.last, d.lastInfo, d.hasLast = hit, info, true
	volume := min(1, max(0.05, info.CustomVolume))
	if settings.Audio.IgnoreBeatmapSampleVolume {
		volume = 1
	}
	for _, sound := range taikoStrikeSounds(rim, strong) {
		bank := info.SampleSet
		if sound != taikoDon && info.AdditionSet != 0 {
			bank = info.AdditionSet
		}
		sample := d.sample(taikoSampleKey{bank, info.CustomIndex, sound})
		playing = append(playing, sample.PlayRVPos(volume, pan))
	}
	d.voices[group] = playing
}

func taikoBankName(bank int) string {
	switch bank {
	case 2:
		return "soft"
	case 3:
		return "drum"
	default:
		return "normal"
	}
}

func taikoFileSample(fileMap *files.FileMap, name string) *bass.Sample {
	if fileMap != nil {
		for _, ext := range []string{".wav", ".ogg", ".mp3"} {
			if path, err := fileMap.GetFile(name + ext); err == nil {
				if sample := bass.LoadSample(path); sample != nil {
					return sample
				}
			}
		}
	}
	return nil
}

func (d *TaikoDrums) sample(key taikoSampleKey) *bass.Sample {
	if sample := d.cache[key]; sample != nil {
		return sample
	}
	bank, sound := taikoBankName(key.bank), taikoSounds[key.sound]
	baseName := bank + "-" + sound
	sample, source := d.skinSamples.Find(skin.GameplaySample{Name: sound, Bank: bank, Prefix: "taiko-", CustomIndex: key.index})
	if sample == nil {
		for _, name := range []string{baseName, "normal-" + sound} {
			if sample = taikoFileSample(d.stockFiles, name); sample != nil {
				source = "Taiko bank " + name
				break
			}
		}
	}
	if sample == nil {
		if sample = d.classicSamples[baseName]; sample != nil {
			source = "osu!lazer Classic taiko-" + baseName + ".wav"
		}
	}
	if sample == nil {
		sample = d.generated[key.sound]
		if sample == nil {
			rim := key.sound == taikoKat || key.sound == taikoWhistle
			sample = bass.NewSampleData(taikoDrumWAV(rim, key.sound >= taikoFinish))
			d.generated[key.sound] = sample
		}
		source = "built-in Taiko " + sound
	}
	d.cache[key] = sample
	log.Printf("Taiko hitsound %s: %s", baseName, source)
	return sample
}

func taikoDrumWAV(rim, accent bool) []byte {
	const rate = 44100
	const count = rate * 13 / 100
	wav := make([]byte, 44+count*2)
	copy(wav[:4], "RIFF")
	copy(wav[8:16], "WAVEfmt ")
	copy(wav[36:40], "data")
	binary.LittleEndian.PutUint32(wav[4:], uint32(len(wav)-8))
	binary.LittleEndian.PutUint32(wav[16:], 16)
	binary.LittleEndian.PutUint16(wav[20:], 1)
	binary.LittleEndian.PutUint16(wav[22:], 1)
	binary.LittleEndian.PutUint32(wav[24:], rate)
	binary.LittleEndian.PutUint32(wav[28:], rate*2)
	binary.LittleEndian.PutUint16(wav[32:], 2)
	binary.LittleEndian.PutUint16(wav[34:], 16)
	binary.LittleEndian.PutUint32(wav[40:], count*2)

	var noiseState uint32 = 19
	for i := range count {
		t := float64(i) / rate
		noiseState = noiseState*1664525 + 1013904223
		noise := float64(noiseState>>16)/32768 - 1
		body := 0.80 * math.Sin(2*math.Pi*(126*t+1.6*(1-math.Exp(-t*68)))) * math.Exp(-t*33)
		attack := 0.24*noise*math.Exp(-t*170) + 0.22*math.Sin(2*math.Pi*860*t)*math.Exp(-t*92)
		if rim {
			body = 0.56 * math.Sin(2*math.Pi*1140*t) * math.Exp(-t*95)
			attack = 0.37*noise*math.Exp(-t*120) + 0.32*math.Sin(2*math.Pi*1976*t)*math.Exp(-t*130)
		}
		if accent {
			body = 0.65 * math.Sin(2*math.Pi*(265*t+1.2*(1-math.Exp(-t*80)))) * math.Exp(-t*37)
			attack = 0.40 * noise * math.Exp(-t*95)
			if rim {
				body = 0.53 * math.Sin(2*math.Pi*(1950*t-4*t*t)) * math.Exp(-t*42)
				attack = 0.25 * noise * math.Exp(-t*150)
			}
		}
		value := (body + attack) * min(1, t*2200) * min(1, (0.13-t)*100)
		sample := int16(max(-1, min(1, value)) * 30000)
		binary.LittleEndian.PutUint16(wav[44+i*2:], uint16(sample))
	}
	return wav
}
