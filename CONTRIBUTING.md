# Contributing to PerfPilot

Thanks for helping make PerfPilot better! Bug reports, ideas and pull requests are all welcome.

## Reporting a bug

Open an issue using the **Bug report** template and include:

- Your Windows edition and build (`winver`).
- Whether you used *Current user* or *All users*.
- The **summary file** from `C:\ProgramData\PerfPilot\PerfPilot-summary-<date>.txt`, and the full log if possible.

## Development setup

1. Install [Go 1.24+](https://go.dev/dl/).
2. Build: `.\scripts\build.ps1` on Windows or `./scripts/build.sh` on Linux/macOS.
3. Test in a **virtual machine** (Hyper-V, VirtualBox, VMware) with a snapshot, never on your main PC first.

Before opening a pull request, run:

```bash
gofmt -l .                        # must print nothing
GOOS=windows go vet ./...         # must pass
```

## Rules for tweaks

Every tweak lives in `tweaks.go`. A new or changed tweak must:

1. **Be safe by default.** It must not break networking, Windows Update, sign-in, printing, audio, search or the Store. Never disable a service listed in `essentialServices` (`netguard.go`); `svc()` refuses to, and that must stay that way.
2. **Have an `Undo`** that restores Windows defaults. If undo isn't possible, set `UndoNote` to explain how to recover.
3. **Explain itself.** `Desc` in plain language; add a `Warning` when there's any side effect users should know about. Only tweaks that are safe for almost everyone get `Recommended: true`.
4. **Set a realistic `Est`** (seconds) so the time-remaining estimate stays accurate.
5. **Log with the standard prefixes** so the summary classifies results correctly:
   - `[ok]` / `[fix]` a change was made
   - `[!]` an error
   - `[-]` skipped (not present, already set, intentionally kept)
6. **Support both scopes.** Use the `HKCU\...` helpers (`regDword`, `regSz`, …) for per-user settings; they are expanded to every user hive automatically in all-users mode.
7. **No GPU or driver tweaks**, and no changes to networking stacks or security features (Defender, firewall, UAC, SmartScreen).

## Pull requests

- Keep each PR focused on one change.
- Describe what changed, why, and how you tested it (Windows build, scope, summary result).
- Add an entry under *Unreleased* in `CHANGELOG.md`.

## Releasing (maintainers)

1. Update the version in `main.go`, `res/PerfPilot.rc` and `res/PerfPilot.manifest`, then run `scripts/make-resources.sh`.
2. Update `CHANGELOG.md`.
3. Tag and push: `git tag v1.2.1 && git push origin v1.2.1`. GitHub Actions builds both executables, computes checksums and publishes the release.
