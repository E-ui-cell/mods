# Windows 7 release

Target: Windows 7 SP1, x64 and x86, built with Go 1.20.14. Go 1.20 is the last Go release line that supports Windows 7.

## Included providers

- `openai`: OpenAI-compatible Chat Completions through the Go SDK `github.com/sashabaranov/go-openai v1.27.1`. This is a maintained community SDK, not OpenAI's official `openai-go` SDK; the latter requires Go 1.21 or later.
- `groq`: Groq's OpenAI-compatible endpoint through the same SDK.
- `gemini`: retained Mods Gemini API adapter.
- `agy`: delegates requests to the separately installed official Antigravity CLI using its headless stream-json mode. Mods does not implement Antigravity OAuth or token handling.

There is no NVIDIA provider implementation in the source tree, so none is included.

**Antigravity limitation:** Google's current Antigravity installer documents Windows 10/11, not Windows 7. The `agy` adapter remains in the binary, but an officially supported Antigravity CLI installation is not available on Windows 7.

## Build and release workflow

The Windows workflow uses Go 1.20.14, runs `go mod tidy`, builds and tests the project, and performs a startup smoke test on a current Windows Server runner. It then creates two self-contained executable packages:

- `mods-win7-amd64.zip`
- `mods-win7-386.zip`

The workflow artifact is named `mods-windows7-go1.20.14`. Pushing a tag matching `win7-v*` also publishes a GitHub Release with both ZIP packages.

The smoke test verifies that Mods starts, prints its version and paths, and reaches the expected missing-`OPENAI_API_KEY` response in non-interactive mode. It does not make a provider request and does not constitute a runtime test on Windows 7 itself.

## Compatibility choices

- Provider list reduced to OpenAI, Groq, Gemini, and Antigravity.
- Anthropic, Cohere, Ollama, MCP, Azure OpenAI and other provider integrations are excluded.
- OpenAI's official Go SDK currently requires newer Go than 1.20. This Windows 7 build uses the compatible community Go SDK rather than a hand-written HTTP implementation.
- The existing Gemini adapter is retained; no new Gemini authentication or transport implementation is added.
- The binary is built with `CGO_ENABLED=0` to avoid a separate C runtime dependency.

## Verification status

A Go 1.20.14 build is configured in GitHub Actions. The resulting artifact must be downloaded and tested on an actual Windows 7 SP1 machine before claiming Windows 7 runtime compatibility. The current Actions runner is newer Windows Server, not Windows 7.
