package taiko

import (
	"bufio"
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"time"
)

//go:embed performance.ps1
var performanceScript []byte

type Performance struct {
	Stars, MaxPP float64
	Points       []float64
}

type performanceJudgement struct {
	EndTime                float64
	Great, OK, Miss, Combo int
}

// LoadPerformance uses the installed lazer ruleset for difficulty and PP. A
// single prepass calculates all successive judgements for offline rendering.
func LoadPerformance(replay *Replay, install string) (Performance, error) {
	var result Performance
	if install == "" {
		return result, fmt.Errorf("osu!lazer installation is unavailable")
	}
	if _, err := os.Stat(filepath.Join(install, "osu.Game.Rulesets.Taiko.dll")); err != nil {
		return result, err
	}
	sim, err := NewSimulation(replay)
	if err != nil {
		return result, err
	}
	events := make([]performanceJudgement, 0, sim.regularNotes)
	sim.onJudgement = func(endTime float64, s Summary) {
		events = append(events, performanceJudgement{endTime, s.Great, s.OK, s.Miss, s.MaxCombo})
	}
	sim.AdvanceTo(math.Inf(1), nil)
	data, err := json.Marshal(events)
	if err != nil {
		return result, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	command, script, err := performanceCommand(ctx, replay, install)
	if err != nil {
		return result, err
	}
	defer os.Remove(script)
	command.Stdin = bytes.NewReader(data)
	raw, err := command.Output()
	if err != nil {
		return result, fmt.Errorf("lazer Taiko performance: %w", err)
	}
	if err = json.Unmarshal(raw, &result); err != nil {
		return result, fmt.Errorf("read lazer Taiko performance: %w", err)
	}
	if len(result.Points) != len(events)+1 {
		return Performance{}, fmt.Errorf("lazer returned %d performance samples for %d judgements", len(result.Points), len(events))
	}
	return result, nil
}

func performanceCommand(ctx context.Context, replay *Replay, install string, flags ...string) (*exec.Cmd, string, error) {
	path, err := filepath.Abs(replay.BeatmapPath)
	if err != nil {
		return nil, "", err
	}
	if install == "" {
		return nil, "", fmt.Errorf("osu!lazer installation is unavailable")
	}
	install, err = filepath.Abs(install)
	if err != nil {
		return nil, "", err
	}
	if _, err = os.Stat(filepath.Join(install, "osu.Game.Rulesets.Taiko.dll")); err != nil {
		return nil, "", err
	}
	mods, err := json.Marshal(replay.Mods.Official)
	if err != nil {
		return nil, "", err
	}
	file, err := os.CreateTemp("", "danser-taiko-*.ps1")
	if err != nil {
		return nil, "", err
	}
	_, writeErr := file.Write(performanceScript)
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		os.Remove(file.Name())
		if writeErr != nil {
			return nil, "", writeErr
		}
		return nil, "", closeErr
	}
	args := append([]string{"-NoProfile", "-NonInteractive", "-File", file.Name(), install, path}, flags...)
	command := exec.CommandContext(ctx, "pwsh", args...)
	command.Env = append(os.Environ(), "DANSER_TAIKO_PERFORMANCE_MODS="+string(mods))
	return command, file.Name(), nil
}

type livePerformanceSample struct {
	judgement performanceJudgement
	run       uint64
}

type livePerformanceValue struct {
	pp  float64
	run uint64
}

// LivePerformance keeps the calculator warm and coalesces input while it is
// busy, so the render and gameplay loop can always advance independently.
type LivePerformance struct {
	Info   Performance
	cancel context.CancelFunc
	input  chan livePerformanceSample
	run    atomic.Uint64
	latest atomic.Pointer[livePerformanceValue]
}

func StartLivePerformance(replay *Replay, install string) (*LivePerformance, error) {
	ctx, cancel := context.WithCancel(context.Background())
	command, script, err := performanceCommand(ctx, replay, install, "-Live")
	if err != nil {
		cancel()
		return nil, err
	}
	pipe, err := command.StdinPipe()
	if err != nil {
		cancel()
		os.Remove(script)
		return nil, err
	}
	output, err := command.StdoutPipe()
	if err != nil {
		cancel()
		pipe.Close()
		os.Remove(script)
		return nil, err
	}
	if err = command.Start(); err != nil {
		cancel()
		pipe.Close()
		output.Close()
		os.Remove(script)
		return nil, err
	}
	live := &LivePerformance{cancel: cancel, input: make(chan livePerformanceSample, 1)}
	ready := make(chan error, 1)
	go func() {
		defer os.Remove(script)
		defer command.Wait()
		defer pipe.Close()
		defer cancel()
		scanner := bufio.NewScanner(output)
		if !scanner.Scan() {
			ready <- fmt.Errorf("lazer Taiko live calculator failed to start")
			return
		}
		err := json.Unmarshal(scanner.Bytes(), &live.Info)
		ready <- err
		if err != nil {
			return
		}
		encoder := json.NewEncoder(pipe)
		for {
			select {
			case <-ctx.Done():
				return
			case event := <-live.input:
				if err := encoder.Encode(event.judgement); err != nil || !scanner.Scan() {
					return
				}
				var pp float64
				if json.Unmarshal(scanner.Bytes(), &pp) == nil {
					live.latest.Store(&livePerformanceValue{pp, event.run})
				}
			}
		}
	}()
	select {
	case err := <-ready:
		if err != nil {
			cancel()
			return nil, err
		}
		return live, nil
	case <-time.After(12 * time.Second):
		cancel()
		return nil, fmt.Errorf("timed out starting lazer Taiko live calculator")
	}
}

func (live *LivePerformance) Bind(sim *Simulation) {
	live.run.Add(1)
	sim.onJudgement = func(endTime float64, s Summary) {
		sample := livePerformanceSample{performanceJudgement{endTime, s.Great, s.OK, s.Miss, s.MaxCombo}, live.run.Load()}
		select {
		case <-live.input:
		default:
		}
		select {
		case live.input <- sample:
		default:
		}
	}
}

func (live *LivePerformance) Current() float64 {
	if value := live.latest.Load(); value != nil && value.run == live.run.Load() {
		return value.pp
	}
	return 0
}

func (live *LivePerformance) Close() { live.cancel() }
