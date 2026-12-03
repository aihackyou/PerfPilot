<div align="center">

<img src="docs/images/logo.jpg" alt="PerfPilot logo" width="260">

# PerfPilot

**A safe, transparent Windows 11 performance tuner.**<br>
Remove preinstalled bloat, switch off telemetry and ads, and speed up the desktop, with a restore point, a network safeguard, one-click undo and a full report of every change.

[![Latest release](https://img.shields.io/github/v/release/aihackyou/PerfPilot?label=download&color=0a7cff)](https://github.com/aihackyou/PerfPilot/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/aihackyou/PerfPilot/total?color=2ea44f)](https://github.com/aihackyou/PerfPilot/releases)
[![Build](https://img.shields.io/github/actions/workflow/status/aihackyou/PerfPilot/build.yml?branch=main)](https://github.com/aihackyou/PerfPilot/actions/workflows/build.yml)
![Windows 11](https://img.shields.io/badge/Windows-11-0078D6?logo=windows11&logoColor=white)
![x64 | ARM64](https://img.shields.io/badge/arch-x64%20%7C%20ARM64-555)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

**[Download](https://github.com/aihackyou/PerfPilot/releases/latest)** · [Features](#features) · [What it changes](#what-it-changes) · [Safety](#safety-first) · [FAQ](#faq) · [Build](#build-from-source)

</div>

---

<p align="center">
  <img src="docs/images/main-window.png" alt="PerfPilot main window" width="720">
</p>

## Features

- **One window, clear choices.** Every tweak has a checkbox and a plain-language description. Recommended tweaks are pre-selected; tweaks with side effects are marked **(!)** and show a warning.
- **Live progress.** Current step, progress bar, elapsed time and an estimated time remaining that adjusts to your PC's speed.
- **Summary report.** When a run finishes, PerfPilot lists every change as *OK*, *already done*, *error*, *not applied* (with the reason) or *not selected*, and saves the report to a file.
- **Current user or all users.** Apply per-user settings just to you, or to every account on the PC (signed-out users included) and to new accounts created later.
- **Undo.** Revert any tweak from the same window. A System Restore point is created first by default.
- **Network safeguard.** Network services, adapters and connectivity are checked before and after every run, and anything that changed is put back automatically. A **Repair network** button is built in.
- **Resizable window.** Fits small laptop screens (with scrolling) and can be maximized on large monitors.
- **Single portable .exe.** No installer, no dependencies, no internet connection required. Native x64 and ARM64 builds.
- **Unattended mode** for scripting and IT use.

## Download and run

1. Download **`PerfPilot.exe`** from the [latest release](https://github.com/aihackyou/PerfPilot/releases/latest). On Snapdragon / ARM PCs use **`PerfPilot-ARM64.exe`**.
2. Double-click it and approve the administrator prompt.
3. Tick the tweaks you want (click any tweak to read what it does), choose the scope, keep **Create a System Restore point first** ticked and click **Apply selected**.
4. Read the summary, then restart the PC when offered.

> [!NOTE]
> **"Windows protected your PC" / "Unknown publisher"**: PerfPilot is not code-signed yet, so SmartScreen shows a warning for new downloads. Click **More info → Run anyway**. You can verify that your download is the official build with the checksums below, and you can review or build the source code yourself.

### Verify your download

Every release includes `SHA256SUMS.txt`. In PowerShell:

```powershell
Get-FileHash .\PerfPilot.exe -Algorithm SHA256
```

The hash must match the line for `PerfPilot.exe` in `SHA256SUMS.txt`.

## What it changes

### Recommended (pre-selected)

| Tweak | What it does | Undo |
|---|---|---|
| **Remove preinstalled bloat apps** | Uninstalls Clipchamp, News, Weather, Bing Search, Tips, Microsoft 365 (Office) hub, Solitaire, People, Power Automate, To Do, Feedback Hub, Maps, Movies & TV, Phone Link, Cortana, personal Teams, Dev Home, new Outlook, Copilot, Mixed Reality Portal, Skype, 3D Viewer, 3D Builder and Candy Crush, for all users and for new accounts. **Kept:** Store, Get Help, Calculator, Photos, Notepad, Terminal, Paint, Snipping Tool, Media Player, Camera, Clock. | Reinstall from the Microsoft Store |
| **Disable telemetry & data collection** | Minimum diagnostic data, Connected User Experiences and Telemetry service (DiagTrack) off, Customer Experience Improvement Program and feedback tasks off, advertising ID, activity history, tailored experiences and feedback prompts off. | ✔ |
| **Disable ads, suggestions & web search in Start** | No silent app installs, Start/Settings suggestions, tips, "recommended" promos, OneDrive ads in Explorer or Bing results in Start search. | ✔ |
| **Disable Widgets, Copilot, Recall & Chat** | Turns these off by policy. | ✔ |
| **Visual effects for performance** | Animations, shadows, transparency and Aero Peek off, shorter menu delay. Font smoothing is kept. | ✔ |
| **Faster startup & disable Game DVR** | Removes the startup-app delay and background Game DVR recording (Game Mode stays on). | ✔ |
| **Disable unneeded services** (!) | Downloaded Maps Manager, Retail Demo, Fax, WMP Network Sharing, Remote Registry. | ✔ |
| **Clean temporary files & update cache** | Temp folders, downloaded Windows Update files (skipped while an update is pending), Delivery Optimization cache, then DISM component cleanup. | Not needed |

### Optional (read the warning first)

| Tweak | What it does | Watch out |
|---|---|---|
| **Remove Xbox apps & services** | Xbox app, Game Bar, overlays, Xbox Live services. | Not for PC Game Pass / Game Bar users |
| **Uninstall OneDrive** | Uninstalls OneDrive; in all-users mode also blocks it for everyone. | Refuses to run if a user's Desktop/Documents/Pictures live in OneDrive |
| **High Performance power plan** | Switches to (or creates) High Performance. | Reduces laptop battery life |
| **Turn off hibernation** | Deletes `hiberfil.sys`, freeing several GB. | Disables Hibernate and Fast Startup |
| **Stop Store apps running in background** | Store apps no longer run in the background. | Store apps may delay notifications |
| **Remove legacy optional features** | Work Folders, XPS printing, PowerShell 2.0, Recall, Steps Recorder, Math Input Panel, IE mode, WordPad. | Re-adding them needs internet |

## Safety first

PerfPilot is built so that a tweak can't leave Windows broken:

- **Restore point**: "Before PerfPilot" is created before any change (on by default).
- **Protected services**: services that networking and Windows depend on can never be disabled: DHCP, DNS, Wi-Fi, Network List, Network Store, Connection Manager, firewall and filtering engine, Windows Update, BITS, Search, Audio, Print Spooler, Event Log, WMI, device management, and more.
- **Network check on every run**: services, adapters and internet connectivity are recorded before changes and verified afterwards; anything that changed is restored automatically.
- **Repair network**: re-enables disabled network services and adapters, clears DNS, renews the IP and resets Winsock. Static IPs, Wi-Fi passwords and VPN profiles are kept.
- **Your files are protected**: OneDrive is never removed while it holds a user's Desktop, Documents or Pictures.
- **Update-aware cleanup**: Windows Update files are not touched while an update is installing or waiting for a restart.
- **Nothing hidden**: every action is logged, and PerfPilot sends no data anywhere.

## The summary report

<p align="center">
  <img src="docs/images/summary-window.png" alt="PerfPilot summary of changes" width="640">
</p>

| Label | Meaning |
|---|---|
| `[OK]` | Applied successfully, with the number of changes |
| `[DONE]` | Already in place, nothing needed changing |
| `[ERROR]` | Applied, but some items failed (each error listed) |
| `[FAILED]` | Nothing in that step could be applied |
| `[SKIPPED]` | Not applied, with the reason (protected, not present, OneDrive kept to protect files, update pending…) |
| `[ - ]` | Not selected, left unchanged |

## Command line

```text
PerfPilot.exe                              open the app
PerfPilot.exe --recommended                apply all recommended tweaks silently (restore point first)
PerfPilot.exe --recommended --all-users    same, for every user profile and for new users
PerfPilot.exe --help                       show these options
```

Silent runs write the log and summary file without showing a window.

## Undo and recovery

- **Undo a tweak:** tick it and click **Undo selected**.
- **Removed apps:** reinstall them from the Microsoft Store.
- **Full rollback:** *Control Panel → Recovery → Open System Restore* → **Before PerfPilot**.
- **Lost connectivity:** click **Repair network** and restart. If needed, use *Settings → Network & internet → Advanced network settings → Network reset*.

## Logs and reports

| File | Location |
|---|---|
| Full log | `C:\ProgramData\PerfPilot\PerfPilot-<date>.log` |
| Summary | `C:\ProgramData\PerfPilot\PerfPilot-summary-<date>.txt` |

## FAQ

<details>
<summary><b>The DISM component cleanup takes a long time. Is it stuck?</b></summary>

No. Cleaning the component store usually takes 5–15 minutes and can take 30+ minutes on hard disks or PCs with many installed updates. It can look frozen while it works. In Task Manager, `DismHost.exe` or `TiWorker.exe` will show CPU or disk activity. Let it finish.
</details>

<details>
<summary><b>My antivirus flags it.</b></summary>

Unsigned tools that change system settings sometimes trigger heuristic detections. Verify the SHA-256 checksum against the release, check the file on VirusTotal, or build it yourself from source. If it's a false positive, please report it to your antivirus vendor.
</details>

<details>
<summary><b>Does it work on Windows 10?</b></summary>

PerfPilot is designed and tested for Windows 11. It warns you on Windows 10 and lets you continue, but some tweaks may not apply.
</details>

<details>
<summary><b>Telemetry is still "Required" on my Home/Pro edition.</b></summary>

That's expected. Windows Home and Pro don't allow diagnostic data below *Required*; PerfPilot sets the lowest level your edition allows and turns off the related services and tasks.
</details>

<details>
<summary><b>Will a Windows feature update undo the changes?</b></summary>

Major feature updates can bring back some apps or reset some settings. Just run PerfPilot again; already-applied tweaks are reported as `[DONE]`.
</details>

<details>
<summary><b>Some changes only show after restarting.</b></summary>

Visual effects apply after you sign out; services, policies and optional features apply after a restart. PerfPilot offers to restart when it finishes.
</details>

## Build from source

Requirements: [Go 1.24+](https://go.dev/dl/). No third-party Go packages are used.

```powershell
# Windows (PowerShell)
.\scripts\build.ps1
```

```bash
# Linux / macOS (cross-compile)
./scripts/build.sh
```

Executables are written to `dist\`. The Windows resources (icon, header image, version info and the administrator manifest) are pre-compiled in `rsrc_windows_*.syso`. To regenerate them after editing `res/`, run `scripts/make-resources.sh` (needs `llvm-rc` and `llvm-cvtres`).

### Project layout

| Path | Purpose |
|---|---|
| `main.go` | Entry point, command line, restore point |
| `gui.go`, `layout.go` | Native Win32 window, header, summary window, responsive layout |
| `tweaks.go` | Every tweak: description, warning, apply and undo |
| `jobs.go` | Step runner, progress and time-remaining estimate |
| `summary.go` | Result tracking and the summary report |
| `netguard.go` | Protected services, network checks, Repair network |
| `users.go` | All-users mode (loads other users' registry hives) |
| `helpers.go` | Logging, registry/service/PowerShell helpers, elevation |
| `res/` | Icon, header image, version info and manifest sources |

## Contributing

Bug reports and pull requests are welcome! Please read [CONTRIBUTING.md](CONTRIBUTING.md). When reporting a bug, attach the **summary file** from `C:\ProgramData\PerfPilot`.

## Disclaimer

PerfPilot modifies system settings and removes software. It's provided **as is**, without warranty of any kind. Keep the restore-point option enabled, keep backups of important data, and use it at your own risk. Windows, Xbox, OneDrive, Copilot and other product names are trademarks of Microsoft Corporation. PerfPilot is not affiliated with or endorsed by Microsoft.

## License

[MIT](LICENSE) © 2026 AI Hack You
