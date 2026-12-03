# Security policy

## Supported versions

Only the latest release receives fixes.

## Reporting a vulnerability

Please **do not open a public issue** for security problems. Report them privately through GitHub: **Security → Report a vulnerability** on this repository.

Include the PerfPilot version, your Windows build, steps to reproduce and the impact. You should get a reply within 7 days.

## Getting PerfPilot safely

- Download only from this repository's [Releases](../../releases) page.
- Check the file against `SHA256SUMS.txt` (`Get-FileHash .\PerfPilot.exe`).
- PerfPilot never downloads or runs code from the internet, and it sends no data anywhere. Copies that behave otherwise are not official.
