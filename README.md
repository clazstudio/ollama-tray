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

1. Build or download binary from Releases
2. Copy binary `ollama-tray` somewhere, make it executable `chmod +x ollama-tray`
3. Copy `static/ollama-tray.desktop` to `~/.config/autostart` (optional)
4. Edit `Exec` inside `~/.config/autostart/ollama-tray.desktop` for your preferences and binary path

Example for `Exec` value to use `konsole` for launching ollama and 10 seconds poll interval

```sh
TERMINAL=konsole ~/.local/bin/ollama-tray -poll 10
```

use `ollama-tray --help` for more properties

## Building

```sh
go build -o ollama-tray
```

## TODO

- [ ] install script?
