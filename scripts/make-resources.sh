#!/usr/bin/env bash
# Regenerate rsrc_windows_*.syso (icon, header bitmap, version info, manifest)
# from the files in res/. Needs llvm-rc and llvm-cvtres (package: llvm).
# Run this after changing anything in res/, then commit the .syso files.
set -euo pipefail
cd "$(dirname "$0")/../res"

llvm-rc /nologo /fo PerfPilot.res PerfPilot.rc
llvm-cvtres /machine:x64   /out:../rsrc_windows_amd64.syso PerfPilot.res
llvm-cvtres /machine:arm64 /out:../rsrc_windows_arm64.syso PerfPilot.res
rm -f PerfPilot.res
echo "Updated rsrc_windows_amd64.syso and rsrc_windows_arm64.syso"
