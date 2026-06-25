# chat-grove

A CLI tool for systematically exploring a single topic in depth through
conversation with an AI. Its lazygit-style full-screen TUI records the flow of
your conversation as a knowledge tree in real time, and lets you export it as a
Markdown study note.

> _Screenshot / asciinema placeholder — not recorded yet_

## Features

- BYOK (bring your own key) for AI providers (Anthropic Claude / OpenAI /
  Google Gemini / Ollama and other OpenAI-compatible endpoints)
- API keys are stored in the OS keychain (falling back to
  `~/.config/chat-grove/config.json`)
- Grow your knowledge structurally with tree operations (`/dive` / `/branch` /
  `/up` / `/goto` / `/delete`, etc.)
- Automatic background summarization when leaving a node (can be turned off with
  `summary.auto`)
- The AI automatically names the session title on the first turn
- Markdown export (`chatgrove export <id>`)

## Installation

### Homebrew

```bash
brew install issy20/tap/chat-grove
```

### npm

```bash
npm install -g chat-grove
```

### GitHub Releases (direct binary distribution)

Download the binary for your platform from the
[Releases page](https://github.com/issy20/chat-grove/releases) and place it
somewhere on your `PATH`.

Supported platforms: macOS (arm64 / amd64), Linux (amd64), Windows (amd64)

## Setup

```bash
# Select a provider
chatgrove config set provider claude

# Set the API key (stored in the OS keychain)
chatgrove config set apikey.claude sk-ant-xxxxxxxxxxxx

# Verify that the API key is valid
chatgrove config verify apikey.claude
```

Check your configuration:

```bash
chatgrove config get
```

## Quick Start

```bash
# Start a new session in the TUI
chatgrove new

# List existing sessions
chatgrove sessions

# Resume an existing session (most recent if no argument is given)
chatgrove open
chatgrove open 2026-05-13_abc12345

# Export to Markdown
chatgrove export 2026-05-13_abc12345 > notes.md
```

## Version Information

```bash
chatgrove version            # e.g. 1.2.3
chatgrove version --verbose  # version / commit / built / Go / OS/Arch
chatgrove update             # check for a new version and show update guidance
```

## Update Notifications

On startup, chat-grove asynchronously checks GitHub Releases in the background
(cached for 24h). If a newer version is available, it displays a one-line banner
on stderr at the next startup.

To disable: `export CHATGROVE_NO_UPDATE_CHECK=1`

## For Developers

```bash
make build         # build bin/chatgrove
make test          # go test -race -cover ./...
make release VERSION=1.2.3  # cross-compile binaries for 4 OS/ARCH into dist/
make checksums     # generate dist/SHA256SUMS
```

See [`SPECIFICATION.md`](./SPECIFICATION.md) for the detailed specification.

## License

MIT
