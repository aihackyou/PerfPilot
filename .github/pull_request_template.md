## What does this change?

## Why?

## How was it tested?
- Windows build:
- Scope (current user / all users):
- Summary result:

## Checklist
- [ ] `gofmt -l .` prints nothing and `GOOS=windows go vet ./...` passes
- [ ] New or changed tweaks have an `Undo` (or an `UndoNote`), a realistic `Est` and a `Warning` if needed
- [ ] Logs use `[ok]`, `[!]` and `[-]` prefixes
- [ ] No essential services, networking, GPU or security features touched
- [ ] Tested in a VM
- [ ] `CHANGELOG.md` updated
