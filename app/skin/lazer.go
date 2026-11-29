package skin

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/wieku/danser-go/framework/graphics/texture"
	"github.com/wieku/danser-go/framework/math/vector"
)

type LazerComponent struct {
	Type            string
	Position        vector.Vector2d
	Scale           *vector.Vector2d
	Rotation        float64
	Width, Height   *float64
	Anchor, Origin  int
	UsesFixedAnchor bool
	Children        []LazerComponent
	Settings        struct {
		SpriteName             string   `json:"sprite_name"`
		Opacity                *float32 `json:"opacity"`
		Text                   string   `json:"text"`
		TextColour             string   `json:"text_colour"`
		ShowLabel              *bool    `json:"show_label"`
		Attribute              int      `json:"attribute"`
		Template               string   `json:"template"`
		AccentColour           string   `json:"accent_colour"`
		UseRelativeSize        bool     `json:"use_relative_size"`
		JudgementCount         *int     `json:"judgement_count"`
		JudgementSpacing       *float64 `json:"judgement_spacing"`
		JudgementShape         int      `json:"judgement_shape"`
		JudgementLineThickness *float64 `json:"judgement_line_thickness"`
		ColourBarVisibility    *bool    `json:"colour_bar_visibility"`
		ShowMovingAverage      *bool    `json:"show_moving_average"`
		CentreMarkerStyle      *int     `json:"centre_marker_style"`
		LabelStyle             *int     `json:"label_style"`
		Mode                   int      `json:"mode"`
		FlowDirection          int      `json:"flow_direction"`
		ShowMaxJudgement       *bool    `json:"show_max_judgement"`
		ShowJudgementNames     *bool    `json:"show_judgement_names"`
		ShowTime               *bool    `json:"show_time"`
		ShowGraph              *bool    `json:"show_graph"`
		AccuracyDisplay        int      `json:"accuracy_display"`
		CornerRadius           *float64 `json:"corner_radius"`
		Font                   *int     `json:"font"`
		TextWeight             int      `json:"text_weight"`
		PlaySamples            *bool    `json:"play_samples"`
		WireframeOpacity       *float64 `json:"wireframe_opacity"`
		BarHeight              *float64 `json:"bar_height"`
		InvertShear            bool     `json:"invert_shear"`
	}
}

func (c LazerComponent) PlaysRankSamples() bool {
	return (c.Name() == "DefaultRankDisplay" || c.Name() == "LegacyRankDisplay") &&
		(c.Settings.PlaySamples == nil || *c.Settings.PlaySamples)
}

func (c LazerComponent) ShowJudgementLabels() bool {
	if c.Settings.ShowJudgementNames != nil {
		return *c.Settings.ShowJudgementNames
	}
	return c.Settings.ShowLabel == nil || *c.Settings.ShowLabel
}

// AnchorPoint returns the location about which the component is transformed.
func (c LazerComponent) AnchorPoint(parentSize vector.Vector2d) vector.Vector2d {
	return parentSize.Mult(lazerAnchor(c.Anchor)).Add(c.Position)
}

// LocalPoint locates a point within a component in the parent's coordinate space.
func (c LazerComponent) LocalPoint(parentSize, size, point vector.Vector2d) vector.Vector2d {
	return c.AnchorPoint(parentSize).Add(point.Sub(size.Mult(lazerAnchor(c.Origin))).Rotate(c.Rotation * math.Pi / 180))
}

// Name strips the .NET namespace and assembly identity. Callers select
// recognised components without instantiating types supplied by the archive.
func (c LazerComponent) Name() string {
	name, _, _ := strings.Cut(c.Type, ",")
	switch name = name[strings.LastIndexByte(name, '.')+1:]; name {
	case "LegacyComboCounter":
		return "LegacyDefaultComboCounter"
	case "SongProgress":
		return "DefaultSongProgress"
	default:
		return name
	}
}

func (c LazerComponent) SizeScale() vector.Vector2d {
	if c.Scale == nil {
		return vector.NewVec2d(1, 1)
	}
	return *c.Scale
}

// Lazer layout anchors encode the horizontal and vertical edges independently.
func lazerAnchor(anchor int) vector.Vector2d {
	var x, y float64
	switch anchor & 56 {
	case 16:
		x = 0.5
	case 32:
		x = 1
	}
	switch anchor & 7 {
	case 2:
		y = 0.5
	case 4:
		y = 1
	}
	return vector.NewVec2d(x, y)
}

// TopLeft resolves a component in its parent with size in danser layout units.
func (c LazerComponent) TopLeft(parentSize, componentSize vector.Vector2d) vector.Vector2d {
	return c.LocalPoint(parentSize, componentSize, vector.Vector2d{})
}

// GetLazerLayout reads a named gameplay layout from the current extracted skin.
// Legacy skins without this file continue to use danser's default placement.
func GetLazerLayout(target, ruleset string) []LazerComponent {
	checkInit()
	if CurrentSkin == defaultName || skinPathCache == nil {
		return nil
	}
	name := target + ".json"
	path, err := skinPathCache.GetFile(name)
	if err != nil {
		return nil
	}
	file, err := os.Open(path)
	if err != nil {
		log.Printf("SkinManager: Cannot open %s: %v", name, err)
		return nil
	}
	defer file.Close()
	components, err := readLazerLayout(file, target, ruleset)
	if err != nil {
		log.Printf("SkinManager: Cannot read %s: %v", name, err)
		return nil
	}
	return components
}

func readLazerLayout(reader io.Reader, target, ruleset string) ([]LazerComponent, error) {
	const maxBytes = 2 << 20
	raw, err := io.ReadAll(io.LimitReader(reader, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxBytes {
		return nil, fmt.Errorf("lazer layout exceeds %d bytes", maxBytes)
	}
	raw = bytes.TrimSpace(bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf}))
	var layout struct {
		Version      int
		DrawableInfo map[string][]LazerComponent
	}
	if len(raw) > 0 && raw[0] == '[' {
		var global []LazerComponent
		err = json.Unmarshal(raw, &global)
		layout.DrawableInfo = map[string][]LazerComponent{"global": global}
	} else {
		err = json.Unmarshal(raw, &layout)
	}
	if err != nil {
		return nil, err
	}
	if layout.Version < 0 || layout.Version > 1 {
		return nil, fmt.Errorf("unsupported lazer layout version %d", layout.Version)
	}
	components := layout.DrawableInfo["global"]
	var migrated []LazerComponent
	if layout.Version == 0 && target == "MainHUDComponents" {
		components = nil
		for _, component := range layout.DrawableInfo["global"] {
			switch component.Name() {
			case "LegacyDefaultComboCounter", "DefaultComboCounter", "ArgonComboCounter":
				migrated = append(migrated, component)
			default:
				components = append(components, component)
			}
		}
	}
	if ruleset != "" && ruleset != "global" {
		components = append(components, layout.DrawableInfo[ruleset]...)
		components = append(components, migrated...)
	}
	return components, nil
}

// GetSkinSpriteFile loads a named PNG or JPEG from the current skin's file map.
func GetSkinSpriteFile(name string) *texture.TextureRegion {
	checkInit()
	name = strings.ReplaceAll(name, "\\", "/")
	if CurrentSkin == defaultName || skinPathCache == nil || !filepath.IsLocal(name) {
		return nil
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png", ".jpg", ".jpeg":
	default:
		return nil
	}
	textureLock.Lock()
	defer textureLock.Unlock()
	key := "file:" + name
	region, exists := skinCache[key]
	if !exists {
		region = loadTexture(name, SKIN)
		skinCache[key] = region
	}
	return region
}
