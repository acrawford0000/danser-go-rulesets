package beatmap

import (
	"cmp"
	"fmt"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/wieku/danser-go/app/beatmap/objects"
	"github.com/wieku/danser-go/framework/files"
)

const ModeTaiko = 1

type TaikoNoteKind uint8

const (
	TaikoCentre TaikoNoteKind = iota
	TaikoRim
	TaikoDrumroll
	TaikoSwell
)

type TaikoNote struct {
	Kind      TaikoNoteKind
	StartTime float64
	EndTime   float64
	Strong    bool
	HitSound  int
	HitSample string // Raw hitSample field, including any custom sample filename.
}

type TaikoMap struct {
	Metadata *BeatMap
	Notes    []TaikoNote
}

// ReadTaikoMap loads native Taiko notes without creating standard gameplay objects.
func ReadTaikoMap(reader io.Reader) (*TaikoMap, error) {
	metadata := NewBeatMap()
	metadata.Timings.SliderMult = 1.4
	metadata.SliderMultiplier = metadata.Timings.SliderMult
	metadata.Timings.TickRate = 1

	scanner := files.NewScanner(reader)
	buf := bufferPool.Get().(*[]byte)
	defer bufferPool.Put(buf)
	scanner.Buffer(*buf, cap(*buf))

	type objectLine struct {
		number int
		text   string
	}
	var objectLines []objectLine
	var section string
	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		if version, ok := strings.CutPrefix(line, "osu file format v"); ok && section == "" {
			metadata.Version, _ = strconv.Atoi(version)
			continue
		}
		if next := getSection(line); next != "" {
			section = next
			continue
		}

		switch section {
		case "General":
			if fields := tokenizeN(line, ":", 2); len(fields) == 2 {
				if fields[0] == "Mode" {
					if _, err := strconv.ParseInt(fields[1], 10, 64); err != nil {
						return nil, fmt.Errorf("line %d: invalid beatmap mode %q", lineNumber, fields[1])
					}
				}
				parseGeneral(fields, metadata)
			}
		case "Metadata":
			if fields := tokenizeN(line, ":", 2); len(fields) == 2 {
				parseMetadata(fields, metadata)
			}
		case "Difficulty":
			if fields := tokenizeN(line, ":", 2); len(fields) == 2 {
				parseDifficulty(fields, metadata)
			}
		case "Events":
			if fields := tokenize(line, ","); len(fields) >= 3 {
				parseEvents(fields, metadata)
			}
		case "TimingPoints":
			fields := tokenize(line, ",")
			if len(fields) < 2 {
				return nil, fmt.Errorf("line %d: expected a timing point", lineNumber)
			}
			if _, err := parseTaikoTime(fields[0]); err != nil {
				return nil, fmt.Errorf("line %d: invalid timing point: %w", lineNumber, err)
			}
			// NaN is a valid inherited timing value used to disable slider ticks.
			if value, err := strconv.ParseFloat(fields[1], 64); err != nil || math.IsInf(value, 0) || value == 0 || value > math.MaxInt32 {
				return nil, fmt.Errorf("line %d: invalid beat length %q", lineNumber, fields[1])
			}
			metadata.ParsePoint(line)
		case "HitObjects":
			objectLines = append(objectLines, objectLine{lineNumber, line})
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read beatmap: %w", err)
	}
	if metadata.Version < 5 {
		return nil, fmt.Errorf("Taiko inspection requires osu! beatmap format v5 or later")
	}
	if metadata.Mode == 0 {
		return nil, fmt.Errorf("standard-to-Taiko converts are unsupported; expected a native Taiko beatmap (mode 1)")
	}
	if metadata.Mode != ModeTaiko {
		return nil, fmt.Errorf("expected a native Taiko beatmap (mode 1), found mode %d", metadata.Mode)
	}
	if !metadata.Timings.HasPoints() {
		return nil, fmt.Errorf("Taiko beatmap contains no timing points")
	}
	if len(objectLines) == 0 {
		return nil, fmt.Errorf("Taiko beatmap contains no hit objects")
	}
	metadata.FinalizePoints()

	beatmap := &TaikoMap{Metadata: metadata, Notes: make([]TaikoNote, 0, len(objectLines))}
	for _, line := range objectLines {
		note, err := parseTaikoNote(tokenize(line.text, ","), metadata)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line.number, err)
		}
		beatmap.Notes = append(beatmap.Notes, note)
		metadata.Length = max(metadata.Length, int(math.Ceil(note.EndTime)))
	}
	slices.SortStableFunc(beatmap.Notes, func(a, b TaikoNote) int {
		return cmp.Compare(a.StartTime, b.StartTime)
	})
	return beatmap, nil
}

func parseTaikoNote(fields []string, metadata *BeatMap) (note TaikoNote, err error) {
	if len(fields) < 5 {
		return note, fmt.Errorf("expected at least five hit object fields")
	}
	start, err := parseTaikoTime(fields[2])
	if err != nil {
		return note, err
	}
	objectType, err := strconv.Atoi(fields[3])
	if err != nil || objectType < 0 {
		return note, fmt.Errorf("invalid hit object type %q", fields[3])
	}
	hitSound, err := strconv.Atoi(fields[4])
	if err != nil || hitSound < 0 {
		return note, fmt.Errorf("invalid hitsound %q", fields[4])
	}
	const (
		whistle = 2
		finish  = 4
		clap    = 8
	)
	note = TaikoNote{StartTime: start, EndTime: start, HitSound: hitSound}
	sampleIndex := 5
	switch kind := objects.Type(objectType) & (objects.CIRCLE | objects.SLIDER | objects.SPINNER | objects.LONGNOTE); kind {
	case objects.CIRCLE:
		if hitSound&(clap|whistle) != 0 {
			note.Kind = TaikoRim
		}
		note.Strong = hitSound&finish != 0
		metadata.Circles++
	case objects.SLIDER:
		if len(fields) < 8 {
			return note, fmt.Errorf("expected a drumroll path, span count and length")
		}
		spans, spanErr := strconv.Atoi(fields[6])
		length, lengthErr := strconv.ParseFloat(fields[7], 64)
		if spanErr != nil || spans < 1 || lengthErr != nil || length < 0 || math.IsNaN(length) || math.IsInf(length, 0) {
			return note, fmt.Errorf("invalid drumroll span count or length")
		}
		// Native Taiko roll duration uses all spans and the velocity at the roll's start.
		point := metadata.Timings.GetPointAt(start)
		beatLength := point.GetBeatLengthLazer()
		duration := length * float64(spans) * beatLength / (100 * metadata.SliderMultiplier)
		if metadata.SliderMultiplier <= 0 || beatLength <= 0 || math.IsNaN(duration) || math.IsInf(duration, 0) || start+duration > math.MaxInt32 {
			return note, fmt.Errorf("invalid drumroll duration")
		}
		note.Kind = TaikoDrumroll
		note.Strong = hitSound&finish != 0
		note.EndTime = start + math.Trunc(duration)
		sampleIndex = 10
		metadata.Sliders++
	case objects.SPINNER:
		if len(fields) < 6 {
			return note, fmt.Errorf("expected a swell end time")
		}
		end, err := parseTaikoTime(fields[5])
		if err != nil || end < start {
			return note, fmt.Errorf("invalid swell end time %q", fields[5])
		}
		note.Kind = TaikoSwell
		note.EndTime = end
		sampleIndex = 6
		metadata.Spinners++
	default:
		return note, fmt.Errorf("unsupported Taiko hit object type %d", objectType)
	}
	if len(fields) > sampleIndex {
		note.HitSample = strings.Join(fields[sampleIndex:], ",")
	}
	return note, nil
}

func parseTaikoTime(value string) (float64, error) {
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(parsed) || parsed < math.MinInt32 || parsed > math.MaxInt32 {
		return 0, fmt.Errorf("invalid time %q", value)
	}
	return parsed, nil
}
