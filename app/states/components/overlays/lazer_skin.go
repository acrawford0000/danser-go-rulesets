package overlays

import (
	"log"
	"math"

	"github.com/go-gl/mathgl/mgl32"
	camera2 "github.com/wieku/danser-go/app/bmath/camera"
	"github.com/wieku/danser-go/app/settings"
	"github.com/wieku/danser-go/app/skin"
	"github.com/wieku/danser-go/framework/graphics/batch"
	"github.com/wieku/danser-go/framework/graphics/font"
	"github.com/wieku/danser-go/framework/graphics/texture"
	"github.com/wieku/danser-go/framework/math/color"
	"github.com/wieku/danser-go/framework/math/vector"
)

type standardSkinLayout struct {
	components   map[string][]skin.LazerComponent
	hud          skin.LazerHUD
	playfield    skin.LazerDecorations
	rankedStatus string
	perfectPP    float64
	density      [200]float64
	avatar       *texture.TextureRegion
	flags        [2]*texture.TextureRegion
	assets       skin.LazerHUDAssets
	rank         skin.LazerRank
	rankAudible  bool
	rankShown    bool
	timing       skin.LazerTiming
	nativeTiming bool
}

func loadStandardSkinLayout() standardSkinLayout {
	hud := skin.GetLazerLayout("MainHUDComponents", "osu")
	playfield := skin.GetLazerLayout("Playfield", "osu")
	if len(hud)+len(playfield) > 0 {
		log.Printf("Standard lazer skin: read %d HUD and %d playfield entries", len(hud), len(playfield))
	}
	widgets := make(map[string][]skin.LazerComponent)
	for _, c := range hud {
		name := c.Name()
		switch name {
		case "DefaultScoreCounter":
			name = "LegacyScoreCounter"
		case "DefaultAccuracyCounter":
			name = "LegacyAccuracyCounter"
		case "DefaultComboCounter":
			name = "LegacyDefaultComboCounter"
		case "DefaultKeyCounterDisplay":
			name = "LegacyKeyCounterDisplay"
		case "DefaultHealthDisplay", "HealthDisplay":
			name = "LegacyHealthDisplay"
		}
		widgets[name] = append(widgets[name], c)
	}
	assets := skin.LoadLazerHUDAssets(hud, playfield)
	layout := standardSkinLayout{components: widgets, hud: skin.LoadLazerHUD(hud, assets.Fonts, nil), playfield: skin.LoadLazerDecorations(playfield, assets.Fonts), assets: assets}
	skin.VisitLazerComponents(hud, func(c skin.LazerComponent) {
		layout.rankAudible = layout.rankAudible || c.PlaysRankSamples()
		layout.rankShown = layout.rankShown || c.Name() == "DefaultRankDisplay" || c.Name() == "LegacyRankDisplay"
		layout.nativeTiming = layout.nativeTiming || c.Name() == "BarHitErrorMeter"
		switch c.Name() {
		case "PlayerAvatar":
			layout.avatar = skin.GetSkinSpriteFile("player-avatar.png")
		case "PlayerFlag":
			layout.flags[0] = skin.GetSkinSpriteFile("player-flag.png")
		case "PlayerTeamFlag":
			layout.flags[1] = skin.GetSkinSpriteFile("player-team-flag.png")
		}
	})
	return layout
}

func (overlay *ScoreOverlay) skinComponent(name string) (skin.LazerComponent, bool) {
	components := overlay.lazerLayout.components[name]
	if len(components) == 0 {
		return skin.LazerComponent{}, false
	}
	return components[len(components)-1], true
}

// drawSkinWidget moves an existing danser widget without changing its state,
// animations, or settings. Bounds describe its ordinary screen coordinates.
func (overlay *ScoreOverlay) drawSkinWidget(b *batch.QuadBatch, name string, from, size vector.Vector2d, referenceScale, rotationOffset float64, draw func()) {
	components := overlay.lazerLayout.components[name]
	if len(components) == 0 {
		draw()
		return
	}
	if size.X <= 0 || size.Y <= 0 {
		return
	}
	parent := vector.NewVec2d(overlay.ScaledWidth, overlay.ScaledHeight)
	projection := b.Projection
	for _, component := range components {
		b.SetCamera(projection.Mul4(widgetTransform(component, parent, from, size, referenceScale, rotationOffset)))
		draw()
	}
	b.SetCamera(projection)
}

func widgetTransform(component skin.LazerComponent, parent, from, size vector.Vector2d, referenceScale, rotationOffset float64) mgl32.Mat4 {
	units := parent.Y / 720
	scale := component.SizeScale()
	if rotationOffset == 90 {
		// Lazer's BarHitErrorMeter starts vertical. Danser's meter is
		// horizontal, so convert component dimensions and origin first.
		scale = vector.NewVec2d(scale.Y, scale.X)
		component.Width, component.Height = component.Height, component.Width
		horizontal := map[int]int{1: 8, 2: 16, 4: 32}
		vertical := map[int]int{8: 4, 16: 2, 32: 1}
		component.Origin = horizontal[component.Origin&7] | vertical[component.Origin&56]
	}
	scale = scale.Scl(1 / referenceScale)
	if component.Width != nil && *component.Width > 0 {
		scale.X *= *component.Width * units / size.X
	}
	if component.Height != nil && *component.Height > 0 {
		scale.Y *= *component.Height * units / size.Y
	}
	component.Position = component.Position.Scl(units)
	component.Rotation += rotationOffset
	angle := component.Rotation * math.Pi / 180
	to := component.TopLeft(parent, size.Mult(scale))
	return mgl32.Translate3D(to.X32(), to.Y32(), 0).
		Mul4(mgl32.HomogRotate3DZ(float32(angle))).
		Mul4(mgl32.Scale3D(scale.X32(), scale.Y32(), 1)).
		Mul4(mgl32.Translate3D(-from.X32(), -from.Y32(), 0))
}

func (overlay *ScoreOverlay) drawPlayfieldSkin(b *batch.QuadBatch, alpha float64) {
	if len(overlay.lazerLayout.playfield) == 0 {
		return
	}
	// Convert exported units to Standard's 512×384 playfield units using
	// the actual per-frame camera, including the selected playfield scale.
	delta := b.Projection.Mul4x1(mgl32.Vec4{0, 1, 0, 0})
	projectedHeight := math.Hypot(float64(delta[0])*overlay.ScaledWidth, float64(delta[1])*overlay.ScaledHeight) / 2
	if projectedHeight <= 0 {
		return
	}
	b.ResetTransform()
	b.SetColor(1, 1, 1, 1)
	overlay.lazerLayout.playfield.Draw(b, overlay.keyFont, vector.NewVec2d(camera2.OsuWidth, camera2.OsuHeight), vector.NewVec2d(0, 0), overlay.ScaledHeight/720/projectedHeight, alpha)
}

func (overlay *ScoreOverlay) drawHudSkin(b *batch.QuadBatch, alpha float64) {
	if len(overlay.lazerLayout.hud) == 0 {
		return
	}
	b.ResetTransform()
	b.SetColor(1, 1, 1, 1)
	parent := vector.NewVec2d(overlay.ScaledWidth, overlay.ScaledHeight)
	units := overlay.ScaledHeight / 768
	overlay.lazerLayout.hud.Draw(b, overlay.keyFont, parent, units, alpha, func(c skin.LazerComponent, space vector.Vector2d) {
		overlay.drawAdditionalHUDWidget(b, c, space, units, alpha)
	})
}

func (overlay *ScoreOverlay) drawTimingSkin(b *batch.QuadBatch, alpha float64) {
	_, hasLegacyBar := overlay.skinComponent("LegacyBarHitErrorMeter")
	urComponent, hasUR := overlay.skinComponent("TrianglesUnstableRateCounter")
	_, argonUR := overlay.skinComponent("ArgonUnstableRateCounter")
	if !overlay.lazerLayout.nativeTiming && !hasLegacyBar && !hasUR && !argonUR {
		overlay.hitErrorMeter.Draw(b, alpha)
		return
	}
	draw := func() { overlay.hitErrorMeter.DrawBar(b, alpha, !hasUR && !argonUR) }
	if hasLegacyBar {
		from, size := overlay.hitErrorMeter.LayoutBounds()
		overlay.drawSkinWidget(b, "LegacyBarHitErrorMeter", from, size, 1, 0, draw)
	} else if !overlay.lazerLayout.nativeTiming {
		draw()
	}
	if hasUR && settings.Gameplay.HitErrorMeter.ShowUnstableRate {
		opacity := overlay.hitErrorMeter.DrawOpacity(alpha)
		if opacity <= 0 {
			return
		}
		parent := vector.NewVec2d(overlay.ScaledWidth, overlay.ScaledHeight)
		urComponent.Position = urComponent.Position.Scl(overlay.ScaledHeight / 720)
		b.ResetTransform()
		b.SetColor(1, 1, 1, 1)
		urComponent.DrawText(b, font.GetFont("HUDFont"), parent, 15*settings.Gameplay.HitErrorMeter.UnstableRateScale, overlay.hitErrorMeter.UnstableRateText(), color.NewLA(1, float32(opacity)))
	}
}
