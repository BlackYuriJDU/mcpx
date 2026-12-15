# Install and try mcpx

You can run `mcpx scan` without installing anything permanent and without piping a script into your shell. Pick the first line that fits your machine.

## Try it without installing

| You have | Command | Notes |
|---|---|---|
| Go 1.26 or newer | `go run github.com/rohitgollarahalli/mcpx/cmd/mcpx@latest scan` | Downloads and builds from the Go module proxy, runs once, leaves nothing on your PATH. The first run compiles, so it takes a little while. |
| Docker | `docker run --rm ghcr.io/rohitgollarahalli/mcpx:0.4.0 scan /cfg/mcp.json` (with a mount, see below) | Image is linux/amd64 and linux/arm64. Limited, see below. |
| Homebrew | `brew install rohitgollarahalli/tap/mcpx` | Not available yet: the tap repository does not exist. See [Homebrew](#homebrew). |

`go run ...@latest scan` with no path looks for the client configs of Claude Desktop, Claude Code, Cursor, VS Code, Windsurf, Gemini CLI and Cline. If it finds none it says so and exits with status 2; pass a config file explicitly in that case.

### Docker, and what it cannot see

The release workflow publishes the image to `ghcr.io/rohitgollarahalli/mcpx` on every release tag, with tags `0.2.0`, `0.3.0`, `0.4.0` and `latest`. The image entrypoint is `mcpx`, so everything after the image name is a normal `mcpx` argument.

Mount a client config read-only and pass its path inside the container:

```bash
# Linux (Cursor shown; use the path of any client config)
docker run --rm -v "$HOME/.cursor/mcp.json:/cfg/mcp.json:ro" \
  ghcr.io/rohitgollarahalli/mcpx:0.4.0 scan /cfg/mcp.json

# macOS: same command; Claude Desktop's file is
#   "$HOME/Library/Application Support/Claude/claude_desktop_config.json"
```

Know the limits before you rely on it:

- The container only sees the files you mount. It does not discover your client configs by itself.
- The image is a minimal distroless image. It has no `npx`, `uvx`, `node` or `python`, so a stdio server that your client starts with one of them cannot start inside the container, and `mcpx scan` exits with status 2 for it rather than reporting it as clean. The container can scan servers that need only the network (http and SSE), and config-level checks that do not need to start the server.
- To scan stdio servers the way your client starts them, run `mcpx` on the host (Go, Homebrew or the install script).

This Docker route has not been run on a machine with Docker by the author of this page. Please open an issue if it does not behave as described.

## Install

### Install script (Linux, macOS)

```bash
curl -fsSL https://raw.githubusercontent.com/rohitgollarahalli/mcpx/main/install.sh | sh
```

If you would rather read it first, download `install.sh`, read it, then run `sh install.sh`. It downloads the release archive for your system, checks its SHA-256 against the release's `checksums.txt`, and installs `mcpx` to `~/.local/bin`. When it finishes it tells you what to run next: `mcpx scan` if `~/.local/bin` is on your PATH, otherwise the full path to the binary and the line to add to your PATH.

| Variable | Meaning |
|---|---|
| `MCPX_VERSION` | Release to install, such as `v0.4.0`. Default: the latest. |
| `INSTALL_DIR` | Where to put the binary. Default: `~/.local/bin`. |

### Homebrew

The formula is in this repository at [`packaging/homebrew/mcpx.rb`](../packaging/homebrew/mcpx.rb), filled in with the real v0.4.0 checksums. Homebrew installs from a tap, which is a separate GitHub repository, and that repository has not been created yet, so `brew install` does not work today. (Recent Homebrew versions also refuse to install a formula from a loose file, so there is no workaround from this repository.) Use one of the other routes for now.

For the maintainer, to publish the tap: create the public repository `rohitgollarahalli/homebrew-tap`, copy the formula to `Formula/mcpx.rb`, and commit. Users then run `brew install rohitgollarahalli/tap/mcpx`. After each release, update `version` and the four `sha256` lines from that release's `checksums.txt`. The `brews:` section in `.goreleaser.yaml` can do this automatically once the tap exists and the release workflow has a token with write access to it.

### Prebuilt binaries

Download the archive for your system from [Releases](https://github.com/rohitgollarahalli/mcpx/releases) (Linux, macOS, Windows; amd64 and arm64) and check it against `checksums.txt`. Release archives are signed; see [SECURITY.md](../SECURITY.md#verifying-a-release).

### Go

```bash
go install github.com/rohitgollarahalli/mcpx/cmd/mcpx@latest
```

This puts `mcpx` in `$(go env GOPATH)/bin`, which must be on your PATH.

### Docker (the gateway)

```bash
docker run -p 8080:8080 -v "$PWD/mcpx.yaml:/etc/mcpx/mcpx.yaml" ghcr.io/rohitgollarahalli/mcpx
```

The image runs as a non-root user (uid 65532), so the mounted config must be world-readable (`chmod 644 mcpx.yaml`). Inside the container `localhost` is the container itself, so point backend URLs at hosts it can reach.

### From source

```bash
git clone https://github.com/rohitgollarahalli/mcpx && cd mcpx
go build -o mcpx ./cmd/mcpx
```
