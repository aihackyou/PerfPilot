//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// UserHive is one user's registry hive that HKCU\ writes are redirected to.
type UserHive struct {
	Name    string // display name (profile folder name or "Default (new users)")
	Root    string // e.g. HKU\S-1-5-21-...  or HKU\W11T_3
	Profile string // profile folder, empty for the default profile
	mounted bool   // true if we loaded it with "reg load" and must unload it
}

var (
	allUsersScope bool       // true = apply per-user settings to every profile + default profile
	userRoots     []UserHive // active targets while a tweak runs (empty = plain HKCU)
)

// psOut runs a PowerShell script and returns its output.
func psOut(script string) (string, error) {
	cmd := newCmd("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-EncodedCommand", encodePS(script))
	out, err := cmd.Output()
	return string(out), err
}

// mountUserHives finds every real user profile (local, domain and Microsoft/Entra
// accounts) plus the Default profile. Hives of signed-in users are already loaded
// under HKU\<SID>; the rest are loaded temporarily.
func mountUserHives() {
	userRoots = nil
	if !allUsersScope {
		return
	}
	out, err := psOut(`
$pl = 'HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion\ProfileList'
Get-ChildItem $pl | ForEach-Object {
  $sid = $_.PSChildName
  if ($sid -match '^S-1-(5-21|12-1)-[0-9-]+$') {
    $p = (Get-ItemProperty $_.PSPath -ErrorAction SilentlyContinue).ProfileImagePath
    if ($p) { "$sid|$p|$(Test-Path "Registry::HKEY_USERS\$sid")" }
  }
}
"DEFAULT|$((Get-ItemProperty $pl).Default)|False"
`)
	if err != nil {
		logLine("    [!] could not list user profiles: %v - falling back to current user", err)
		return
	}
	logLine("    Target profiles:")
	n := 0
	for _, line := range strings.Split(out, "\n") {
		parts := strings.Split(strings.TrimSpace(line), "|")
		if len(parts) != 3 || parts[1] == "" {
			continue
		}
		sid, path, loaded := parts[0], parts[1], parts[2] == "True"
		h := UserHive{Name: filepath.Base(path), Profile: path}
		if sid == "DEFAULT" {
			h.Name, h.Profile = "Default (new users)", ""
		}
		if loaded {
			h.Root = `HKU\` + sid
		} else {
			dat := filepath.Join(path, "NTUSER.DAT")
			if _, err := os.Stat(dat); err != nil {
				continue
			}
			n++
			h.Root = fmt.Sprintf(`HKU\W11T_%d`, n)
			if run(true, "reg.exe", "load", h.Root, dat) != nil {
				logLine("      [-] %s: hive is locked, skipped", h.Name)
				continue
			}
			h.mounted = true
		}
		state := "signed in"
		if h.mounted {
			state = "offline"
		}
		logLine("      - %s (%s)", h.Name, state)
		userRoots = append(userRoots, h)
	}
	if len(userRoots) == 0 {
		logLine("    [!] no profiles found - falling back to current user")
	}
}

func unmountUserHives() {
	for _, h := range userRoots {
		if !h.mounted {
			continue
		}
		ok := false
		for i := 0; i < 5 && !ok; i++ {
			ok = run(true, "reg.exe", "unload", h.Root) == nil
			if !ok {
				time.Sleep(time.Second)
			}
		}
		if !ok {
			logLine("    [!] could not unload %s (%s); it will be released at reboot", h.Root, h.Name)
		}
	}
	userRoots = nil
}

// expandKey turns an HKCU\ key into one key per target user hive.
func expandKey(key string) []string {
	if len(userRoots) == 0 || !strings.HasPrefix(strings.ToUpper(key), `HKCU\`) {
		return []string{key}
	}
	rest := key[len(`HKCU\`):]
	out := make([]string, len(userRoots))
	for i, h := range userRoots {
		out[i] = h.Root + `\` + rest
	}
	return out
}

// profileTempDirs returns the temp folders to clean for the active scope.
func profileTempDirs() []string {
	if len(userRoots) == 0 {
		return []string{os.Getenv("TEMP")}
	}
	var dirs []string
	for _, h := range userRoots {
		if h.Profile != "" {
			dirs = append(dirs, filepath.Join(h.Profile, `AppData\Local\Temp`))
		}
	}
	return dirs
}

// usersWithOneDriveFolders lists target users whose Desktop/Documents/Pictures
// are redirected into OneDrive (blocking OneDrive would cut them off from files).
func usersWithOneDriveFolders() []string {
	var found []string
	for _, h := range userRoots {
		out, _ := newCmd("reg.exe", "query",
			h.Root+`\Software\Microsoft\Windows\CurrentVersion\Explorer\User Shell Folders`).CombinedOutput()
		if strings.Contains(strings.ToLower(string(out)), "onedrive") {
			found = append(found, h.Name)
		}
	}
	return found
}
