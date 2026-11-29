package states

import (
	"log"
	"strings"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/wieku/danser-go/app/rulesets/taiko"
	"github.com/wieku/danser-go/app/skin"
	"github.com/wieku/danser-go/framework/graphics/font"
	"github.com/wieku/danser-go/framework/math/color"
	"github.com/wieku/danser-go/framework/math/vector"
)

func (p *TaikoPlayer) loadLazerSkin() {
	p.hudLayout = skin.GetLazerLayout("MainHUDComponents", "taiko")
	p.playfieldLayout = skin.GetLazerLayout("Playfield", "taiko")
	if len(p.hudLayout)+len(p.playfieldLayout) == 0 {
		return
	}
	p.hudRankedStatus = skin.LazerBeatmapStatus(p.replay.Map.Metadata.MD5)
	needsPerformance := false
	needsDensity := false
	checkPerformance := func(c skin.LazerComponent) {
		name := c.Name()
		p.hudRankShown = p.hudRankShown || name == "DefaultRankDisplay" || name == "LegacyRankDisplay"
		p.hudRankAudible = p.hudRankAudible || c.PlaysRankSamples()
		if name == "LegacyKeyCounterDisplay" && p.keyFont == nil {
			p.keyFont = skin.GetFont("scoreentry")
			p.keyTexture = skin.GetTexture("inputoverlay-key")
		}
		if name == "LegacyHealthDisplay" && p.healthBackground == nil {
			p.healthBackground = skin.GetTexture("scorebar-bg")
			p.healthFill = skin.GetFrames("scorebar-colour", true)
			p.healthFrameTime = skin.GetInfo().GetFrameTime(len(p.healthFill))
		}
		if (name == "ArgonSongProgress" || name == "DefaultSongProgress") && (c.Settings.ShowGraph == nil || *c.Settings.ShowGraph) {
			needsDensity = true
		}
		if strings.HasSuffix(name, "PerformancePointsCounter") || name == "ScoreAttributeText" ||
			name == "BeatmapAttributeText" && (c.Settings.Attribute == 4 || c.Settings.Attribute == 13 ||
				strings.Contains(c.Settings.Template, "{MaxPP}") || strings.Contains(c.Settings.Template, "{StarRating}")) {
			needsPerformance = true
		}
	}
	skin.VisitLazerComponents(p.hudLayout, checkPerformance)
	skin.VisitLazerComponents(p.playfieldLayout, checkPerformance)
	if needsDensity {
		notes := p.replay.Map.Notes
		p.hudDensity = skin.HUDObjectDensity(len(notes), func(i int) (float64, float64) {
			return notes[i].StartTime, notes[i].EndTime
		})
	}
	if needsPerformance {
		if p.replay.Live {
			live, err := taiko.StartLivePerformance(p.replay, skin.LazerInstallDir())
			if err != nil {
				log.Printf("Taiko live HUD performance: %v", err)
			} else {
				p.livePerformance, p.hudPerformance = live, live.Info
				live.Bind(p.sim)
				log.Printf("Taiko live HUD performance: %.3f stars, %.2f max PP", live.Info.Stars, live.Info.MaxPP)
			}
		} else {
			performance, err := taiko.LoadPerformance(p.replay, skin.LazerInstallDir())
			if err != nil {
				log.Printf("Taiko HUD performance: %v", err)
			} else {
				p.hudPerformance = performance
				log.Printf("Taiko HUD performance: %.3f stars, %.2f max PP, %.2f replay PP", performance.Stars, performance.MaxPP, performance.Points[len(performance.Points)-1])
			}
		}
	}
	p.loadTaikoHUDImages()
	prepare := func(c *skin.LazerComponent) {
		if c.Name() == "BeatmapAttributeText" {
			c.Settings.Text = p.taikoAttributeText(*c)
		}
	}
	p.hudAssets = skin.LoadLazerHUDAssets(p.hudLayout, p.playfieldLayout)
	p.hudTree = skin.LoadLazerHUD(p.hudLayout, p.hudAssets.Fonts, prepare)
	p.playfieldTree = skin.LoadLazerHUD(p.playfieldLayout, p.hudAssets.Fonts, prepare)
	log.Printf("Taiko lazer skin: read %d HUD and %d playfield entries", len(p.hudLayout), len(p.playfieldLayout))
}

func (p *TaikoPlayer) drawSkinnedText(c skin.LazerComponent, parent vector.Vector2d, f *font.Font, size float64, text string, tint color.Color) {
	c.DrawText(p.batch, f, parent, size, text, tint)
}

func (p *TaikoPlayer) drawLazerExtras(width, now float64, geometry taikoLane) {
	screen := vector.NewVec2d(width, 720)
	p.drawConfiguredTaikoHUD(p.hudTree, screen, now, taikoHUDUnit)
	if len(p.playfieldTree) > 0 {
		camera := p.batch.Projection
		p.batch.SetCamera(camera.Mul4(mgl32.Translate3D(0, float32(geometry.top), 0)))
		p.drawConfiguredTaikoHUD(p.playfieldTree, vector.NewVec2d(width, geometry.height), now, geometry.scale)
		p.batch.SetCamera(camera)
	}
}

func (p *TaikoPlayer) clicksPerSecond(now float64) int {
	hits := 0
	for _, time := range p.recentClicks[:min(p.clicksSeen, len(p.recentClicks))] {
		if time > now-1000 {
			hits++
		}
	}
	return hits
}
