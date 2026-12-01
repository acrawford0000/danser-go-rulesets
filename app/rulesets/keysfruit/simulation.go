package keysfruit

import (
	"cmp"
	"fmt"
	"math"
	"math/bits"
	"slices"
	"sort"

	"github.com/wieku/rplpa"
)

type Frame struct {
	Time, X float64
	Keys    uint16
}

func decodeFrames(header *rplpa.Replay, keys int) ([]Frame, error) {
	if header == nil {
		return nil, nil
	}
	var frames []Frame
	var time float64
	for i, raw := range header.ReplayData {
		if raw == nil {
			return nil, fmt.Errorf("missing replay frame %d", i)
		}
		if raw.Time == -12345 {
			continue
		}
		time += raw.Time
		if math.IsNaN(time) || math.IsInf(time, 0) || math.IsNaN(raw.MouseX) || math.IsInf(raw.MouseX, 0) {
			return nil, fmt.Errorf("invalid replay frame %d", i)
		}
		if len(frames) > 0 && time < frames[len(frames)-1].Time {
			continue
		}
		frame := Frame{Time: time, X: min(512, max(0, raw.MouseX))}
		if keys > 0 {
			if raw.MouseX >= 0 && raw.MouseX < float64(uint16(1)<<keys) && raw.MouseX == math.Trunc(raw.MouseX) {
				frame.Keys = uint16(raw.MouseX)
			} else if len(frames) >= 2 {
				return nil, fmt.Errorf("invalid Mania key mask in replay frame %d", i)
			}
		} else if raw.KeyPressed != nil && raw.KeyPressed.LeftClick && !raw.KeyPressed.RightClick && !raw.KeyPressed.Key1 && !raw.KeyPressed.Key2 && !raw.KeyPressed.Smoke {
			frame.Keys = 4
		}
		frames = append(frames, frame)
	}
	if len(frames) < 2 {
		return nil, fmt.Errorf("replay is missing input data")
	}
	return frames, nil
}

type Result uint8

const (
	Pending Result = iota
	Perfect
	Great
	Good
	OK
	Meh
	Miss
)

func (r Result) String() string {
	return [...]string{"", "Perfect", "Great", "Good", "OK", "Meh", "Miss"}[r]
}

type ObjectState struct {
	Head, Tail      Result
	Holding, Broken bool
}

type Score struct {
	Counts                              [7]int
	CatchHits, CatchMisses              [5]int
	Combo, MaxCombo, Bonus, ComboBreaks int
	Last                                Result
	LastTime                            float64
	earned, possible                    float64
}

func (s Score) Accuracy() float64 {
	if s.possible == 0 {
		return 1
	}
	return s.earned / s.possible
}

type maniaDeadline struct {
	time  float64
	index int
	tail  bool
}

type Simulation struct {
	Session                            *Session
	States                             []ObjectState
	Score                              Score
	Keys                               uint16
	X                                  float64
	OnHit                              func(int, bool)
	windows                            [6]float64
	lanes                              [][]int
	laneNext                           []int
	active                             []int
	deadlines                          []maniaDeadline
	nextDeadline, nextFrame, nextFruit int
	time                               float64
	hyperTarget                        int
	hyperSpeed                         float64
}

func NewSimulation(session *Session, start float64) *Simulation {
	c := session.Chart
	s := &Simulation{Session: session, States: make([]ObjectState, len(c.Objects)), X: 256, time: min(0, start), hyperTarget: -1}
	if c.Keys == 0 {
		return s
	}
	s.windows = maniaWindows(c.Metadata.Diff.GetBaseOD(), session.Mods)
	s.lanes = make([][]int, c.Keys)
	s.laneNext = make([]int, c.Keys)
	s.active = make([]int, c.Keys)
	for lane := range s.active {
		s.active[lane] = -1
	}
	for i, obj := range c.Objects {
		s.lanes[obj.Lane] = append(s.lanes[obj.Lane], i)
		s.deadlines = append(s.deadlines, maniaDeadline{time: obj.Time + s.windows[4], index: i})
		if obj.End > obj.Time {
			s.deadlines = append(s.deadlines, maniaDeadline{time: obj.End + s.windows[4]*1.5, index: i, tail: true})
		}
	}
	slices.SortStableFunc(s.deadlines, func(a, b maniaDeadline) int { return cmp.Compare(a.time, b.time) })
	return s
}

func (s *Simulation) Advance(to float64) {
	if to < s.time {
		return
	}
	if s.Session.Chart.Keys > 0 {
		for s.nextFrame < len(s.Session.Frames) && s.Session.Frames[s.nextFrame].Time <= to {
			f := s.Session.Frames[s.nextFrame]
			s.maniaKeys(f.Time, f.Keys)
			s.nextFrame++
		}
		s.expireMania(to)
	} else {
		for s.nextFruit < len(s.States) && s.Session.Chart.Objects[s.nextFruit].Time <= to {
			i := s.nextFruit
			obj := s.Session.Chart.Objects[i]
			s.moveCatcher(max(s.time, obj.Time))
			s.catchObject(i, obj)
			s.nextFruit++
		}
		s.moveCatcher(to)
	}
	s.time = to
}

func (s *Simulation) SetKeys(time float64, keys uint16) {
	time = max(s.time, time)
	if s.Session.Chart.Keys > 0 {
		s.maniaKeys(time, keys)
	} else {
		s.Advance(time)
		s.Keys = keys
	}
	s.time = time
}

func (s *Simulation) maniaKeys(time float64, keys uint16) {
	s.expireMania(time)
	for released := s.Keys &^ keys; released != 0; released &= released - 1 {
		lane := bits.TrailingZeros16(released)
		i := s.active[lane]
		if i < 0 {
			continue
		}
		obj, state := s.Session.Chart.Objects[i], &s.States[i]
		state.Holding = false
		result := s.maniaResult((time - obj.End) / 1.5)
		if result == Pending {
			if !state.Broken {
				s.Score.ComboBreaks++
				s.Score.Combo = 0
			}
			state.Broken = true
			continue
		}
		if state.Broken || state.Head == Miss {
			result = max(result, Meh)
		}
		s.maniaTail(i, result, time)
	}
	for pressed := keys &^ s.Keys; pressed != 0; pressed &= pressed - 1 {
		lane := bits.TrailingZeros16(pressed)
		queue := s.lanes[lane]
		for s.laneNext[lane]+1 < len(queue) && s.Session.Chart.Objects[queue[s.laneNext[lane]+1]].Time <= time {
			i := queue[s.laneNext[lane]]
			if s.States[i].Head == Pending {
				s.States[i].Head = Miss
				s.judge(i, Miss, time, false)
			}
			s.laneNext[lane]++
		}
		for s.laneNext[lane] < len(queue) && s.States[queue[s.laneNext[lane]]].Head != Pending {
			s.laneNext[lane]++
		}
		if s.laneNext[lane] < len(queue) {
			i := queue[s.laneNext[lane]]
			obj, state := s.Session.Chart.Objects[i], &s.States[i]
			if result := s.maniaResult(time - obj.Time); result != Pending {
				state.Head = result
				s.judge(i, result, time, false)
				if obj.End > obj.Time {
					s.active[lane] = i
					state.Holding = true
				}
				continue
			}
		}
		if i := s.active[lane]; i >= 0 && time <= s.Session.Chart.Objects[i].End+s.windows[5] {
			s.States[i].Holding = true
		}
	}
	s.Keys = keys
}

func (s *Simulation) maniaResult(offset float64) Result {
	for i, window := range s.windows {
		if math.Abs(offset) <= window {
			return Perfect + Result(i)
		}
	}
	return Pending
}

func (s *Simulation) maniaTail(i int, result Result, time float64) {
	state := &s.States[i]
	state.Tail = result
	state.Holding = false
	lane := s.Session.Chart.Objects[i].Lane
	if s.active[lane] == i {
		s.active[lane] = -1
	}
	s.judge(i, result, time, true)
}

func (s *Simulation) expireMania(time float64) {
	for s.nextDeadline < len(s.deadlines) && s.deadlines[s.nextDeadline].time < time {
		d := s.deadlines[s.nextDeadline]
		s.nextDeadline++
		state := &s.States[d.index]
		if d.tail {
			if state.Tail == Pending {
				s.maniaTail(d.index, Miss, d.time)
			}
		} else if state.Head == Pending {
			state.Head = Miss
			obj := s.Session.Chart.Objects[d.index]
			if obj.End > obj.Time && s.active[obj.Lane] < 0 {
				s.active[obj.Lane] = d.index
			}
			s.judge(d.index, Miss, d.time, false)
		}
	}
}

func (s *Simulation) catchObject(index int, obj Object) {
	hit := math.Abs(s.X-obj.X) <= s.Session.Chart.CatchWidth/2
	s.States[index].Head = Miss
	if hit {
		s.States[index].Head = Great
		s.Score.CatchHits[obj.Kind]++
	} else {
		s.Score.CatchMisses[obj.Kind]++
	}
	if obj.Kind == Banana {
		if hit {
			s.Score.Bonus++
			s.emit(index, false)
		}
		return
	}
	if obj.Kind == TinyDroplet {
		s.Score.possible++
		s.Score.Counts[s.States[index].Head]++
		if hit {
			s.Score.earned++
		}
		return
	}
	if hit {
		s.Score.earned++
	}
	s.Score.possible++
	s.count(index, s.States[index].Head, obj.Time, false)
	s.hyperTarget = -1
	if hit && obj.HyperTarget >= 0 {
		target := s.Session.Chart.Objects[obj.HyperTarget]
		s.hyperTarget = obj.HyperTarget
		s.hyperSpeed = math.Abs(target.X-s.X) / max(1, target.Time-obj.Time-1000.0/60)
	}
}

func (s *Simulation) moveCatcher(to float64) {
	if frames := s.Session.Frames; len(frames) > 0 {
		s.X, s.Keys = catchReplayAt(frames, to)
	} else {
		speed := 0.5
		if s.Keys&4 != 0 {
			speed = 1
		}
		direction := float64(int(s.Keys>>1&1) - int(s.Keys&1))
		if s.hyperTarget >= 0 {
			speed *= max(1, s.hyperSpeed)
			target := s.Session.Chart.Objects[s.hyperTarget].X
			movement := direction * speed * (to - s.time)
			if (target-s.X)*movement > 0 && math.Abs(movement) > math.Abs(target-s.X) {
				movement = target - s.X
				s.hyperTarget = -1
			}
			s.X += movement
		} else {
			s.X += direction * speed * (to - s.time)
		}
		s.X = min(512, max(0, s.X))
	}
	s.time = to
}

func catchReplayAt(frames []Frame, time float64) (float64, uint16) {
	i := sort.Search(len(frames), func(i int) bool { return frames[i].Time > time })
	if i == 0 {
		return frames[0].X, frames[0].Keys
	}
	before := frames[i-1]
	if i == len(frames) {
		return before.X, before.Keys
	}
	after := frames[i]
	p := (time - before.Time) / (after.Time - before.Time)
	return before.X + p*(after.X-before.X), before.Keys
}

func (s *Simulation) judge(i int, result Result, time float64, tail bool) {
	weight := [7]float64{0, 305, 300, 200, 100, 50, 0}
	s.Score.earned += weight[result]
	s.Score.possible += 305
	s.count(i, result, time, tail)
}

func (s *Simulation) count(i int, result Result, time float64, tail bool) {
	s.Score.Counts[result]++
	s.Score.Last, s.Score.LastTime = result, time
	if result == Miss {
		s.Score.Combo = 0
		return
	}
	s.Score.Combo++
	s.Score.MaxCombo = max(s.Score.MaxCombo, s.Score.Combo)
	s.emit(i, tail)
}

func (s *Simulation) emit(i int, tail bool) {
	if s.OnHit != nil {
		s.OnHit(i, tail)
	}
}
