package skin

import (
	"database/sql"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wieku/danser-go/app/settings"
	"github.com/wieku/danser-go/framework/math/vector"
)

func TestLegacyProgressUsesPlayableBounds(t *testing.T) {
	for _, entry := range []struct{ now, want float64 }{
		{-500, -1}, {0, -1}, {1000, -.5}, {2000, 0}, {2500, .25}, {3000, .5}, {4000, 1}, {5000, 1},
	} {
		if got := LazerSongProgress(entry.now, 0, 2000, 4000); got != entry.want {
			t.Errorf("progress at %v = %v, want %v", entry.now, got, entry.want)
		}
	}
	if got := LazerSongProgress(3000, 0, 2000, 2000); got != 0 {
		t.Fatalf("one-object progress = %v", got)
	}
}

func TestNativeFontAndWidgetSettings(t *testing.T) {
	for _, entry := range []struct{ raw, face string }{
		{`{}`, "Torus-Regular"}, {`{"font":0}`, "Venera-Bold"}, {`{"font":0,"text_weight":900}`, "Venera-Black"},
		{`{"font":2,"text_weight":600}`, "Torus-Alternate-SemiBold"}, {`{"font":3,"text_weight":700}`, "Inter-Bold"},
	} {
		var widget LazerComponent
		if err := json.Unmarshal([]byte(entry.raw), &widget.Settings); err != nil {
			t.Fatal(err)
		}
		if got := widget.lazerTypeface(); got != entry.face {
			t.Errorf("typeface for %s = %s, want %s", entry.raw, got, entry.face)
		}
	}
	var widget LazerComponent
	if err := json.Unmarshal([]byte(`{"show_judgement_names":false,"show_label":true,"centre_marker_style":0,"label_style":0}`), &widget.Settings); err != nil {
		t.Fatal(err)
	}
	if widget.ShowJudgementLabels() || widget.Settings.LabelStyle == nil || *widget.Settings.LabelStyle != 0 ||
		widget.Settings.CentreMarkerStyle == nil || *widget.Settings.CentreMarkerStyle != 0 {
		t.Fatalf("explicit disabled values were lost: %+v", widget.Settings)
	}
}

func TestLazerLayoutGroupsAndAnchors(t *testing.T) {
	raw := `{"Version":1,"DrawableInfo":{
	  "global":[{"Type":"osu.Game.Skinning.LegacyScoreCounter, osu.Game, Version=2026.602.0.0",
	             "Anchor":33,"Origin":33,"Position":{"x":-10,"y":7}}],
	  "taiko":[{"Type":"osu.Game.Skinning.SkinnableSprite, osu.Game","Anchor":36,"Origin":36,
	            "Scale":{"x":0.5,"y":1.5},"Settings":{"sprite_name":"picture.jpg"}}],
	  "osu":[{"Type":"osu.Game.Skinning.LegacyDefaultComboCounter, osu.Game"}]}}`
	components, err := readLazerLayout(strings.NewReader(raw), "MainHUDComponents", "taiko")
	if err != nil {
		t.Fatal(err)
	}
	if len(components) != 2 || components[0].Name() != "LegacyScoreCounter" || components[1].Settings.SpriteName != "picture.jpg" {
		t.Fatalf("unexpected Taiko layout: %+v", components)
	}
	parent, size := vector.NewVec2d(1280, 720), vector.NewVec2d(70, 40)
	if got := components[0].TopLeft(parent, size); got != vector.NewVec2d(1200, 7) {
		t.Fatalf("top-right anchor = %v", got)
	}
	if got := components[1].TopLeft(parent, size); got != vector.NewVec2d(1210, 680) {
		t.Fatalf("bottom-right anchor = %v", got)
	}
	if got := components[1].SizeScale(); got != vector.NewVec2d(0.5, 1.5) {
		t.Fatalf("scale = %v", got)
	}
}

func TestOlderLazerHUDMigratesCombosAndRetainsChildren(t *testing.T) {
	raw := "\xef\xbb\xbf" + `[{"Type":"LegacyComboCounter"},{"Type":"BoxElement","Children":[{"Type":"TextElement"}]},
		{"Type":"BarHitErrorMeter"},{"Type":"BarHitErrorMeter"}]`
	values, err := readLazerLayout(strings.NewReader(raw), "MainHUDComponents", "taiko")
	if err != nil {
		t.Fatal(err)
	}
	if len(values) != 4 || values[0].Name() != "BoxElement" || values[3].Name() != "LegacyDefaultComboCounter" {
		t.Fatalf("layout migration: %+v", values)
	}
	var names []string
	VisitLazerComponents(values, func(c LazerComponent) { names = append(names, c.Name()) })
	if strings.Join(names, ",") != "BoxElement,TextElement,BarHitErrorMeter,BarHitErrorMeter,LegacyDefaultComboCounter" {
		t.Fatalf("incorrect draw order: %v", names)
	}
}

func TestLazerHUDTemplates(t *testing.T) {
	var widget LazerComponent
	widget.Settings.Attribute = 10
	widget.Settings.Template = "{Label}: {Value} / {BPM}bpm / {MaxPP}pp"
	values := [14]string{10: "Ranked", 11: "230", 13: "347"}
	if got := FormatBeatmapHUD(widget, values); got != "Ranked Status: Ranked / 230bpm / 347pp" {
		t.Fatalf("beatmap text = %q", got)
	}
	widget.Settings.Attribute = 5
	widget.Settings.Template = "{Username} · {Value}pp · {Rank}"
	if got := FormatScoreHUD(widget, [8]string{0: "Player", 5: "250", 6: "A"}); got != "Player · 250pp · A" {
		t.Fatalf("score text = %q", got)
	}
}

func TestLazerRankedStatusRequiresMatchingRevision(t *testing.T) {
	path := t.TempDir()
	db, err := sql.Open("sqlite3", filepath.Join(path, "online.db"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec("CREATE TABLE osu_beatmaps(checksum TEXT, approved INTEGER); INSERT INTO osu_beatmaps VALUES ('abc', 1)")
	closeErr := db.Close()
	if err != nil || closeErr != nil {
		t.Fatalf("seed database: %v, %v", err, closeErr)
	}
	previous := settings.General.LazerDataDir
	settings.General.LazerDataDir = path
	t.Cleanup(func() { settings.General.LazerDataDir = previous })
	if got := LazerBeatmapStatus("ABC"); got != "Ranked" {
		t.Fatalf("cached status = %q", got)
	}
	if got := LazerBeatmapStatus("abd"); got != "Unknown" {
		t.Fatalf("nonmatching status = %q", got)
	}
}

func TestUnsupportedLazerLayoutVersion(t *testing.T) {
	if _, err := readLazerLayout(strings.NewReader(`{"Version":2}`), "MainHUDComponents", "osu"); err == nil {
		t.Fatal("unsupported versions should use the default HUD")
	}
}
