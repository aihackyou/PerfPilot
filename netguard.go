//go:build windows

package main

import "strings"

// Services that networking and core Windows functions depend on, with their
// Windows 11 default start type (2 = Automatic, 3 = Manual).
// PerfPilot never disables these, and the network check restores them.
var essentialServices = map[string]int{
	"Dhcp":                2, // DHCP Client - gets an IP address
	"Dnscache":            2, // DNS Client - name resolution
	"NlaSvc":              2, // Network Location Awareness
	"netprofm":            3, // Network List Service
	"nsi":                 2, // Network Store Interface
	"WlanSvc":             2, // Wi-Fi
	"Wcmsvc":              2, // Windows Connection Manager
	"LanmanWorkstation":   2, // SMB client / network shares
	"BFE":                 2, // Base Filtering Engine
	"mpssvc":              2, // Windows Firewall
	"Netman":              3, // Network Connections
	"NcbService":          3, // Network Connection Broker
	"RmSvc":               3, // Radio Management (Airplane mode)
	"dot3svc":             3, // Wired AutoConfig (802.1X)
	"WwanSvc":             3, // Mobile broadband
	"iphlpsvc":            2, // IP Helper (IPv6 transition)
	"WinHttpAutoProxySvc": 3, // Proxy auto-discovery
	"EventLog":            2,
	"Winmgmt":             2,
	"wuauserv":            3, // Windows Update
	"BITS":                3,
	"WSearch":             2, // Search
	"Audiosrv":            2,
	"Spooler":             2,
	"dmwappushservice":    3, // device management (work/school accounts)
}

func isEssentialService(name string) bool {
	for k := range essentialServices {
		if strings.EqualFold(k, name) {
			return true
		}
	}
	return false
}

func essentialServicesPS() string {
	var parts []string
	for k, v := range essentialServices {
		parts = append(parts, "'"+k+"'="+itoa(v))
	}
	return "@{" + strings.Join(parts, ";") + "}"
}

const netStateFile = `$env:ProgramData\PerfPilot\network-before.json`

// netSnapshot records services, adapters and connectivity before any change.
func netSnapshot() {
	_ = ps(`
$svcs = ` + essentialServicesPS() + `
$start = @{}; $running = @()
foreach ($n in $svcs.Keys) {
  $p = "HKLM:\SYSTEM\CurrentControlSet\Services\$n"
  if (Test-Path $p) { $start[$n] = (Get-ItemProperty $p -Name Start -ErrorAction SilentlyContinue).Start }
  $s = Get-Service $n -ErrorAction SilentlyContinue
  if ($s -and $s.Status -eq 'Running') { $running += $n }
}
$up = @(Get-NetAdapter -Physical -ErrorAction SilentlyContinue | Where-Object Status -eq 'Up' | ForEach-Object Name)
$online = [bool](Get-NetConnectionProfile -ErrorAction SilentlyContinue | Where-Object { $_.IPv4Connectivity -eq 'Internet' -or $_.IPv6Connectivity -eq 'Internet' })
New-Item -ItemType Directory -Force (Split-Path "` + netStateFile + `") | Out-Null
@{ start = $start; running = $running; adapters = $up; online = $online } | ConvertTo-Json -Depth 4 | Set-Content "` + netStateFile + `"
$st = if ($online) { 'internet connected' } else { 'no internet connection detected' }
"[ok] network state recorded: $st; active adapters: $(if ($up) { $up -join ', ' } else { 'none' })"
`)
}

// netVerify compares with the snapshot and puts back anything that changed.
func netVerify() {
	_ = ps(`
$f = "` + netStateFile + `"
if (-not (Test-Path $f)) { "[-] no snapshot to compare with"; return }
$b = Get-Content $f -Raw | ConvertFrom-Json
$fixed = 0
foreach ($p in $b.start.PSObject.Properties) {
  $path = "HKLM:\SYSTEM\CurrentControlSet\Services\$($p.Name)"
  $now = (Get-ItemProperty $path -Name Start -ErrorAction SilentlyContinue).Start
  if ($null -ne $p.Value -and $now -ne $p.Value) {
    Set-ItemProperty $path -Name Start -Value $p.Value -ErrorAction SilentlyContinue
    "[fix] restored start type of $($p.Name)"; $fixed++
  }
}
foreach ($n in $b.running) {
  $s = Get-Service $n -ErrorAction SilentlyContinue
  if ($s -and $s.Status -ne 'Running') { Start-Service $n -ErrorAction SilentlyContinue; "[fix] restarted $n"; $fixed++ }
}
foreach ($a in $b.adapters) {
  $ad = Get-NetAdapter -Name $a -ErrorAction SilentlyContinue
  if ($ad -and $ad.Status -eq 'Disabled') { Enable-NetAdapter -Name $a -Confirm:$false -ErrorAction SilentlyContinue; "[fix] re-enabled adapter $a"; $fixed++ }
}
$online = $false
for ($i = 0; $i -lt 10 -and -not $online; $i++) {
  $online = [bool](Get-NetConnectionProfile -ErrorAction SilentlyContinue | Where-Object { $_.IPv4Connectivity -eq 'Internet' -or $_.IPv6Connectivity -eq 'Internet' })
  if (-not $online -and $b.online) { Start-Sleep -Seconds 2 }
}
if ($b.online -and -not $online) {
  "[!] Internet was available before the changes but is not now. Click 'Repair network', then restart."
} elseif ($fixed -gt 0) {
  "[ok] Network check: $fixed item(s) put back as they were; internet $(if ($online) {'OK'} else {'not detected (was not connected before either)'})"
} else {
  "[ok] Network check passed: services and adapters unchanged; internet $(if ($online) {'OK'} else {'not detected (was not connected before either)'})"
}
`)
}

// repairNetwork resets network services and stacks to Windows defaults.
func repairNetwork() {
	_ = ps(`
$svcs = ` + essentialServicesPS() + `
foreach ($n in $svcs.Keys) {
  $path = "HKLM:\SYSTEM\CurrentControlSet\Services\$n"
  if (-not (Test-Path $path)) { continue }
  $cur = (Get-ItemProperty $path -Name Start -ErrorAction SilentlyContinue).Start
  if ($cur -eq 4) { Set-ItemProperty $path -Name Start -Value $svcs[$n]; "[fix] $n was disabled - set back to Windows default" }
  if ($svcs[$n] -eq 2) { Start-Service $n -ErrorAction SilentlyContinue }
}
Get-NetAdapter -Physical -ErrorAction SilentlyContinue | Where-Object Status -eq 'Disabled' | ForEach-Object {
  Enable-NetAdapter -Name $_.Name -Confirm:$false -ErrorAction SilentlyContinue; "[fix] enabled adapter $($_.Name)"
}
ipconfig /flushdns | Out-Null; "[ok] DNS cache cleared"
ipconfig /renew | Out-Null; "[ok] IP address renewed (DHCP adapters)"
netsh winsock reset | Out-Null; "[ok] Winsock catalog reset"
"Restart the PC to complete the network repair."
`)
}
