package skin

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/wieku/danser-go/framework/bass"
	"github.com/wieku/danser-go/framework/graphics/font"
	"github.com/wieku/danser-go/framework/graphics/texture"
)

type LazerFonts map[string]*font.Font

type LazerHUDAssets struct {
	Fonts       LazerFonts
	TimingIcons [2]*texture.TextureRegion
	RankSounds  [2]*bass.Sample
	argonDigits map[rune]*texture.TextureRegion
}

const lazerResourceScript = `
$ErrorActionPreference = 'Stop'
$assembly = [Reflection.Assembly]::LoadFrom($env:DANSER_LAZER_FONT_ASSEMBLY)
$names = $assembly.GetManifestResourceNames()
$stdout = [Console]::OpenStandardOutput()
$zip = [IO.Compression.ZipArchive]::new($stdout, [IO.Compression.ZipArchiveMode]::Create, $true)
try {
    $patterns = @()
    foreach ($face in $env:DANSER_LAZER_FONT_FACES.Split(',')) {
        if (!$face) { continue }
        $patterns += '^osu\.Game\.Resources\.Fonts\.[^.]+\.' + [Regex]::Escape($face) + '(?:\.(?:bin|fnt)|_\d+\.png)$'
    }
    if ($env:DANSER_LAZER_HUD_RESOURCES -match 'digits') { $patterns += '\.Gameplay\.Fonts\.argon-counter-[^.]+\.png$' }
    if ($env:DANSER_LAZER_HUD_RESOURCES -match 'timing') { $patterns += '\.Textures\.Icons\.(?:hare|tortoise)\.png$' }
    if ($env:DANSER_LAZER_HUD_RESOURCES -match 'rank') { $patterns += '\.Samples\.Gameplay\.Argon\.rank-(?:up|down)\.wav$' }
    if (!$patterns) { return }
    foreach ($name in $names) {
        if ($name -notmatch ($patterns -join '|')) { continue }
        $parts = $name.Split('.')
        $filename = $parts[-2] + '.' + $parts[-1]
        $entry = $zip.CreateEntry($filename, [IO.Compression.CompressionLevel]::NoCompression).Open()
        $resource = $assembly.GetManifestResourceStream($name)
        try { $resource.CopyTo($entry) }
        finally { $resource.Dispose(); $entry.Dispose() }
    }
}
finally { $zip.Dispose(); $stdout.Dispose() }
`

// LoadLazerHUDAssets reads only the resources used by the active layout.
func LoadLazerHUDAssets(groups ...[]LazerComponent) (result LazerHUDAssets) {
	var faces []string
	var digits, timing, rank bool
	add := func(face string) {
		for _, previous := range faces {
			if face == previous {
				return
			}
		}
		faces = append(faces, face)
	}
	for _, group := range groups {
		VisitLazerComponents(group, func(c LazerComponent) {
			rank = rank || c.PlaysRankSamples()
			switch c.Name() {
			case "TextElement", "BeatmapAttributeText", "ScoreAttributeText", "PlayerName":
				add(c.lazerTypeface())
			case "BarHitErrorMeter":
				timing = timing || c.Settings.LabelStyle == nil || *c.Settings.LabelStyle == 1
				add("Torus-Regular")
			case "ArgonScoreCounter", "ArgonAccuracyCounter", "ArgonComboCounter", "ArgonJudgementCounterDisplay", "ArgonUnstableRateCounter", "ArgonPerformancePointsCounter":
				digits = true
				add("Torus-Bold")
			case "ArgonSongProgress", "ArgonKeyCounterDisplay":
				add("Torus-Bold")
			case "LegacyRankDisplay", "LegacyBarHitErrorMeter", "DefaultSongProgress", "DefaultKeyCounterDisplay", "LegacyKeyCounterDisplay":
				add("Torus-Regular")
			case "DefaultRankDisplay", "DefaultScoreCounter", "DefaultAccuracyCounter", "DefaultComboCounter", "LongestComboCounter", "BPMCounter", "ClicksPerSecondCounter", "JudgementCounterDisplay", "TrianglesUnstableRateCounter", "UnstableRateCounter", "PerformancePointsCounter", "TrianglesPerformancePointsCounter", "LegacyPerformancePointsCounter":
				add("Venera-Bold")
			}
		})
	}
	var requested []string
	if digits {
		requested = append(requested, "digits")
	}
	if timing {
		requested = append(requested, "timing")
	}
	if rank {
		for i, sample := range [...]string{"rank-down", "rank-up"} {
			result.RankSounds[i] = GetSample("Gameplay/" + sample)
			if result.RankSounds[i] == nil {
				result.RankSounds[i] = GetSample(sample)
			}
		}
		if result.RankSounds[0] == nil || result.RankSounds[1] == nil {
			requested = append(requested, "rank")
		}
	}
	if len(faces)+len(requested) == 0 || LazerInstallDir() == "" {
		return result
	}
	path, err := filepath.Abs(filepath.Join(LazerInstallDir(), "osu.Game.Resources.dll"))
	if err != nil {
		return result
	}
	if _, err = os.Stat(path); err != nil {
		return result
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "pwsh", "-NoProfile", "-NonInteractive", "-Command", lazerResourceScript)
	cmd.Env = append(os.Environ(), "DANSER_LAZER_FONT_ASSEMBLY="+path, "DANSER_LAZER_FONT_FACES="+strings.Join(faces, ","),
		"DANSER_LAZER_HUD_RESOURCES="+strings.Join(requested, ","))
	data, err := cmd.Output()
	if err != nil {
		log.Printf("Lazer HUD fonts unavailable: %v", err)
		return result
	}
	assets, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		log.Printf("Lazer HUD font resources: %v", err)
		return result
	}
	files := make(map[string]*zip.File, len(assets.File))
	for _, asset := range assets.File {
		files[strings.ToLower(asset.Name)] = asset
	}
	fonts := make(LazerFonts)
	for _, face := range faces {
		loaded, err := loadLazerFont(files, face)
		if err != nil {
			log.Printf("Lazer HUD font %s unavailable: %v", face, err)
			continue
		}
		fonts[face] = loaded
	}
	log.Printf("Lazer HUD fonts loaded: %d/%d", len(fonts), len(faces))
	result.Fonts = fonts
	if digits {
		result.argonDigits = make(map[rune]*texture.TextureRegion)
		for _, ch := range "0123456789x.%#" {
			name := string(ch)
			switch ch {
			case '.':
				name = "dot"
			case '%':
				name = "percentage"
			case '#':
				name = "wireframes"
			}
			result.argonDigits[ch] = loadLazerTexture(files["argon-counter-"+name+".png"])
		}
	}
	if timing {
		result.TimingIcons = [2]*texture.TextureRegion{loadLazerTexture(files["hare.png"]), loadLazerTexture(files["tortoise.png"])}
	}
	if rank {
		for i, name := range [...]string{"rank-down.wav", "rank-up.wav"} {
			file := files[name]
			if result.RankSounds[i] != nil || file == nil {
				continue
			}
			r, err := file.Open()
			if err == nil {
				data, err := io.ReadAll(r)
				r.Close()
				if err == nil && len(data) > 0 {
					result.RankSounds[i] = bass.NewSampleData(data)
				}
			}
		}
	}
	return result
}

func loadLazerTexture(file *zip.File) *texture.TextureRegion {
	if file == nil {
		return nil
	}
	r, err := file.Open()
	if err != nil {
		return nil
	}
	defer r.Close()
	img, err := png.Decode(r)
	if err != nil {
		return nil
	}
	pixels := image.NewNRGBA(img.Bounds())
	draw.Draw(pixels, pixels.Bounds(), img, img.Bounds().Min, draw.Src)
	tex := texture.NewTextureSingle(pixels.Rect.Dx(), pixels.Rect.Dy(), 1)
	tex.SetData(0, 0, pixels.Rect.Dx(), pixels.Rect.Dy(), pixels.Pix)
	region := tex.GetRegion()
	return &region
}

func loadLazerFont(files map[string]*zip.File, face string) (*font.Font, error) {
	face = strings.ToLower(face)
	metrics := files[face+".bin"]
	if metrics == nil {
		metrics = files[face+".fnt"]
	}
	if metrics == nil {
		return nil, os.ErrNotExist
	}
	f, err := metrics.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}
	return font.LoadBitmapFont(data, func(page int) (io.ReadCloser, error) {
		index := strconv.Itoa(page)
		file := files[face+"_"+index+".png"]
		if file == nil {
			file = files[face+"_0"+index+".png"]
		}
		if file == nil {
			return nil, fmt.Errorf("missing page %d", page)
		}
		return file.Open()
	})
}

func (c LazerComponent) lazerTypeface() string {
	family := "Torus"
	if c.Settings.Font != nil {
		switch *c.Settings.Font {
		case 0:
			family = "Venera"
		case 2:
			family = "Torus-Alternate"
		case 3:
			family = "Inter"
		}
	}
	weight := "Regular"
	switch c.Settings.TextWeight {
	case 300:
		weight = "Light"
	case 600:
		weight = "SemiBold"
	case 700:
		weight = "Bold"
	case 900:
		if family == "Venera" {
			weight = "Black"
		} else {
			weight = "Bold"
		}
	}
	if family == "Venera" && (weight == "Regular" || weight == "SemiBold") {
		weight = "Bold"
	}
	return family + "-" + weight
}

func (f LazerFonts) Typeface(face, text string, fallback *font.Font) *font.Font {
	if loaded := f[face]; loaded != nil && loaded.HasGlyphs(text) {
		return loaded
	}
	return fallback
}

func (f LazerFonts) Component(c LazerComponent, text string, fallback *font.Font) *font.Font {
	return f.Typeface(c.lazerTypeface(), text, fallback)
}
