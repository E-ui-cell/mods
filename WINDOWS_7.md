# Windows 7 build status

Target: Windows 7 using the last Go toolchain line that officially supports it, Go 1.20.

## Changes on this branch

- Replaced the source uses of `slices`, `maps`, `iter`, and `strings.SplitSeq` with older standard-library equivalents.
- Replaced `sync.OnceValue` with a Go 1.20-compatible helper.
- Added Windows console capability detection. If the console rejects virtual-terminal input or output modes, the app selects its existing raw/non-interactive path and skips the interactive model picker.

The console fallback does not provide a native interactive TUI on Windows 7. It preserves the prompt/stdin CLI path.

## Why this is not a build yet

The current root `go.mod` still declares Go 1.25.0. Its dependency graph also includes modules that require newer Go versions, including:

- Anthropic SDK v1.26.0 (Go 1.23)
- OpenAI Go SDK v1.12.0 (Go 1.21)
- MCP Go v0.45.0 (Go 1.23)
- Bubble Tea v1.3.10 and the current Charm UI stack (newer than Go 1.20)
- modernc SQLite v1.46.1 (Go 1.24)
- charmbracelet/x/editor v0.2.0 and charmbracelet/x/term v0.2.2 (Go 1.24)
- golang.org/x/sys v0.38.0 (Go 1.24)
- golang.org/x/sync v0.20.0 (Go 1.25)
- golang.org/x/crypto v0.43.0, x/net v0.46.0, and x/text v0.30.0 (Go 1.24)

Changing only the root `go` directive cannot make those modules Go 1.20-compatible.

## Remaining work

1. Add a separate Go 1.20 module file for the Windows 7 build, based on the compatible dependency set used by upstream Mods v1.5.0.
2. Backport or replace the newer provider SDK integrations. MCP support will need to be backported or excluded from the Windows 7 build.
3. Build with Go 1.20 for Windows and resolve actual compiler errors.
4. Verify the executable and console fallback on Windows 7. No Windows 7 binary has been produced or tested yet.
