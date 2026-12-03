# Changelog

All notable changes to PerfPilot are documented here.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses [Semantic Versioning](https://semver.org/).

## [1.2.0] - 2026-12-03

First public release under the PerfPilot name.

### Added
- Native Windows GUI with a checkbox per tweak, a details panel and warnings for tweaks with side effects.
- Progress bar, current step, elapsed time and a self-correcting time-remaining estimate.
- **Summary of changes** window and file: every step reported as OK, already done, completed with errors, failed, not applied (with reason) or not selected.
- **All users** mode: per-user settings applied to every profile on the PC (including signed-out users) and to new accounts.
- **Network safeguard**: network state recorded before each run and verified/restored afterwards.
- **Repair network** button.
- Protected list of essential Windows and network services that can never be disabled.
- Resizable window that fits the screen, with scrolling on small displays and maximize support.
- Unattended mode: `--recommended` and `--all-users`.
- "Stop Store apps running in background" tweak.
- Native ARM64 build.
- PerfPilot branding, icon and version information.

### Changed
- OneDrive removal is skipped for users whose Desktop, Documents or Pictures are stored in OneDrive.
- Update-cache cleanup is skipped while Windows Update is installing or a restart is pending.
- Get Help and the Copilot provider package are no longer removed.

### Fixed
- Changes that could leave the PC without network access are now prevented and automatically reverted.

[1.2.0]: https://github.com/aihackyou/PerfPilot/releases/tag/v1.2.0
