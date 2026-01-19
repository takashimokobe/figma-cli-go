# fig

A CLI built with Go. Use it interact with and pull from Figma's REST api.

## Install

```bash
git clone https://github.com/your-username/figma-cli-go.git
cd figma-cli-go
make build && make install
```

## Setup

Get a [Figma API token](https://www.figma.com/settings) and authenticate:

```bash
fig auth set --token figd_your_token_here
```

## Usage

```bash
# Get file info
fig file get <file-key-or-url>

# Get file info as json
fig file get <file-key-or-url> --json -o dist/file.json

# Export images
fig image <file-key> --ids "1:23"

# List comments
fig comments list <file-key>

# Create aliases for files
fig alias set myfile "https://www.figma.com/design/..."
fig file get myfile
```

## Commands

```text
fig auth set|status|logout   Manage authentication
fig alias set|list|get|del   Manage file aliases
fig file get|meta|nodes      Get file information
fig image                    Export images
fig comments list|add|del    Manage comments
fig projects list|files      List projects/files
fig variables local|pub      Get variables
fig me                       Current user info
```

## Options

All commands support:

- `--json` — JSON output
- `--no-color` — Disable colors
- `--no-spinner` — Disable loading animation
- `-o, --output` — Save to file

## License

MIT
