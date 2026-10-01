# fig

A CLI for interacting with Figma's REST API.

## Install

### Option 1: Download Binary (Recommended - no dependencies required)

Download the latest binary for your platform from [GitHub Releases](https://github.com/takashimokobe/figma-cli-go/releases).

**macOS (Apple Silicon):**

```bash
# Download the arm64 .tar.gz file
cd ~/Downloads
tar -xzf figma-cli-go_Darwin_arm64.tar.gz
chmod +x fig
sudo mv fig /usr/local/bin/

# Verify installation
fig --version
```

**macOS (Intel):**

```bash
# Download the x86_64 .tar.gz file
cd ~/Downloads
tar -xzf figma-cli-go_Darwin_x86_64.tar.gz
chmod +x fig
sudo mv fig /usr/local/bin/

# Verify installation
fig --version
```

**Linux:**

```bash
# Download the appropriate .tar.gz for your architecture
cd ~/Downloads
tar -xzf figma-cli-go_Linux_*.tar.gz
chmod +x fig
sudo mv fig /usr/local/bin/

# Verify installation
fig --version
```

**Windows:**

1. Download the `figma-cli-go_Windows_x86_64.zip` file
2. Extract `fig.exe` to a folder (e.g., `C:\tools\fig\`)
3. Add the folder to your PATH:
   - Search "Environment Variables" in Start menu
   - Click "Path" under User variables → Edit
   - Add the folder containing `fig.exe` (e.g., `C:\tools\fig`)
   - Click OK to save
4. Open a new Command Prompt or PowerShell window
5. Verify: `fig --version`

### Option 2: Install with Go (requires Go 1.21+)

```bash
go install github.com/takashimokobe/figma-cli-go@latest
```

This installs to `$GOPATH/bin` or `$HOME/go/bin` (make sure it's in your PATH).

### Option 3: Build from Source (requires Go and Make)

```bash
git clone https://github.com/takashimokobe/figma-cli-go.git
cd figma-cli-go
make build
sudo make install  # Installs to /usr/local/bin
```

### Shell Completion (Optional but Recommended)

Enable tab completion for easier command discovery:

**Bash:**

```bash
# For current session
source <(fig completion bash)

# For all future sessions
fig completion bash > /etc/bash_completion.d/fig
# Or for user-only:
mkdir -p ~/.bash_completion.d
fig completion bash > ~/.bash_completion.d/fig
echo "source ~/.bash_completion.d/fig" >> ~/.bashrc
```

**Zsh:**

```bash
# For current session
source <(fig completion zsh)

# For all future sessions
fig completion zsh > "${fpath[1]}/_fig"
# Or manually:
mkdir -p ~/.zsh/completions
fig completion zsh > ~/.zsh/completions/_fig
echo "fpath=(~/.zsh/completions $fpath)" >> ~/.zshrc
echo "autoload -U compinit && compinit" >> ~/.zshrc
```

**Fish:**

```bash
# For current session
fig completion fish | source

# For all future sessions
mkdir -p ~/.config/fish/completions
fig completion fish > ~/.config/fish/completions/fig.fish
```

## Quick Start

### 1. Get Your Figma API Token

1. Go to [Figma Settings](https://www.figma.com/settings)
2. Scroll to "Personal access tokens"
3. Click "Create new token"
4. Give it a name (e.g., "CLI Tool")
5. Copy the token (starts with `figd_`)

### 2. Authenticate

```bash
fig auth login --token figd_your_token_here
# or
echo figd_your_token_here | fig auth login --with-token
# or
export FIGMA_TOKEN=figd_your_token_here
```

### 3. Verify Setup

```bash
# Check authentication status
fig auth status

# Get your user info
fig me

# Test with a file (replace with your file key)
fig file get YOUR_FILE_KEY
```

### 4. (Optional) Create Aliases

Make file access easier by creating aliases:

```bash
# Create an alias for a file
fig alias set mydesign https://www.figma.com/design/YOUR_FILE_KEY/Design-Name

# Use the alias (prefix with @)
fig file get @mydesign
```

## Workflows

Use `fig <command> --help` for flags. File keys, full Figma URLs, and `@aliases` all work where a file is required.

### Inspect a file

Check that you are logged in, then load metadata and optional catalogs.

```bash
fig doctor
fig file get "https://www.figma.com/design/<key>/Name"
fig file get <key> --components
fig file get <key> --styles
fig file get <key> --metrics
```

`--styles` lists name, type, and description. It does not export CSS, hex, or typography values.

### Open a selected layer

In Figma, Copy link to selection, then paste the URL. `?node-id=1-23` becomes `1:23`.

```bash
fig file nodes "https://www.figma.com/design/<key>/Name?node-id=1-23"
fig file nodes "https://www.figma.com/design/<key>/Name?node-id=1-23" --depth 2
fig image "https://www.figma.com/design/<key>/Name?node-id=1-23"
```

`file nodes --json` returns id, name, type, and children only. Fills, bound style ids, and typography are not included.

### Export assets

```bash
fig image <key> --ids "1:23,4:56"
fig image <key> --ids "1:23" --format png --scale 2
fig image <key> --components --dir ./icons
fig image <key> --components --dir ./icons --json
```

`--dir --json` writes files and prints a download manifest on stdout.

### Tokens (Enterprise)

```bash
fig variables local <key>
fig variables local <key> --json -o tokens.json
fig variables published <key>
```

### Comments

```bash
fig comments list <key>
fig comments add <key> --message "Please check spacing" --node-id "1:23"
fig comments delete <key> <comment-id>
```

### Team files

```bash
fig projects list <team-id>
fig projects files <project-id>
```

### Shortcuts

```bash
fig alias set mydesign "https://www.figma.com/design/<key>/Name"
fig file get @mydesign
fig alias list
```

### CI and scripts

```bash
export FIGMA_TOKEN=figd_your_token_here
fig file get <key> --json --no-spinner --no-color -o dist/file.json
```

Status lines, `Next:` hints, and the optional update notice go to stderr. Keep stdout for data.

## Using with AI agents

Treat `fig` as the Figma REST client for Cursor, Claude Code, or any agent that can run shell commands.

**Auth.** Set `FIGMA_TOKEN` in the agent environment. Do not put tokens in prompts or commit them. Run `fig doctor` first. Stop on 401 or 403; the client does not retry those.

**Machine output.** Always pass `--json` and `--no-spinner`. Parse stdout only. Ignore stderr (`Next:` hints, spinner, optional update notice).

**Start narrow.** Use `fig file get <key> --json` for name, version, and counts. For one screen, pass the user’s Copy-link URL or `--ids` plus `--depth`. Do not dump a whole file into context.

**Assets.** Download with `--dir` and read paths from the JSON manifest:

```bash
fig image "<url-or-key>" --ids "1:23" --dir ./exports --json --no-spinner
```

### Suggested loop

```bash
fig doctor --no-spinner
fig file get "<url-or-key>" --json --no-spinner
fig file nodes "<url>?node-id=1-23" --depth 2 --json --no-spinner
# if you need a screenshot:
fig image "<url>?node-id=1-23" --dir ./exports --json --no-spinner
```

**Limits.** The file, nodes, and images endpoints are rate-limited (about 10–30 requests per minute). Do not retry 401. `fig file get --styles` is a name catalog only. Node `--json` payloads do not include fills, bound style ids, or type details.

## Commands

```text
fig auth login|status|token|logout     Manage authentication
fig alias set|list|get|delete      Manage file aliases
fig file get|meta|nodes|versions   Get file information
fig file get --components|--styles Filter components or styles
fig image                          Export images from nodes
fig comments list|add|delete       Manage comments
fig projects list|files            List projects/files
fig variables local|published      Get variables
fig analytics                      Library analytics (Enterprise)
fig me                             Current user info
fig doctor                         Check that fig is ready to use
fig version                        Show version info
```

## Image Export Options

```text
--ids, -i         Comma-separated node IDs to export
--components      Export all components in the file
--format, -f      Image format: svg (default), png, jpg, pdf
--scale, -s       Scale factor: 1, 2, 4
--dir             Download images to directory
--limit, -l       Limit number of images (0 = all)
--svg-include-id  Include node ID in SVG output
```

## Global Options

All commands support:

- `--json` — JSON output
- `--markdown` — Markdown tables
- `--no-color` — Disable colors
- `--no-spinner` — Disable loading animation
- `--debug` — Enable debug logging (outputs to stderr)
- `-o, --output` — Save to file

## License

MIT
