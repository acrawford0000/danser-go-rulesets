package taiko

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/wieku/danser-go/app/beatmap"
	"github.com/wieku/danser-go/app/beatmap/difficulty"
)

type Result uint8

const (
	Pending Result = iota
	Great
	OK
	Miss
	RollComplete
	SwellComplete
	SwellMiss
)

type NoteState struct {
	Result         Result
	Time           float64
	Hits, Required int
	Bonus          bool
	tickSpacing    float64
	nextTick       int
	lastAction     DrumAction
	lastHitTime    float64
}

type Summary struct {
	Great, OK, Miss, StrongBonus, RollHits int
	SwellsCompleted, SwellsMissed          int
	Combo, MaxCombo                        int
	Score                                  int64
	UnstableRate                           float64
	Health                                 float64
	LastResult                             Result
	LastTime                               float64
}

func (s Summary) Rank() string {
	accuracy := s.Accuracy()
	switch {
	case accuracy == 1:
		return "SS"
	case accuracy >= 0.95 && s.Miss == 0:
		return "S"
	case accuracy >= 0.90:
		return "A"
	case accuracy >= 0.80:
		return "B"
	case accuracy >= 0.70:
		return "C"
	default:
		return "D"
	}
}

type TimingHit struct {
	Time, Offset float64
	Note         int
}

func (s Summary) Accuracy() float64 {
	if total := s.Great + s.OK + s.Miss; total > 0 {
		return (float64(s.Great) + float64(s.OK)/2) / float64(total)
	}
	return 1
}

type deadline struct {
	time float64
	note int
}

type Simulation struct {
	replay                              *Replay
	states                              []NoteState
	deadlines                           []deadline
	nextDeadline, nextAction, firstNote int
	sampleNote                          int
	held                                DrumAction
	lastPrimaryTime                     float64
	strongNote                          int
	strongAction                        DrumAction
	greatWindow, okWindow, missWindow   float64
	timingHits                          [50]TimingHit
	timingCount                         int
	judgements                          [50]Result
	meanOffset, offsetSquaredError      float64
	healthGain, healthLoss              float64
	onJudgement                         func(float64, Summary)
	onHUD                               func(float64, Summary, DrumAction)
	maxComboValue, comboValue           float64
	regularNotes, bonusScore            int
	scoreMultiplier                     float64
	summary                             Summary
}

// NewSimulation uses native Taiko hit windows and lazer judgement handling.
// The replay clock is evaluated in map milliseconds, independent of render FPS.
func NewSimulation(replay *Replay) (*Simulation, error) {
	if replay.Header.OsuVersion < 30000000 {
		return nil, fmt.Errorf("Taiko playback currently supports osu!lazer exports; stable replay inspection is available with -inspect-taiko")
	}
	od := replay.Map.Metadata.Diff.GetBaseOD()
	hp := replay.Map.Metadata.Diff.GetBaseHP()
	if replay.Mods.Easy {
		od, hp = od*0.5, hp*0.5
	}
	if replay.Mods.HardRock {
		od, hp = min(10, od*1.4), min(10, hp*1.4)
	}
	if math.IsNaN(od) {
		return nil, fmt.Errorf("Taiko beatmap has invalid overall difficulty")
	}
	s := &Simulation{
		replay: replay, states: make([]NoteState, len(replay.Map.Notes)),
		strongNote: -1, lastPrimaryTime: math.Inf(-1),
		greatWindow:     math.Floor(difficulty.DifficultyRate(od, 50, 35, 20)) - 0.5,
		okWindow:        math.Floor(difficulty.DifficultyRate(od, 120, 80, 50)) - 0.5,
		missWindow:      math.Floor(difficulty.DifficultyRate(od, 135, 95, 70)) - 0.5,
		scoreMultiplier: taikoScoreMultiplier(replay.Mods.Rate, replay.Mods.Easy, replay.Mods.HardRock),
	}
	for i, note := range replay.Map.Notes {
		end := note.EndTime
		state := &s.states[i]
		state.lastHitTime = math.Inf(-1)
		switch note.Kind {
		case beatmap.TaikoCentre, beatmap.TaikoRim:
			end = note.StartTime + s.okWindow
			s.regularNotes++
			s.maxComboValue += 300 * comboWeight(s.regularNotes)
		case beatmap.TaikoDrumroll:
			tickRate := 4.0
			if replay.Map.Metadata.Timings.TickRate == 3 {
				tickRate = 3
			}
			state.tickSpacing = replay.Map.Metadata.Timings.GetOriginalPointAt(note.StartTime).GetBaseBeatLength() / tickRate
			if state.tickSpacing > 0 {
				state.Required = max(1, int(math.Ceil((end-note.StartTime)/state.tickSpacing+0.5)))
			}
		case beatmap.TaikoSwell:
			hitsPerSecond := difficulty.DifficultyRate(od, 3, 5, 7.5) * 1.65
			state.Required = max(1, int((end-note.StartTime)/1000*hitsPerSecond))
		}
		s.deadlines = append(s.deadlines, deadline{end, i})
	}
	slices.SortStableFunc(s.deadlines, func(a, b deadline) int { return cmp.Compare(a.time, b.time) })
	s.healthGain = 1 / (3 * float64(max(1, s.regularNotes)) * difficulty.DifficultyRate(hp, 0.5, 0.75, 0.98))
	s.healthLoss = difficulty.DifficultyRate(hp, 0.0018, 0.0075, 0.012)
	if s.regularNotes == 0 {
		s.summary.Health = 1
	}
	return s, nil
}

func (s *Simulation) Summary() Summary {
	summary := s.summary
	points := float64(s.bonusScore)
	if s.regularNotes > 0 {
		judged := summary.Great + summary.OK + summary.Miss
		comboProgress := s.comboValue / s.maxComboValue
		accuracyProgress := float64(judged) / float64(s.regularNotes)
		points += 250000*comboProgress + 750000*math.Pow(summary.Accuracy(), 3.6)*accuracyProgress
	}
	summary.Score = int64(math.RoundToEven(points * s.scoreMultiplier))
	if s.timingCount > 0 {
		summary.UnstableRate = 10 * math.Sqrt(max(0, s.offsetSquaredError)/float64(s.timingCount))
	}
	return summary
}

func taikoScoreMultiplier(rate float64, easy, hardRock bool) float64 {
	mult := 1.0
	if easy {
		mult *= 0.5
	}
	if hardRock {
		mult *= 1.06
	}
	if rate > 0 && rate != 1 {
		value := math.Trunc(rate*10)/10 - 1
		if rate >= 1 {
			mult *= 1 + value/5
		} else {
			mult *= 0.6 + value
		}
	}
	return mult
}
func (s *Simulation) Note(index int) NoteState { return s.states[index] }
func (s *Simulation) TimingHits() []TimingHit {
	return s.timingHits[:min(s.timingCount, len(s.timingHits))]
}
func (s *Simulation) HitWindows() (great, ok float64) { return s.greatWindow, s.okWindow }

func (s *Simulation) LatestTimingHit() (TimingHit, bool) {
	if s.timingCount == 0 {
		return TimingHit{}, false
	}
	return s.timingHits[(s.timingCount-1)%len(s.timingHits)], true
}

func (s *Simulation) ObserveHUD(observer func(float64, Summary, DrumAction)) {
	s.onHUD = observer
}

func (s *Simulation) RecentJudgement(index int) Result {
	count := s.summary.Great + s.summary.OK + s.summary.Miss
	if index < 0 || index >= min(count, len(s.judgements)) {
		return Pending
	}
	return s.judgements[(count-1-index)%len(s.judgements)]
}

func comboWeight(combo int) float64 {
	return min(math.Log(400)/math.Log(4), max(0.5, math.Log(float64(combo))/math.Log(4)))
}

// AdvanceTo applies each input exactly once. The optional callback receives input
// transitions in replay order for drum feedback and audio playback.
func (s *Simulation) AdvanceTo(time float64, onInput func(ActionChange)) {
	for s.nextAction < len(s.replay.Actions) && s.replay.Actions[s.nextAction].Time <= time {
		s.ApplyAction(s.replay.Actions[s.nextAction], onInput)
		s.nextAction++
	}
	s.expireBefore(time)
}

// ApplyAction uses the same judgement, input order and sample selection for
// interactive play and recorded input. Callers provide monotonic map times.
func (s *Simulation) ApplyAction(change ActionChange, onInput func(ActionChange)) {
	s.expireBefore(change.Time)
	if onInput != nil && change.Pressed != 0 {
		onInput(change)
	}
	s.held &^= change.Released
	if s.held&s.strongAction == 0 {
		s.strongNote = -1
	}
	for key := range change.Presses {
		s.press(change.Time, key)
		s.held |= key
	}
	if s.onHUD != nil {
		s.onHUD(change.Time, s.Summary(), s.held)
	}
}

// SampleNote selects a nearby pending note for input sounds, retaining the
// preceding sample bank during gaps and before the first note.
func (s *Simulation) SampleNote(time float64) int {
	notes := s.replay.Map.Notes
	if s.firstNote == len(notes) {
		return len(notes) - 1
	}
	if notes[s.firstNote].StartTime-time <= s.missWindow*2 {
		s.sampleNote = s.firstNote
	}
	return s.sampleNote
}

func (s *Simulation) expireBefore(time float64) {
	for s.nextDeadline < len(s.deadlines) && s.deadlines[s.nextDeadline].time < time {
		due := s.deadlines[s.nextDeadline]
		if s.states[due.note].Result == Pending {
			result := Miss
			switch s.replay.Map.Notes[due.note].Kind {
			case beatmap.TaikoDrumroll:
				result = RollComplete
			case beatmap.TaikoSwell:
				result = SwellMiss
			}
			s.judge(due.note, due.time, result)
			if s.onHUD != nil {
				s.onHUD(due.time, s.Summary(), s.held)
			}
		}
		s.nextDeadline++
	}
	for s.firstNote < len(s.states) && s.states[s.firstNote].Result != Pending {
		s.firstNote++
	}
}

func isRim(key DrumAction) bool { return key&(LeftRim|RightRim) != 0 }

func (s *Simulation) press(time float64, key DrumAction) {
	if s.strongNote >= 0 && time-s.states[s.strongNote].Time <= 30 && isRim(key) == isRim(s.strongAction) {
		s.states[s.strongNote].Bonus = true
		s.summary.StrongBonus++
		s.bonusScore += 350
		s.strongNote = -1
		return
	}
	if time == s.lastPrimaryTime {
		return
	}
	for i := s.firstNote; i < len(s.states); i++ {
		note, state := s.replay.Map.Notes[i], &s.states[i]
		offset := time - note.StartTime
		if offset < -s.missWindow {
			return
		}
		if state.Result != Pending {
			continue
		}
		switch note.Kind {
		case beatmap.TaikoCentre, beatmap.TaikoRim:
			result := Miss
			if isRim(key) == (note.Kind == beatmap.TaikoRim) && math.Abs(offset) <= s.okWindow {
				result = OK
				if math.Abs(offset) <= s.greatWindow {
					result = Great
				}
			}
			s.judge(i, time, result)
			s.lastPrimaryTime = time
			if note.Strong && result != Miss {
				s.strongNote, s.strongAction = i, key
			}
			return
		case beatmap.TaikoDrumroll:
			if state.tickSpacing <= 0 || time == state.lastHitTime {
				continue
			}
			tick := max(state.nextTick, int(math.Floor(offset/state.tickSpacing+0.5)))
			if tick >= state.Required || math.Abs(offset-float64(tick)*state.tickSpacing) > state.tickSpacing/2 {
				continue
			}
			state.nextTick, state.lastHitTime = tick+1, time
			state.Hits++
			s.summary.RollHits++
			s.bonusScore += 10
			if note.Strong {
				s.summary.StrongBonus++
				s.bonusScore += 150
			}
			return
		case beatmap.TaikoSwell:
			if offset < 0 || time == state.lastHitTime || (state.lastAction != 0 && isRim(key) == isRim(state.lastAction)) {
				continue
			}
			state.lastAction, state.lastHitTime = key, time
			state.Hits++
			if state.Hits == state.Required {
				s.judge(i, time, SwellComplete)
			}
			return
		}
	}
}

func (s *Simulation) judge(index int, time float64, result Result) {
	s.states[index].Result, s.states[index].Time = result, time
	if result == RollComplete {
		if s.replay.Map.Notes[index].Strong {
			s.summary.StrongBonus++
			s.bonusScore += 350
		}
		return
	}
	s.summary.LastResult, s.summary.LastTime = result, time
	if result >= Great && result <= Miss {
		count := s.summary.Great + s.summary.OK + s.summary.Miss
		s.judgements[count%len(s.judgements)] = result
		if s.onJudgement != nil {
			defer func() { s.onJudgement(s.replay.Map.Notes[index].EndTime, s.summary) }()
		}
	}
	switch result {
	case SwellComplete:
		s.summary.SwellsCompleted++
		s.bonusScore += 50
		return
	case SwellMiss:
		s.summary.SwellsMissed++
		return
	case Great:
		s.summary.Great++
		s.summary.Health = min(1, s.summary.Health+3*s.healthGain)
	case OK:
		s.summary.OK++
		s.summary.Health = min(1, s.summary.Health+1.1*s.healthGain)
	case Miss:
		s.summary.Miss++
		s.summary.Health = max(0, s.summary.Health-s.healthLoss)
		s.summary.Combo = 0
		return
	}
	s.summary.Combo++
	s.summary.MaxCombo = max(s.summary.MaxCombo, s.summary.Combo)
	baseScore := 300
	if result == OK {
		baseScore = 150
	}
	s.comboValue += float64(baseScore) * comboWeight(s.summary.Combo)
	offset := time - s.replay.Map.Notes[index].StartTime
	s.timingHits[s.timingCount%len(s.timingHits)] = TimingHit{Time: time, Offset: offset, Note: index}
	s.timingCount++
	delta := offset - s.meanOffset
	s.meanOffset += delta / float64(s.timingCount)
	s.offsetSquaredError += delta * (offset - s.meanOffset)
}
