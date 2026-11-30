# Windows 7 build status

Target: Windows 7 using Go 1.20, the last Go toolchain line that officially supports Windows 7.

## Provider set on this branch

The configured providers are intentionally limited to:

- `openai`: official OpenAI Go SDK.
- `gemini`: Gemini Developer API adapter.
- `groq`: OpenAI-compatible endpoint using the OpenAI Go SDK.
- `agy`: launches the official Antigravity CLI in documented headless mode (`agy -p ... --output-format stream-json`).

The `agy` adapter delegates authentication, credential storage, model access, and agent tools to the installed Antigravity CLI. It does not read or extract OAuth tokens itself. The CLI reuses its cached sign-in; its settings live under the user's `.gemini/antigravity-cli/` directory. The `agy` executable must be installed separately and available on `PATH`, or configured with an explicit `apis.agy.command`.

There is no NVIDIA provider entry or NVIDIA-specific adapter in the source tree, so none was added. Other provider integrations and MCP support have been removed from this branch.

## Windows startup handling

- Non-interactive and utility commands avoid starting the interactive terminal UI.
- The Windows Actions workflow builds `mods.exe`, checks `--version` and `--dirs`, then runs a non-interactive request with no OpenAI key. The smoke test expects Mods to reach the missing-`OPENAI_API_KEY` error instead of failing during startup.
- The smoke test does not make a provider API request and does not verify an authenticated model response.

## Windows 7 build blockers

This branch is not a Go 1.20 build yet. The root module and remaining dependencies still require newer Go versions, including:

- Go 1.25 in the root `go.mod`.
- OpenAI Go SDK v1.12.0 (Go 1.21).
- modernc SQLite v1.46.1 (Go 1.24).
- `charmbracelet/x/editor` v0.2.0 and `charmbracelet/x/term` v0.2.2 (Go 1.24).
- `golang.org/x/sys` v0.38.0, `x/crypto` v0.43.0, `x/net` v0.46.0, and `x/text` v0.30.0 (Go 1.24).

Changing only the root `go` directive cannot make these modules Go 1.20-compatible.

## Provider implementation constraint

Keep provider-specific code as thin adapters around maintained upstream SDKs or official provider CLIs. Do not add replacement HTTP clients, SSE parsers, authentication flows, or provider protocols.

## Remaining work

1. Find Go 1.20-compatible versions of the remaining UI, storage, and OpenAI SDK dependencies, verifying that the existing adapter code still matches those versions.
2. Build with Go 1.20 for Windows and resolve actual compiler errors without hand-writing provider clients.
3. Verify the resulting executable on Windows 7. No Windows 7 binary has been produced or tested yet.
