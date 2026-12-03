//go:build windows

package main

import (
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	appName   = "PerfPilot"
	version   = "1.2.0"
	developer = "AI Hack You"
)

func itoa(i int) string { return strconv.Itoa(i) }

func secs(f float64) time.Duration { return time.Duration(f * float64(time.Second)) }

func createRestorePoint() {
	_ = ps(`
try {
  Enable-ComputerRestore -Drive "$env:SystemDrive\" -ErrorAction SilentlyContinue
  New-ItemProperty -Path 'HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion\SystemRestore' -Name SystemRestorePointCreationFrequency -PropertyType DWord -Value 0 -Force | Out-Null
  Checkpoint-Computer -Description 'Before PerfPilot' -RestorePointType MODIFY_SETTINGS -ErrorAction Stop
  "[ok] Restore point 'Before PerfPilot' created"
} catch { "[!] Could not create a restore point: $($_.Exception.Message)" }
`)
}

func recommended() []int {
	var r []int
	for i, t := range tweaks {
		if t.Recommended {
			r = append(r, i)
		}
	}
	return r
}

func scopeLabel() string {
	if allUsersScope {
		return "ALL users on this PC + new users"
	}
	return "current user only (" + os.Getenv("USERNAME") + ")"
}

func main() {
	unattended := false
	for _, a := range os.Args[1:] {
		switch strings.ToLower(a) {
		case "--all-users", "/allusers":
			allUsersScope = true
		case "--recommended", "/recommended":
			unattended = true
		case "--help", "-h", "/?":
			msgBox(0, "PerfPilot.exe\n    open the app\n\n"+
				"PerfPilot.exe --recommended [--all-users]\n    apply all recommended tweaks silently (restore point first);\n    the log is written to C:\\ProgramData\\PerfPilot",
				appName+" "+version, mbOK|mbIconInfo)
			return
		}
	}

	if !isAdmin() {
		if err := relaunchAsAdmin(); err != nil {
			msgBox(0, appName+" needs administrator rights to change system settings.\n\n"+err.Error(), appName, mbOK|mbIconWarning)
		}
		return
	}

	openLog()
	if logFile != nil {
		defer logFile.Close()
	}

	if unattended {
		runSteps("Applying recommended tweaks (unattended)", buildSteps(recommended(), false, true))
		return
	}
	runGUI()
}
