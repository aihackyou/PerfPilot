//go:build windows

package main

import (
	"bufio"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

var (
	logFile *os.File
	logPath string
)

// newCmd creates a command whose console window is never shown.
func newCmd(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	return cmd
}

// logSink, when set, receives every log line (used by the GUI).
var logSink func(string)

func logLine(format string, a ...any) {
	msg := fmt.Sprintf(format, a...)
	recordLine(msg)
	if logSink != nil {
		logSink(msg)
	}
	if logFile != nil {
		fmt.Fprintf(logFile, "%s %s\r\n", time.Now().Format("2006-01-02 15:04:05"), msg)
	}
}

func openLog() {
	dir := os.Getenv("ProgramData")
	if dir == "" {
		dir = os.TempDir()
	}
	dir = dir + `\PerfPilot`
	_ = os.MkdirAll(dir, 0o755)
	name := fmt.Sprintf(`%s\PerfPilot-%s.log`, dir, time.Now().Format("20060102-150405"))
	f, err := os.Create(name)
	if err == nil {
		logFile = f
		logPath = name
	}
}

// run executes a program and logs failures. Returns the error.
func run(quiet bool, name string, args ...string) error {
	cmd := newCmd(name, args...)
	out, err := cmd.CombinedOutput()
	if err != nil && !quiet {
		o := strings.TrimSpace(string(out))
		if len(o) > 200 {
			o = o[:200] + "..."
		}
		logLine("    [!] %s %s -> %v %s", name, strings.Join(args, " "), err, o)
	}
	return err
}

// ps runs a PowerShell script (passed base64-encoded to avoid quoting issues)
// and streams its output to the console and log.
func ps(script string) error {
	cmd := newCmd("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-EncodedCommand", encodePS(script))
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		logLine("    [!] could not start PowerShell: %v", err)
		return err
	}
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), " \r")
		if line == "" || strings.HasPrefix(line, "#< CLIXML") || strings.HasPrefix(line, "<Objs") {
			continue
		}
		logLine("    %s", line)
	}
	if err := cmd.Wait(); err != nil {
		logLine("    [!] PowerShell step ended with an error: %v", err)
		return err
	}
	return nil
}

func encodePS(script string) string {
	full := "$ProgressPreference='SilentlyContinue'\n$ErrorActionPreference='Continue'\n" + script
	u := utf16.Encode([]rune(full))
	b := make([]byte, len(u)*2)
	for i, c := range u {
		binary.LittleEndian.PutUint16(b[i*2:], c)
	}
	return base64.StdEncoding.EncodeToString(b)
}

// psList turns a Go slice into a PowerShell array literal.
func psList(items []string) string {
	q := make([]string, len(items))
	for i, s := range items {
		q[i] = "'" + strings.ReplaceAll(s, "'", "''") + "'"
	}
	return "@(" + strings.Join(q, ",") + ")"
}

// regSet writes a value; HKCU\ keys go to every target user when in all-users scope.
func regSet(key, name, typ, val, shown string) {
	keys := expandKey(key)
	ok := 0
	for _, k := range keys {
		if run(false, "reg.exe", "add", k, "/v", name, "/t", typ, "/d", val, "/f") == nil {
			ok++
		}
	}
	if ok == 0 {
		return
	}
	suffix := ""
	if len(keys) > 1 {
		suffix = fmt.Sprintf("  (%d/%d users)", ok, len(keys))
	}
	logLine("    [ok] %s\\%s = %s%s", key, name, shown, suffix)
}

func regDword(key, name string, v int) {
	regSet(key, name, "REG_DWORD", strconv.Itoa(v), strconv.Itoa(v))
}

func regSz(key, name, v string) { regSet(key, name, "REG_SZ", v, `"`+v+`"`) }

func regBin(key, name, hex string) { regSet(key, name, "REG_BINARY", hex, hex) }

func regDel(key, name string) {
	ok := 0
	for _, k := range expandKey(key) {
		if run(true, "reg.exe", "delete", k, "/v", name, "/f") == nil {
			ok++
		}
	}
	if ok > 0 {
		logLine("    [ok] removed %s\\%s", key, name)
	}
}

// svc sets a service start type: "disabled", "demand" (manual) or "auto".
func svc(name, start string) {
	if start == "disabled" && isEssentialService(name) {
		logLine("    [protected] %s is needed by Windows/networking and was not changed", name)
		return
	}
	if run(true, "sc.exe", "query", name) != nil {
		logLine("    [-] service %s not present, skipped", name)
		return
	}
	if run(false, "sc.exe", "config", name, "start=", start) == nil {
		logLine("    [ok] service %s -> %s", name, start)
	}
	if start == "disabled" {
		_ = run(true, "sc.exe", "stop", name)
	}
}

func schedTask(path string, enable bool) {
	flag := "/Disable"
	if enable {
		flag = "/Enable"
	}
	if run(true, "schtasks.exe", "/Change", "/TN", path, flag) == nil {
		logLine("    [ok] task %s %s", path, strings.TrimPrefix(strings.ToLower(flag), "/")+"d")
	} else {
		logLine("    [-] task %s not present, skipped", path)
	}
}

// ---- Elevation ----

func isAdmin() bool {
	shell32 := syscall.NewLazyDLL("shell32.dll")
	proc := shell32.NewProc("IsUserAnAdmin")
	r, _, _ := proc.Call()
	return r != 0
}

func relaunchAsAdmin() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	args := make([]string, 0, len(os.Args)-1)
	for _, a := range os.Args[1:] {
		args = append(args, syscall.EscapeArg(a))
	}
	verb, _ := syscall.UTF16PtrFromString("runas")
	file, _ := syscall.UTF16PtrFromString(exe)
	params, _ := syscall.UTF16PtrFromString(strings.Join(args, " "))
	shell32 := syscall.NewLazyDLL("shell32.dll")
	proc := shell32.NewProc("ShellExecuteW")
	r, _, _ := proc.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(file)),
		uintptr(unsafe.Pointer(params)), 0, 1 /* SW_SHOWNORMAL */)
	if r <= 32 {
		return fmt.Errorf("elevation was cancelled or failed (code %d)", r)
	}
	return nil
}

// windowsBuild returns the OS build number (e.g. 22631) or 0 if unknown.
func windowsBuild() int {
	out, err := newCmd("cmd.exe", "/c", "ver").Output()
	if err != nil {
		return 0
	}
	s := string(out)
	i := strings.Index(s, "10.0.")
	if i < 0 {
		return 0
	}
	rest := s[i+5:]
	end := strings.IndexAny(rest, ".]")
	if end < 0 {
		return 0
	}
	n, _ := strconv.Atoi(rest[:end])
	return n
}
