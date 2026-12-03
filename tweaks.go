//go:build windows

package main

import "strings"

type Tweak struct {
	Name        string
	Desc        string
	Recommended bool
	Warning     string
	Apply       func()
	Undo        func() // nil = cannot be undone automatically
	UndoNote    string
	Est         float64 // typical duration in seconds, used for progress / ETA
}

const (
	hkcuAdv     = `HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced`
	hkcuCDM     = `HKCU\Software\Microsoft\Windows\CurrentVersion\ContentDeliveryManager`
	polDataColl = `HKLM\SOFTWARE\Policies\Microsoft\Windows\DataCollection`
	polSystem   = `HKLM\SOFTWARE\Policies\Microsoft\Windows\System`
)

// Preinstalled apps that are safe to remove. Store, Calculator, Photos, Notepad,
// Terminal, Snipping Tool, Paint, Media Player, Camera and Clock are deliberately kept.
var bloatApps = []string{
	"Clipchamp.Clipchamp",
	"Microsoft.BingNews",
	"Microsoft.BingWeather",
	"Microsoft.BingSearch",
	"Microsoft.Getstarted",
	"Microsoft.MicrosoftOfficeHub",
	"Microsoft.MicrosoftSolitaireCollection",
	"Microsoft.People",
	"Microsoft.PowerAutomateDesktop",
	"Microsoft.Todos",
	"Microsoft.WindowsFeedbackHub",
	"Microsoft.WindowsMaps",
	"Microsoft.ZuneVideo",
	"Microsoft.YourPhone",
	"Microsoft.549981C3F5F10", // Cortana
	"MicrosoftTeams",
	"MSTeams",
	"Microsoft.Windows.DevHome",
	"Microsoft.OutlookForWindows",
	"Microsoft.Copilot",
	"Microsoft.MixedReality.Portal",
	"Microsoft.SkypeApp",
	"Microsoft.Microsoft3DViewer",
	"Microsoft.3DBuilder",
	"*CandyCrush*",
	"king.com.*",
}

var xboxApps = []string{
	"Microsoft.XboxApp",
	"Microsoft.GamingApp",
	"Microsoft.XboxGamingOverlay",
	"Microsoft.XboxGameOverlay",
	"Microsoft.XboxSpeechToTextOverlay",
}

// Compatibility Appraiser / ProgramDataUpdater are left alone: Windows Update uses
// them to check feature-update compatibility. They are only re-enabled by Undo.
var legacyTasks = []string{
	`\Microsoft\Windows\Application Experience\Microsoft Compatibility Appraiser`,
	`\Microsoft\Windows\Application Experience\ProgramDataUpdater`,
}

var telemetryTasks = []string{
	`\Microsoft\Windows\Customer Experience Improvement Program\Consolidator`,
	`\Microsoft\Windows\Customer Experience Improvement Program\UsbCeip`,
	`\Microsoft\Windows\Autochk\Proxy`,
	`\Microsoft\Windows\DiskDiagnostic\Microsoft-Windows-DiskDiagnosticDataCollector`,
	`\Microsoft\Windows\Feedback\Siuf\DmClient`,
	`\Microsoft\Windows\Feedback\Siuf\DmClientOnScenarioDownload`,
}

var cdmValues = []string{
	"SubscribedContent-338388Enabled",
	"SubscribedContent-338389Enabled",
	"SubscribedContent-338393Enabled",
	"SubscribedContent-353694Enabled",
	"SubscribedContent-353696Enabled",
	"SubscribedContent-310093Enabled",
	"SystemPaneSuggestionsEnabled",
	"SilentInstalledAppsEnabled",
	"SoftLandingEnabled",
	"PreInstalledAppsEnabled",
	"OemPreInstalledAppsEnabled",
}

// Services that are safe to disable on a typical home/office PC.
var junkServices = []string{"MapsBroker", "RetailDemo", "Fax", "WMPNetworkSvc", "RemoteRegistry"}

func removeAppsScript(names []string) string {
	return `
$names = ` + psList(names) + `
$prov = Get-AppxProvisionedPackage -Online -ErrorAction SilentlyContinue
foreach ($n in $names) {
  $pk = Get-AppxPackage -AllUsers -Name $n -ErrorAction SilentlyContinue
  foreach ($p in $pk) {
    try { Remove-AppxPackage -Package $p.PackageFullName -AllUsers -ErrorAction Stop; "[ok] removed $($p.Name)" }
    catch {
      try { Remove-AppxPackage -Package $p.PackageFullName -ErrorAction Stop; "[ok] removed $($p.Name) (current user)" }
      catch { "[!] could not remove $($p.Name): $($_.Exception.Message)" }
    }
  }
  $prov | Where-Object { $_.DisplayName -like $n } | ForEach-Object {
    Remove-AppxProvisionedPackage -Online -PackageName $_.PackageName -ErrorAction SilentlyContinue | Out-Null
    "[ok] deprovisioned $($_.DisplayName) (won't reinstall for new users)"
  }
}
"Finished app removal."
`
}

var tweaks = []Tweak{
	{
		Name:        "Remove preinstalled bloat apps",
		Est:         90,
		Desc:        "Uninstalls Clipchamp, News, Weather, Solitaire, personal Teams, new Outlook, Copilot, Cortana, Phone Link, Feedback Hub, Maps, To Do, Tips, Dev Home, Candy Crush and more. Keeps Store, Get Help (troubleshooters), Calculator, Photos, Notepad, Terminal, Paint, Media Player.",
		Recommended: true,
		Apply:       func() { _ = ps(removeAppsScript(bloatApps)) },
		UndoNote:    "Removed apps can be reinstalled from the Microsoft Store.",
	},
	{
		Name:        "Disable telemetry & data collection",
		Est:         8,
		Desc:        "Sets diagnostic data to minimum, disables the Connected User Experiences and Telemetry service (DiagTrack), customer-experience scheduled tasks, advertising ID, activity history, tailored experiences and feedback prompts.",
		Recommended: true,
		Apply: func() {
			regDword(polDataColl, "AllowTelemetry", 0)
			regDword(polDataColl, "DoNotShowFeedbackNotifications", 1)
			svc("DiagTrack", "disabled")
			for _, t := range telemetryTasks {
				schedTask(t, false)
			}
			regDword(`HKCU\Software\Microsoft\Siuf\Rules`, "NumberOfSIUFInPeriod", 0)
			regDword(`HKCU\Software\Microsoft\Windows\CurrentVersion\AdvertisingInfo`, "Enabled", 0)
			regDword(`HKLM\SOFTWARE\Policies\Microsoft\Windows\AdvertisingInfo`, "DisabledByGroupPolicy", 1)
			regDword(polSystem, "EnableActivityFeed", 0)
			regDword(polSystem, "PublishUserActivities", 0)
			regDword(polSystem, "UploadUserActivities", 0)
			regDword(`HKCU\Software\Microsoft\Windows\CurrentVersion\Privacy`, "TailoredExperiencesWithDiagnosticDataEnabled", 0)
		},
		Undo: func() {
			regDel(polDataColl, "AllowTelemetry")
			regDel(polDataColl, "DoNotShowFeedbackNotifications")
			svc("DiagTrack", "auto")
			_ = run(true, "sc.exe", "start", "DiagTrack")
			svc("dmwappushservice", "demand")
			for _, t := range append(telemetryTasks, legacyTasks...) {
				schedTask(t, true)
			}
			regDel(`HKCU\Software\Microsoft\Siuf\Rules`, "NumberOfSIUFInPeriod")
			regDword(`HKCU\Software\Microsoft\Windows\CurrentVersion\AdvertisingInfo`, "Enabled", 1)
			regDel(`HKLM\SOFTWARE\Policies\Microsoft\Windows\AdvertisingInfo`, "DisabledByGroupPolicy")
			regDel(polSystem, "EnableActivityFeed")
			regDel(polSystem, "PublishUserActivities")
			regDel(polSystem, "UploadUserActivities")
			regDword(`HKCU\Software\Microsoft\Windows\CurrentVersion\Privacy`, "TailoredExperiencesWithDiagnosticDataEnabled", 1)
		},
	},
	{
		Name:        "Disable ads, suggestions & web search in Start",
		Est:         4,
		Desc:        "Stops silent app installs, Start/Settings suggestions, tips, 'recommended' promos, OneDrive sync ads in Explorer and Bing web results in Start search.",
		Recommended: true,
		Apply: func() {
			for _, v := range cdmValues {
				regDword(hkcuCDM, v, 0)
			}
			regDword(`HKLM\SOFTWARE\Policies\Microsoft\Windows\CloudContent`, "DisableWindowsConsumerFeatures", 1)
			regDword(`HKCU\Software\Policies\Microsoft\Windows\Explorer`, "DisableSearchBoxSuggestions", 1)
			regDword(`HKCU\Software\Microsoft\Windows\CurrentVersion\Search`, "BingSearchEnabled", 0)
			regDword(hkcuAdv, "ShowSyncProviderNotifications", 0)
			regDword(hkcuAdv, "Start_IrisRecommendations", 0)
			regDword(hkcuAdv, "Start_AccountNotifications", 0)
		},
		Undo: func() {
			for _, v := range cdmValues {
				regDword(hkcuCDM, v, 1)
			}
			regDel(`HKLM\SOFTWARE\Policies\Microsoft\Windows\CloudContent`, "DisableWindowsConsumerFeatures")
			regDel(`HKCU\Software\Policies\Microsoft\Windows\Explorer`, "DisableSearchBoxSuggestions")
			regDel(`HKCU\Software\Microsoft\Windows\CurrentVersion\Search`, "BingSearchEnabled")
			regDword(hkcuAdv, "ShowSyncProviderNotifications", 1)
			regDword(hkcuAdv, "Start_IrisRecommendations", 1)
			regDword(hkcuAdv, "Start_AccountNotifications", 1)
		},
	},
	{
		Name:        "Disable Widgets, Copilot, Recall & Chat",
		Est:         3,
		Desc:        "Turns off the Widgets board (news feed), Windows Copilot, Recall/AI snapshots and the taskbar Chat button via policy.",
		Recommended: true,
		Apply: func() {
			regDword(`HKLM\SOFTWARE\Policies\Microsoft\Dsh`, "AllowNewsAndInterests", 0)
			regDword(`HKCU\Software\Policies\Microsoft\Windows\WindowsCopilot`, "TurnOffWindowsCopilot", 1)
			regDword(`HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsCopilot`, "TurnOffWindowsCopilot", 1)
			regDword(hkcuAdv, "ShowCopilotButton", 0)
			regDword(`HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsAI`, "DisableAIDataAnalysis", 1)
			regDword(`HKCU\Software\Policies\Microsoft\Windows\WindowsAI`, "DisableAIDataAnalysis", 1)
			regDword(hkcuAdv, "TaskbarMn", 0)
		},
		Undo: func() {
			regDel(`HKLM\SOFTWARE\Policies\Microsoft\Dsh`, "AllowNewsAndInterests")
			regDel(`HKCU\Software\Policies\Microsoft\Windows\WindowsCopilot`, "TurnOffWindowsCopilot")
			regDel(`HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsCopilot`, "TurnOffWindowsCopilot")
			regDel(hkcuAdv, "ShowCopilotButton")
			regDel(`HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsAI`, "DisableAIDataAnalysis")
			regDel(`HKCU\Software\Policies\Microsoft\Windows\WindowsAI`, "DisableAIDataAnalysis")
			regDel(hkcuAdv, "TaskbarMn")
		},
	},
	{
		Name:        "Visual effects for performance",
		Est:         4,
		Desc:        "Turns off animations, shadows, transparency and Aero Peek, shortens the menu delay. Keeps font smoothing so text stays sharp. Takes effect after sign-out.",
		Recommended: true,
		Apply: func() {
			regDword(`HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\VisualEffects`, "VisualFXSetting", 3)
			regBin(`HKCU\Control Panel\Desktop`, "UserPreferencesMask", "9012038010000000")
			regSz(`HKCU\Control Panel\Desktop`, "DragFullWindows", "0")
			regSz(`HKCU\Control Panel\Desktop`, "MenuShowDelay", "200")
			regSz(`HKCU\Control Panel\Desktop`, "FontSmoothing", "2")
			regSz(`HKCU\Control Panel\Desktop\WindowMetrics`, "MinAnimate", "0")
			regDword(hkcuAdv, "TaskbarAnimations", 0)
			regDword(hkcuAdv, "ListviewAlphaSelect", 0)
			regDword(hkcuAdv, "ListviewShadow", 0)
			regDword(`HKCU\Software\Microsoft\Windows\DWM`, "EnableAeroPeek", 0)
			regDword(`HKCU\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, "EnableTransparency", 0)
		},
		Undo: func() {
			regDword(`HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\VisualEffects`, "VisualFXSetting", 0)
			regBin(`HKCU\Control Panel\Desktop`, "UserPreferencesMask", "9E1E078012000000")
			regSz(`HKCU\Control Panel\Desktop`, "DragFullWindows", "1")
			regSz(`HKCU\Control Panel\Desktop`, "MenuShowDelay", "400")
			regSz(`HKCU\Control Panel\Desktop\WindowMetrics`, "MinAnimate", "1")
			regDword(hkcuAdv, "TaskbarAnimations", 1)
			regDword(hkcuAdv, "ListviewAlphaSelect", 1)
			regDword(hkcuAdv, "ListviewShadow", 1)
			regDword(`HKCU\Software\Microsoft\Windows\DWM`, "EnableAeroPeek", 1)
			regDword(`HKCU\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, "EnableTransparency", 1)
		},
	},
	{
		Name:        "Faster startup & disable Game DVR",
		Est:         3,
		Desc:        "Removes the artificial delay before startup apps launch and turns off background Game DVR recording (Game Mode stays on).",
		Recommended: true,
		Apply: func() {
			regDword(`HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Serialize`, "StartupDelayInMSec", 0)
			regDword(`HKCU\System\GameConfigStore`, "GameDVR_Enabled", 0)
			regDword(`HKLM\SOFTWARE\Policies\Microsoft\Windows\GameDVR`, "AllowGameDVR", 0)
			regDword(`HKCU\Software\Microsoft\Windows\CurrentVersion\GameDVR`, "AppCaptureEnabled", 0)
		},
		Undo: func() {
			regDel(`HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Serialize`, "StartupDelayInMSec")
			regDword(`HKCU\System\GameConfigStore`, "GameDVR_Enabled", 1)
			regDel(`HKLM\SOFTWARE\Policies\Microsoft\Windows\GameDVR`, "AllowGameDVR")
			regDword(`HKCU\Software\Microsoft\Windows\CurrentVersion\GameDVR`, "AppCaptureEnabled", 1)
		},
	},
	{
		Name:        "Disable unneeded services",
		Est:         6,
		Desc:        "Disables Downloaded Maps Manager, Retail Demo, Fax, Windows Media Player Network Sharing and Remote Registry.",
		Recommended: true,
		Warning:     "If you use Fax or offline Maps, skip this one.",
		Apply: func() {
			for _, s := range junkServices {
				svc(s, "disabled")
			}
		},
		Undo: func() {
			svc("MapsBroker", "auto")
			svc("RetailDemo", "demand")
			svc("Fax", "demand")
			svc("WMPNetworkSvc", "demand")
			svc("RemoteRegistry", "disabled") // Windows default
		},
	},
	{
		Name:        "Clean temporary files & update cache",
		Est:         240,
		Desc:        "Deletes temp files, the downloaded Windows Update cache (skipped while an update is pending) and Delivery Optimization cache, then runs DISM component store cleanup (may take several minutes).",
		Recommended: true,
		Apply: func() {
			_ = ps(`
$drv = Get-PSDrive ($env:SystemDrive.TrimEnd(':'))
$before = $drv.Free
$userTemps = ` + psList(profileTempDirs()) + `
foreach ($t in $userTemps) {
  if ($t -and (Test-Path $t)) { Remove-Item (Join-Path $t '*') -Recurse -Force -ErrorAction SilentlyContinue; "[ok] cleaned $t" }
}
Remove-Item "$env:SystemRoot\Temp\*" -Recurse -Force -ErrorAction SilentlyContinue
"[ok] cleaned Windows temp folder"
$wuKey = 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\WindowsUpdate\Auto Update\RebootRequired'
$cbsKey = 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Component Based Servicing\RebootPending'
$busy = (Test-Path $wuKey) -or (Test-Path $cbsKey) -or (Get-Process TiWorker,TrustedInstaller -ErrorAction SilentlyContinue)
if ($busy) {
  "[-] Windows Update is installing or waiting for a restart - update cache left untouched"
} else {
  $wasRunning = @(Get-Service wuauserv,bits -ErrorAction SilentlyContinue | Where-Object Status -eq 'Running' | ForEach-Object Name)
  Stop-Service wuauserv,bits -ErrorAction SilentlyContinue
  Remove-Item "$env:SystemRoot\SoftwareDistribution\Download\*" -Recurse -Force -ErrorAction SilentlyContinue
  foreach ($n in $wasRunning) { Start-Service $n -ErrorAction SilentlyContinue }
  "[ok] Windows Update download cache cleaned"
}
try { Delete-DeliveryOptimizationCache -Force -ErrorAction Stop; "[ok] Delivery Optimization cache cleaned" } catch {}
"Running DISM component cleanup - please wait, this can take a while..."
dism.exe /Online /Cleanup-Image /StartComponentCleanup | Out-Null
"[ok] component store cleaned"
$after = (Get-PSDrive ($env:SystemDrive.TrimEnd(':'))).Free
"Freed about {0:N2} GB" -f ([math]::Max(0, $after - $before) / 1GB)
`)
		},
		UndoNote: "Cleanup only removes temporary data; nothing to undo.",
	},
	// ---------- Opt-in tweaks (not part of "recommended") ----------
	{
		Name:    "Remove Xbox apps & services",
		Est:     30,
		Desc:    "Uninstalls the Xbox app, Game Bar and overlays, and disables Xbox Live services.",
		Warning: "Do NOT use if you play PC Game Pass / Xbox games or use Game Bar.",
		Apply: func() {
			_ = ps(removeAppsScript(xboxApps))
			for _, s := range []string{"XblAuthManager", "XblGameSave", "XboxNetApiSvc"} {
				svc(s, "disabled")
			}
		},
		Undo: func() {
			for _, s := range []string{"XblAuthManager", "XblGameSave", "XboxNetApiSvc"} {
				svc(s, "demand")
			}
		},
		UndoNote: "Services are restored; reinstall the Xbox app / Game Bar from the Microsoft Store.",
	},
	{
		Name:    "Uninstall OneDrive",
		Est:     40,
		Desc:    "Uninstalls OneDrive. In all-users mode it also blocks OneDrive for every account and new users. Skipped if any user keeps Desktop/Documents/Pictures in OneDrive, to protect their files.",
		Warning: "Make sure everything you need is synced and available offline first.",
		Apply: func() {
			if len(userRoots) > 0 {
				if who := usersWithOneDriveFolders(); len(who) > 0 {
					logLine("    [-] not uninstalled to protect files: %s keep Desktop/Documents/Pictures in OneDrive", strings.Join(who, ", "))
					logLine("        Turn off folder backup in their OneDrive settings first, then run this again.")
					return
				}
				regDword(`HKLM\SOFTWARE\Policies\Microsoft\Windows\OneDrive`, "DisableFileSyncNGSC", 1)
				regDel(`HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "OneDriveSetup")
				regDel(`HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "OneDrive")
			}
			_ = ps(`
$f = @([Environment]::GetFolderPath('Desktop'), [Environment]::GetFolderPath('MyDocuments'), [Environment]::GetFolderPath('MyPictures'))
if ($f | Where-Object { $_ -like '*OneDrive*' }) {
  "[-] not uninstalled to protect your files: Desktop/Documents/Pictures are stored in OneDrive"
  "    Turn off folder backup in OneDrive settings first (Settings > Sync and backup > Manage back up), then run this again."
  return
}
Stop-Process -Name OneDrive -Force -ErrorAction SilentlyContinue
$done = $false
foreach ($p in "$env:SystemRoot\System32\OneDriveSetup.exe","$env:SystemRoot\SysWOW64\OneDriveSetup.exe") {
  if (Test-Path $p) { Start-Process $p '/uninstall' -Wait; "[ok] ran $p /uninstall"; $done = $true }
}
$u = Get-ChildItem "$env:LOCALAPPDATA\Microsoft\OneDrive\*\OneDriveSetup.exe" -ErrorAction SilentlyContinue | Select-Object -First 1
if ($u) { Start-Process $u.FullName '/uninstall' -Wait; "[ok] ran per-user OneDrive uninstaller"; $done = $true }
if (-not $done -and (Get-Command winget -ErrorAction SilentlyContinue)) {
  winget uninstall --id Microsoft.OneDrive --silent --accept-source-agreements
  $done = $true
}
if (-not $done) { "[-] OneDrive installer not found - it may already be removed." }
`)
		},
		Undo: func() {
			regDel(`HKLM\SOFTWARE\Policies\Microsoft\Windows\OneDrive`, "DisableFileSyncNGSC")
			_ = ps(`if (Get-Command winget -ErrorAction SilentlyContinue) { winget install --id Microsoft.OneDrive --silent --accept-source-agreements --accept-package-agreements } else { "Download OneDrive from https://www.microsoft.com/onedrive/download" }`)
		},
	},
	{
		Name:    "High Performance power plan",
		Est:     4,
		Desc:    "Switches to the High Performance power plan (creates it if hidden).",
		Warning: "Best for desktops. On laptops this reduces battery life.",
		Apply: func() {
			_ = ps(`
powercfg /setactive 8c5e7fda-e8bf-4a96-9a85-a6e23a8c635c 2>$null
if ($LASTEXITCODE -eq 0) { "[ok] High Performance plan active"; return }
$o = powercfg -duplicatescheme 8c5e7fda-e8bf-4a96-9a85-a6e23a8c635c 2>$null
if ("$o" -match '([0-9a-fA-F-]{36})') { powercfg /setactive $Matches[1]; "[ok] created and activated High Performance plan" }
else { "[-] High Performance plan isn't available on this device (Modern Standby). Skipped." }
`)
		},
		Undo: func() {
			if run(false, "powercfg.exe", "/setactive", "381b4222-f694-41f0-9685-ff5bb260df2e") == nil {
				logLine("    [ok] Balanced plan active")
			}
		},
	},
	{
		Name:    "Turn off hibernation",
		Est:     3,
		Desc:    "Deletes hiberfil.sys (frees several GB of disk space).",
		Warning: "Disables Hibernate and Fast Startup. Not advised on laptops you hibernate.",
		Apply: func() {
			if run(false, "powercfg.exe", "/hibernate", "off") == nil {
				logLine("    [ok] hibernation off")
			}
		},
		Undo: func() {
			if run(false, "powercfg.exe", "/hibernate", "on") == nil {
				logLine("    [ok] hibernation on")
			}
		},
	},
	{
		Name:    "Stop Store apps running in background",
		Est:     2,
		Desc:    "Prevents Microsoft Store apps from running in the background (for the selected users). Desktop programs are not affected.",
		Warning: "Store apps (e.g. WhatsApp, Phone Link, Mail) may stop sending notifications or syncing until opened.",
		Apply: func() {
			regDword(`HKCU\Software\Microsoft\Windows\CurrentVersion\BackgroundAccessApplications`, "GlobalUserDisabled", 1)
			regDword(`HKCU\Software\Microsoft\Windows\CurrentVersion\Search`, "BackgroundAppGlobalToggle", 0)
		},
		Undo: func() {
			regDel(`HKCU\Software\Microsoft\Windows\CurrentVersion\BackgroundAccessApplications`, "GlobalUserDisabled")
			regDel(`HKCU\Software\Microsoft\Windows\CurrentVersion\Search`, "BackgroundAppGlobalToggle")
		},
	},
	{
		Name:    "Remove legacy optional features",
		Est:     150,
		Desc:    "Disables Work Folders, XPS printing, PowerShell 2.0 (a security risk) and Recall; removes Steps Recorder, Math Input Panel, Internet Explorer mode and WordPad.",
		Warning: "Re-adding removed capabilities later needs an internet connection.",
		Apply: func() {
			_ = ps(`
$features = 'WorkFolders-Client','Printing-XPSServices-Features','MicrosoftWindowsPowerShellV2Root','MicrosoftWindowsPowerShellV2','Recall'
foreach ($f in $features) {
  $s = Get-WindowsOptionalFeature -Online -FeatureName $f -ErrorAction SilentlyContinue
  if ($s -and $s.State -eq 'Enabled') { Disable-WindowsOptionalFeature -Online -FeatureName $f -NoRestart -ErrorAction SilentlyContinue | Out-Null; "[ok] disabled feature $f" }
}
$caps = 'App.StepsRecorder*','MathRecognizer*','Browser.InternetExplorer*','Microsoft.Windows.WordPad*'
$all = Get-WindowsCapability -Online -ErrorAction SilentlyContinue
foreach ($c in $caps) {
  $all | Where-Object { $_.Name -like $c -and $_.State -eq 'Installed' } | ForEach-Object {
    Remove-WindowsCapability -Online -Name $_.Name -ErrorAction SilentlyContinue | Out-Null; "[ok] removed $($_.Name)"
  }
}
"Finished."
`)
		},
		Undo: func() {
			_ = ps(`
foreach ($f in 'WorkFolders-Client','Printing-XPSServices-Features') {
  Enable-WindowsOptionalFeature -Online -FeatureName $f -NoRestart -ErrorAction SilentlyContinue | Out-Null; "[ok] enabled $f"
}
$all = Get-WindowsCapability -Online -ErrorAction SilentlyContinue
foreach ($c in 'App.StepsRecorder*','MathRecognizer*','Browser.InternetExplorer*','Microsoft.Windows.WordPad*') {
  $all | Where-Object { $_.Name -like $c -and $_.State -ne 'Installed' } | ForEach-Object {
    Add-WindowsCapability -Online -Name $_.Name -ErrorAction SilentlyContinue | Out-Null; "[ok] re-added $($_.Name)"
  }
}
`)
		},
	},
}
