//go:build windows

package main

import (
	"fmt"
	"sync"
	"time"
)

type step struct {
	Name  string
	Est   float64 // seconds
	Fn    func()
	Infra bool // safety/infrastructure step (restore point, network check...)
}

// progress is shared between the worker goroutine and the UI timer.
type progress struct {
	mu         sync.Mutex
	running    bool
	steps      []step
	cur        int
	start      time.Time
	stepStart  time.Time
	doneEst    float64 // estimated seconds of completed steps
	doneActual float64 // real seconds of completed steps
	finished   time.Duration
}

var prog progress

type progressView struct {
	Running   bool
	StepText  string
	Fraction  float64 // 0..1
	Elapsed   time.Duration
	Remaining time.Duration
	Overrun   bool // current step is taking longer than expected
}

func totalEst(steps []step) float64 {
	t := 0.0
	for _, s := range steps {
		t += s.Est
	}
	return t
}

// snapshot computes progress and time remaining. The remaining time is the
// estimate for what is left, corrected by how fast the finished steps actually
// ran compared to their estimates on this PC.
func (p *progress) snapshot() progressView {
	p.mu.Lock()
	defer p.mu.Unlock()
	v := progressView{Running: p.running}
	n := len(p.steps)
	if n == 0 {
		return v
	}
	if !p.running {
		v.Fraction, v.Elapsed = 1, p.finished
		return v
	}
	now := time.Now()
	v.Elapsed = now.Sub(p.start)
	total := totalEst(p.steps)
	ratio := 1.0
	if p.doneEst > 5 {
		ratio = p.doneActual / p.doneEst
		ratio = max(0.3, min(ratio, 3))
	}
	cur := p.steps[p.cur]
	inStep := now.Sub(p.stepStart).Seconds()
	expected := cur.Est * ratio
	part := inStep / expected
	if part > 0.95 {
		part = 0.95
		v.Overrun = true
	}
	v.Fraction = (p.doneEst + part*cur.Est) / total
	rest := total - p.doneEst - cur.Est
	remCur := expected - inStep
	if remCur < 2 {
		remCur = 2
	}
	v.Remaining = time.Duration((remCur + rest*ratio) * float64(time.Second))
	v.StepText = fmt.Sprintf("Step %d of %d: %s", p.cur+1, n, cur.Name)
	return v
}

// buildSteps turns the user's selection into an ordered list of steps.
func buildSteps(idx []int, undo, restorePoint bool) []step {
	var s []step
	if restorePoint && !undo {
		s = append(s, step{"Creating System Restore point", 45, createRestorePoint, true})
	}
	if allUsersScope {
		s = append(s, step{"Loading user profiles", 5, mountUserHives, true})
	}
	s = append(s, step{"Checking network (before changes)", 4, netSnapshot, true})
	for _, i := range idx {
		t := tweaks[i]
		if undo {
			if t.Undo == nil {
				note := t.UndoNote
				s = append(s, step{"Undo: " + t.Name, 0.5, func() {
					if note == "" {
						note = "this change cannot be undone automatically"
					}
					logLine("    [-] %s", note)
				}, false})
				continue
			}
			undoFn, note := t.Undo, t.UndoNote
			est := t.Est / 2
			if est < 2 {
				est = 2
			}
			s = append(s, step{"Undo: " + t.Name, est, func() {
				undoFn()
				if note != "" {
					logLine("    note: %s", note)
				}
			}, false})
		} else {
			s = append(s, step{t.Name, t.Est, t.Apply, false})
		}
	}
	s = append(s, step{"Verifying network and Windows services", 10, netVerify, true})
	if allUsersScope {
		s = append(s, step{"Saving user profiles", 3, unmountUserHives, true})
	}
	return s
}

// runSteps executes the steps, updating shared progress. Blocking.
func runSteps(title string, steps []step) time.Duration {
	prog.mu.Lock()
	prog.running, prog.steps, prog.cur = true, steps, 0
	prog.start = time.Now()
	prog.doneEst, prog.doneActual = 0, 0
	prog.mu.Unlock()

	resetResults(title)
	logLine("==== %s - scope: %s ====", title, scopeLabel())
	for i, st := range steps {
		prog.mu.Lock()
		prog.cur, prog.stepStart = i, time.Now()
		prog.mu.Unlock()

		logLine("")
		logLine(">> [%d/%d] %s", i+1, len(steps), st.Name)
		beginResult(st.Name, st.Infra)
		func() {
			defer func() {
				if r := recover(); r != nil {
					logLine("    [!] step failed: %v", r)
				}
			}()
			st.Fn()
		}()

		prog.mu.Lock()
		took := time.Since(prog.stepStart)
		prog.doneEst += st.Est
		prog.doneActual += took.Seconds()
		prog.mu.Unlock()
		endResult(took)
	}

	prog.mu.Lock()
	prog.running = false
	prog.finished = time.Since(prog.start)
	d := prog.finished
	prog.mu.Unlock()
	logLine("")
	logLine("==== Finished in %s. Restart the PC to apply all changes. ====", fmtDur(d))
	summary := buildSummary(d)
	saveSummary(summary)
	if logFile != nil {
		fmt.Fprintf(logFile, "\r\n%s", lastSummary)
	}
	return d
}

func fmtDur(d time.Duration) string {
	s := int(d.Seconds() + 0.5)
	if s < 60 {
		return fmt.Sprintf("%d s", s)
	}
	return fmt.Sprintf("%d min %02d s", s/60, s%60)
}

func fmtRemaining(d time.Duration) string {
	s := int(d.Seconds() + 0.5)
	switch {
	case s < 10:
		return "a few seconds"
	case s < 60:
		return fmt.Sprintf("about %d s", (s+4)/5*5)
	default:
		s = (s + 9) / 10 * 10
		if s%60 == 0 {
			return fmt.Sprintf("about %d min", s/60)
		}
		return fmt.Sprintf("about %d min %02d s", s/60, s%60)
	}
}

func fmtClock(d time.Duration) string {
	s := int(d.Seconds())
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
