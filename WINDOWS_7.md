# Windows 7 build status

Target: Windows 7 using the last Go toolchain line that officially supports it, Go 1.20.

## Changes on this branch

- Replaced the source uses of `slices`, `maps`, `iter`, and `strings.SplitSeq` with older standard-library equivalents.
- Replaced `sync.OnceValue` with a Go 1.20-compatible helper.
- Added Windows console capability detection. If the console rejects virtual-terminal input or output modes, the app selects its existing raw/non-interactive path and skips the interactive model picker.

The console fallback does not provide a native interactive TUI on Windows 7. It preserves the prompt/stdin CLI path.

## Why this is not a build yet

The current root `go.mod` still declares Go 1.25.0. Its dependency graph also includes modules that require newer Go versions, including:

- OpenAI Go SDK v1.12.0 (Go 1.21)
- MCP Go v0.45.0 (Go 1.23)
- Bubble Tea v1.3.10 and the current Charm UI stack (newer than Go 1.20)
- modernc SQLite v1.46.1 (Go 1.24)
- charmbracelet/x/editor v0.2.0 and charmbracelet/x/term v0.2.2 (Go 1.24)
- golang.org/x/sys v0.38.0 (Go 1.24)
- golang.org/x/sync v0.20.0 (Go 1.25)
- golang.org/x/crypto v0.43.0, x/net v0.46.0, and x/text v0.30.0 (Go 1.24)

Changing only the root `go` directive cannot make those modules Go 1.20-compatible.

## Provider implementation constraint

The Anthropic provider is intentionally excluded from this branch, along with its SDK dependency. Remaining provider integrations retain Mods' existing adapter architecture.


Do not write replacement provider clients or protocols to make Windows 7 compile. No custom HTTP/SSE handling, provider authentication flows, request protocols, or copied SDK implementations.

Keep the existing Mods provider architecture:

- Provider-specific adapters live under `internal/<provider>`.
- Adapters translate between Mods' shared request/message/stream types and a maintained upstream provider SDK.
- The SDK owns provider transport, authentication and protocol details. Mods code is limited to the integration layer.

Use compatible versions of those upstream SDKs where they exist. If a provider has no usable Go 1.20-compatible SDK, do not invent a replacement implementation. Treat that provider as a documented Windows 7 limitation until a supported SDK path exists.

An Antigravity provider is a possible future addition, not a reason to build a bespoke provider stack. It must follow the same Mods adapter pattern and rely on a supported upstream client/SDK for the underlying service.

## Remaining work

1. Establish a Go 1.20-compatible dependency set for the UI, storage, and existing provider SDKs. Keep the main build configuration separate.
2. Check whether a compatible upstream MCP SDK version exists. If not, document MCP as unavailable in the Windows 7 build rather than writing a custom MCP client.
3. Build with Go 1.20 for Windows and resolve actual compiler errors without replacing provider SDKs with hand-written clients.
4. Verify the executable and console fallback on Windows 7. No Windows 7 binary has been produced or tested yet.
