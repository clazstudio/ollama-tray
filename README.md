# Ollama Tray Icon

Simple linux app that creates tray icon applet for [ollama cli](https://docs.ollama.com/cli) with features:

- Service status: active/stopped, enabled/disabled (systemctl)
- Enable, disable, start, stop and restart service (systemctl)
- Launch ollama CLI (`ollama launch` in terminal) on left click
- Show list of all and running models with VRAM usage info
- Run and stop models (`ollama run model` and `ollama stop model`)
- Configurable: ollama service name, rest api url, ollama binary name, terminal and poll interval

Tray icon meaning:

- Red dot - ollama service is stopped
- Green dot - some models are running
- Normal icon - service is active, but no models running

## Installation

### One-liner (recommended)

```sh
curl -fsSL https://raw.githubusercontent.com/clazstudio/ollama-tray/main/install.sh | sh
```

Installs the latest release binary to `~/.local/bin/ollama-tray` and optionally sets up autostart.

**Options via environment variables:**

```sh
# Custom install directory
INSTALL_DIR=/usr/local/bin curl -fsSL https://raw.githubusercontent.com/clazstudio/ollama-tray/main/install.sh | sh

# Enable autostart without prompt
AUTOSTART=1 curl -fsSL https://raw.githubusercontent.com/clazstudio/ollama-tray/main/install.sh | sh
```

### Manual

1. Download binary from [Releases](https://github.com/clazstudio/ollama-tray/releases/latest)
2. `chmod +x ollama-tray` and move it somewhere in your `$PATH`
3. Optionally copy `static/ollama-tray.desktop` to `~/.config/autostart` and update the `Exec` path

Example `Exec` value to use `konsole` and a 10-second poll interval:

```sh
TERMINAL=konsole ~/.local/bin/ollama-tray -poll 10
```

Use `ollama-tray --help` for all options.

## Building

```sh
go build -o ollama-tray
```
