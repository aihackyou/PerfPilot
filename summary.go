//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// stepResult collects the outcome of one step from the log lines it produces.
type stepResult struct {
	Name     string
	Infra    bool // restore point, network check, profile loading
	OK       int
	Errors   []string
	Skipped  []string
	Duration time.Duration
}

const (
	stOK      = "OK"
	stPartial = "COMPLETED WITH ERRORS"
	stFailed  = "FAILED"
	stSkipped = "NOT APPLIED"
	stNoop    = "ALREADY DONE"
)

func (r *stepResult) Status() string {
	switch {
	case len(r.Errors) > 0 && r.OK > 0:
		return stPartial
	case len(r.Errors) > 0:
		return stFailed
	case r.OK == 0 && len(r.Skipped) > 0:
		return stSkipped
	case r.OK == 0:
		return stNoop
	}
	return stOK
}

var (
	resMu         sync.Mutex
	curResult     *stepResult
	jobResults    []*stepResult
	jobNotChosen  []string // tweaks the user did not tick (apply/undo jobs)
	jobTitle      string
	lastSummary   string
	lastSummaryAt string // file path
)

// recordLine classifies a log line for the step that is running.
func recordLine(msg string) {
	resMu.Lock()
	defer resMu.Unlock()
	if curResult == nil {
		return
	}
	t := strings.TrimSpace(msg)
	clean := func(prefix string) string {
		c := strings.TrimSpace(strings.TrimPrefix(t, prefix))
		return strings.TrimSuffix(strings.TrimSuffix(c, ", skipped"), " skipped")
	}
	switch {
	case strings.HasPrefix(t, "[ok]"):
		curResult.OK++
	case strings.HasPrefix(t, "[fix]"):
		curResult.OK++
	case strings.HasPrefix(t, "[!]"):
		curResult.Errors = append(curResult.Errors, clean("[!]"))
	case strings.HasPrefix(t, "[-]"):
		curResult.Skipped = append(curResult.Skipped, clean("[-]"))
	case strings.HasPrefix(t, "[protected]"):
		curResult.Skipped = append(curResult.Skipped, clean("[protected]"))
	}
}

func beginResult(name string, infra bool) {
	resMu.Lock()
	curResult = &stepResult{Name: name, Infra: infra}
	jobResults = append(jobResults, curResult)
	resMu.Unlock()
}

func endResult(d time.Duration) {
	resMu.Lock()
	if curResult != nil {
		curResult.Duration = d
	}
	curResult = nil
	resMu.Unlock()
}

func resetResults(title string) {
	resMu.Lock()
	jobResults, curResult, jobTitle = nil, nil, title
	resMu.Unlock()
}

// headline returns a one-line count of outcomes for the summary window.
func headline() string {
	resMu.Lock()
	defer resMu.Unlock()
	c := map[string]int{}
	for _, r := range jobResults {
		if !r.Infra {
			c[r.Status()]++
		}
	}
	parts := []string{fmt.Sprintf("%d OK", c[stOK]+c[stNoop])}
	if n := c[stPartial] + c[stFailed]; n > 0 {
		parts = append(parts, fmt.Sprintf("%d with errors", n))
	}
	if c[stSkipped] > 0 {
		parts = append(parts, fmt.Sprintf("%d not applied", c[stSkipped]))
	}
	if len(jobNotChosen) > 0 {
		parts = append(parts, fmt.Sprintf("%d not selected", len(jobNotChosen)))
	}
	return strings.Join(parts, "   \u2022   ")
}

// buildSummary renders the final report.
func buildSummary(total time.Duration) string {
	resMu.Lock()
	defer resMu.Unlock()
	var b strings.Builder
	line := strings.Repeat("=", 64)
	fmt.Fprintf(&b, "%s %s - SUMMARY OF CHANGES\r\n%s\r\n", appName, version, line)
	fmt.Fprintf(&b, "Task:     %s\r\n", jobTitle)
	fmt.Fprintf(&b, "Date:     %s\r\n", time.Now().Format("2006-01-02 15:04"))
	fmt.Fprintf(&b, "Scope:    %s\r\n", scopeLabel())
	fmt.Fprintf(&b, "Duration: %s\r\n", fmtDur(total))

	groups := map[string][]*stepResult{}
	counts := map[string]int{}
	for _, r := range jobResults {
		st := r.Status()
		groups[st] = append(groups[st], r)
		if !r.Infra {
			counts[st]++
		}
	}
	fmt.Fprintf(&b, "Result:   %d OK, %d already done, %d with errors, %d failed, %d not applied",
		counts[stOK], counts[stNoop], counts[stPartial], counts[stFailed], counts[stSkipped])
	if len(jobNotChosen) > 0 {
		fmt.Fprintf(&b, ", %d not selected", len(jobNotChosen))
	}
	b.WriteString("\r\n" + line + "\r\n")

	section := func(title, status, tag string) {
		list := groups[status]
		if len(list) == 0 {
			return
		}
		fmt.Fprintf(&b, "\r\n%s\r\n", title)
		for _, r := range list {
			detail := fmt.Sprintf("%d change(s)", r.OK)
			if len(r.Errors) > 0 {
				detail += fmt.Sprintf(", %d error(s)", len(r.Errors))
			}
			if len(r.Skipped) > 0 {
				detail += fmt.Sprintf(", %d skipped", len(r.Skipped))
			}
			if status == stNoop {
				detail = "nothing needed changing"
			}
			if r.Infra && len(r.Errors) == 0 {
				detail = "passed"
			}
			name := r.Name
			if r.Infra {
				name += "  (safety step)"
			}
			fmt.Fprintf(&b, "  %-10s %s\r\n             %s, %s\r\n", tag, name, detail, fmtDur(r.Duration))
			for i, e := range r.Errors {
				if i == 12 {
					fmt.Fprintf(&b, "               ... %d more error(s) in the log\r\n", len(r.Errors)-12)
					break
				}
				fmt.Fprintf(&b, "               ERROR:   %s\r\n", e)
			}
			for i, sk := range r.Skipped {
				if i == 12 {
					fmt.Fprintf(&b, "               ... %d more skipped item(s) in the log\r\n", len(r.Skipped)-12)
					break
				}
				fmt.Fprintf(&b, "               skipped: %s\r\n", sk)
			}
		}
	}
	section("APPLIED SUCCESSFULLY", stOK, "[OK]")
	section("ALREADY DONE (no change needed)", stNoop, "[DONE]")
	section("COMPLETED WITH ERRORS", stPartial, "[ERROR]")
	section("FAILED", stFailed, "[FAILED]")
	section("NOT APPLIED", stSkipped, "[SKIPPED]")

	if len(jobNotChosen) > 0 {
		b.WriteString("\r\nNOT SELECTED (left unchanged)\r\n")
		for _, n := range jobNotChosen {
			fmt.Fprintf(&b, "  [ - ]      %s\r\n", n)
		}
	}
	if counts[stPartial]+counts[stFailed] > 0 {
		b.WriteString("\r\nSome changes reported errors. The details are in the log; the rest of the\r\nchanges were still applied. You can re-run or Undo any tweak at any time.\r\n")
	}
	b.WriteString("\r\nRestart the PC to finish applying all changes.\r\n")
	if logPath != "" {
		fmt.Fprintf(&b, "Full log: %s\r\n", logPath)
	}
	return b.String()
}

// saveSummary writes the report next to the log and remembers it for the GUI.
func saveSummary(text string) {
	lastSummary = text
	dir := filepath.Join(os.Getenv("ProgramData"), "PerfPilot")
	_ = os.MkdirAll(dir, 0o755)
	p := filepath.Join(dir, "PerfPilot-summary-"+time.Now().Format("20060102-150405")+".txt")
	if os.WriteFile(p, []byte("\xEF\xBB\xBF"+text), 0o644) == nil {
		lastSummaryAt = p
		lastSummary += "Summary file: " + p + "\r\n"
	}
}
