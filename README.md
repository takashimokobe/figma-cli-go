# fig

A CLI for interacting with Figma's REST API.

## Install

### Download Binary (no dependencies required)

Download the latest binary for your platform from [Releases](https://github.com/takashimokobe/figma-cli-go/releases).

**macOS:**

```bash
# 1. Download and extract the .tar.gz for your Mac (arm64 for Apple Silicon, x86_64 for Intel)
# 2. Open Terminal and run these commands:
cd ~/Downloads
chmod +x fig
sudo mv fig /usr/local/bin/

# 3. Verify it works:
fig --version
```

**Linux:**

```bash
cd ~/Downloads
chmod +x fig
sudo mv fig /usr/local/bin/
fig --version
```

**Windows:**

1. Download the `.zip` file for Windows
2. Extract `fig.exe` to a folder (e.g., `C:\tools\`)
3. Double-click `fig.exe` to run, or open Command Prompt in that folder and type `fig`

> **Tip:** To run `fig` from anywhere on Windows, search "Environment Variables" in Start, click "Path" under User variables, click Edit, and add the folder containing `fig.exe`.

### With Go (requires Go installed)

```bash
go install github.com/takashimokobe/figma-cli-go@latest
```

### From Source (requires Go and Make)

```bash
git clone https://github.com/takashimokobe/figma-cli-go.git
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

# Get file info as JSON
fig file get <file-key-or-url> --json -o dist/file.json

# Export images by node ID
fig image <file-key> --ids "1:23,4:56"

# Export all components from a file
fig image <file-key> --components

# Export components and download to directory
fig image <file-key> --components --dir ./icons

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
fig image                    Export images from nodes
fig comments list|add|del    Manage comments
fig projects list|files      List projects/files
fig variables local|pub      Get variables
fig analytics                Library analytics (Enterprise)
fig me                       Current user info
fig version                  Show version info
```

## Image Export Options

```text
--ids, -i         Comma-separated node IDs to export
--components      Export all components in the file
--format, -f      Image format: svg (default), png, jpg, pdf
--scale, -s       Scale factor: 1, 2, 4
--dir, -d         Download images to directory
--limit, -l       Limit number of images (0 = all)
--svg-include-id  Include node ID in SVG output
```

## Global Options

All commands support:

- `--json` — JSON output
- `--no-color` — Disable colors
- `--no-spinner` — Disable loading animation
- `-o, --output` — Save to file

## License

MIT
