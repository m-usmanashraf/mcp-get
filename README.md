<div align="center">

# mcp-get

**Install any MCP server with one command.**

The package manager for Model Context Protocol servers. Think `apt-get`, but for MCP.

[![Go Report Card](https://goreportcard.com/badge/github.com/m-usmanashraf/mcp-get)](https://goreportcard.com/report/github.com/m-usmanashraf/mcp-get)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![GitHub stars](https://img.shields.io/github/stars/m-usmanashraf/mcp-get?style=social)](https://github.com/m-usmanashraf/mcp-get)



</div>

---

## Why?

Installing an MCP server today means: find the package name, locate `claude_desktop_config.json` in an OS-specific hidden folder, hand-edit JSON without breaking it, restart Claude Desktop, hope you didn't miss a comma.

`mcp-get` reduces that to:

```bash
mcp-get install filesystem
```

That's it. Cross-platform. Safe (auto-backups). No JSON editing. No looking up paths.

## Install

### macOS & Linux (one-liner)

```bash
curl -fsSL https://raw.githubusercontent.com/m-usmanashraf/mcp-get/main/install.sh | sh
```

### Manual (any platform)

Grab the binary for your OS from [Releases](https://github.com/m-usmanashraf/mcp-get/releases), unzip, and move it somewhere on your `$PATH`:

```bash
sudo mv mcp-get /usr/local/bin/
```

### From source (requires Go 1.21+)

```bash
go install github.com/m-usmanashraf/mcp-get@latest
```

## Usage

### Search the registry

```bash
mcp-get search browser
```
```
Found 2 server(s) matching "browser":

  playwright
    Browser automation via Playwright. Let the LLM click, type, and verify pages in a real browser.
    Install: mcp-get install playwright

  puppeteer
    Browser automation via Puppeteer. Alternative to Playwright, uses Chrome DevTools Protocol.
    Install: mcp-get install puppeteer
```

### Browse everything available

```bash
mcp-get list --available
```

### Install a server

```bash
mcp-get install memory
```
```
📦 Installing memory...
   Persistent memory using a local knowledge graph. Gives your LLM long-term memory across chats.

✅ Successfully installed memory
   Config: /Users/you/Library/Application Support/Claude/claude_desktop_config.json

💡 Restart Claude Desktop for the changes to take effect.
```

### See what you have installed

```bash
mcp-get list
```

### Remove a server

```bash
mcp-get remove memory
# aliases: mcp-get rm memory  |  mcp-get uninstall memory
```

## Supported MCP clients

| Client | Status |
|--------|--------|
| Claude Desktop | ✅ Supported |
| Cursor | 🔜 Coming soon |
| Cline | 🔜 Coming soon |
| Continue | 🔜 Coming soon |

Want to help add another client? See [Contributing](#contributing) — the architecture is designed for this.

## Available servers

`mcp-get` ships with a growing registry of curated MCP servers, including all seven official Anthropic reference servers plus popular community picks like Context7, Playwright, and Notion.

Run `mcp-get list --available` to see the current list, or browse [the registry](https://github.com/m-usmanashraf/mcp-get-registry).

> **Note:** A few servers in the registry (like `puppeteer` and `sqlite`) point to packages Anthropic moved to their archived-servers repo. They still work — the npm packages haven't been removed — but they're no longer actively maintained. They're included for backward compatibility; use with awareness.

## Safety

Every install and remove creates a timestamped backup of your config before touching it:

```
claude_desktop_config.json
claude_desktop_config.json.backup-20260827-164611
claude_desktop_config.json.backup-20260827-165024
```

If anything ever goes wrong, roll back with `cp`. Your existing config is never destroyed.

## How it works

`mcp-get` is a small Go CLI (single static binary, ~8MB, no runtime dependencies) that:

1. Fetches a JSON registry from [mcp-get-registry](https://github.com/m-usmanashraf/mcp-get-registry) over HTTPS
2. Detects your OS and finds Claude Desktop's config file
3. Backs up the current config, then safely merges in the new server entry
4. Tells you to restart Claude Desktop

The registry is a separate public repo. Anyone can PR new MCP servers — no CLI update needed for the change to reach every user.

## Contributing

There are three great ways to help:

**Add an MCP server to the registry** — Open a PR against [mcp-get-registry](https://github.com/m-usmanashraf/mcp-get-registry) adding one JSON entry. The README there walks you through it.

**Add support for another MCP client** — Cursor, Cline, and Continue are all high-value additions. The `internal/config/paths.go` and `internal/client/` packages are designed to make this straightforward.

**Report a bug or request a feature** — Open an [issue](https://github.com/m-usmanashraf/mcp-get/issues).

## Roadmap

- [ ] Cursor support
- [ ] Cline support
- [ ] Continue support
- [ ] Interactive setup for servers that need config (API keys, paths)
- [ ] `mcp-get update` to refresh the local registry cache
- [ ] Homebrew tap for `brew install mcp-get`
- [ ] Fuzzy search in `mcp-get search`

## License

MIT © 2026 [m-usmanashraf](https://github.com/m-usmanashraf)

---

<div align="center">

**If `mcp-get` saved you time, please ⭐ the repo — it's the biggest thing you can do to support the project.**

</div>