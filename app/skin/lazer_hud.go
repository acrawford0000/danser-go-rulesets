package skin

import (
	"math"
	"strings"
)

var beatmapAttributeNames = [...]string{
	"CircleSize", "HPDrain", "Accuracy", "ApproachRate", "StarRating", "Title", "Artist",
	"DifficultyName", "Creator", "Length", "RankedStatus", "BPM", "Source", "MaxPP",
}
var beatmapAttributeLabels = [...]string{
	"CS", "HP", "OD", "AR", "Star Rating", "Title", "Artist",
	"Difficulty Name", "Creator", "Length", "Ranked Status", "BPM", "Source", "Max PP",
}

var scoreAttributeNames = [...]string{"Username", "TotalScore", "MaxCombo", "Accuracy", "Date", "PP", "Rank", "Mods"}
var scoreAttributeLabels = [...]string{"Username", "Total Score", "Max Combo", "Accuracy", "Date", "PP", "Rank", "Mods"}

func FormatBeatmapHUD(c LazerComponent, values [14]string) string {
	return formatHUDTemplate(c, beatmapAttributeNames[:], beatmapAttributeLabels[:], values[:])
}

func FormatScoreHUD(c LazerComponent, values [8]string) string {
	return formatHUDTemplate(c, scoreAttributeNames[:], scoreAttributeLabels[:], values[:])
}

func formatHUDTemplate(c LazerComponent, names, labels, values []string) string {
	template := c.Settings.Template
	if template == "" {
		template = "{Label}: {Value}"
	}
	index := c.Settings.Attribute
	label, value := "", ""
	if index >= 0 && index < len(values) {
		label, value = labels[index], values[index]
	}
	pairs := make([]string, 0, 4+len(values)*2)
	pairs = append(pairs, "{Label}", label, "{Value}", value)
	for i, name := range names {
		if strings.Contains(template, "{"+name+"}") {
			pairs = append(pairs, "{"+name+"}", values[i])
		}
	}
	return strings.NewReplacer(pairs...).Replace(template)
}

// HUDObjectDensity counts objects overlapping each interval of the playable
// map, as the native lazer song-progress graphs do.
func HUDObjectDensity(count int, bounds func(int) (start, end float64)) [200]float64 {
	var bars [200]float64
	if count <= 0 {
		return bars
	}
	first, last := bounds(0)
	for i := 1; i < count; i++ {
		start, end := bounds(i)
		first, last = min(first, start), max(last, end)
	}
	if math.IsNaN(first) || math.IsNaN(last) || last < first {
		return bars
	}
	interval := (last - first + 1) / float64(len(bars))
	tallest := 0.0
	for i := 0; i < count; i++ {
		start, end := bounds(i)
		lo := min(len(bars)-1, max(0, int((start-first)/interval)))
		hi := min(len(bars)-1, max(0, int((end-first)/interval)))
		for j := lo; j <= hi; j++ {
			bars[j]++
			tallest = max(tallest, bars[j])
		}
	}
	if tallest > 0 {
		for i := range bars {
			bars[i] /= tallest
		}
	}
	return bars
}
