package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/fuguohong1024/systemctl"
)

var terminals = []string{os.Getenv("TERMINAL"),
	"x-terminal-emulator", "mate-terminal", "gnome-terminal", "terminator",
	"xfce4-terminal", "urxvt", "rxvt", "termit", "Eterm", "aterm",
	"uxterm", "xterm", "roxterm", "termite", "lxterminal", "terminology",
	"st", "qterminal", "lilyterm", "tilix", "terminix", "konsole",
	"kitty", "guake", "tilda", "alacritty", "hyper", "wezterm", "rio", "ghostty",
}

var foundTerminal string
var options = systemctl.Options{UserMode: false}
var timeout = 5 * time.Second

func InitTerminal() {
	for _, term := range terminals {
		if term == "" {
			continue
		}
		if _, err := exec.LookPath(term); err == nil {
			fmt.Printf("Found terminal: %s %s\n", term, AppConfig.TerminalArg)
			foundTerminal = term
			return
		}
	}
	panic("terminal emulator not found, specify using TERMINAL env variable")
}

func runTerminal(args ...string) error {
	cmd := exec.Command(foundTerminal, append([]string{AppConfig.TerminalArg}, args...)...)
	return cmd.Run()
}

func SendNotify(title string, body string) {
	exec.Command("notify-send", "-a", "Ollama", title, body)
}

func OllamaLaunch() error {
	return runTerminal(AppConfig.Binary, "launch")
}

func OllamaRunModel(model string) error {
	return runTerminal(AppConfig.Binary, "run", model)
}

func OllamaStopModel(model string) error {
	cmd := exec.Command(AppConfig.Binary, "stop", model)
	if cmd.Err != nil {
		fmt.Printf("Unable to exec: %s\n stop %s", AppConfig.Binary, model)
	}
	return cmd.Run()
}

func OllamaGetEnabled() (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return systemctl.IsEnabled(ctx, AppConfig.ServiceName, options)
}

func OllamaGetActive() (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return systemctl.IsActive(ctx, AppConfig.ServiceName, options)
}

func OllamaRestart() error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return systemctl.Restart(ctx, AppConfig.ServiceName, options)
}

func OllamaSetEnabled(enabled bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if enabled {
		return systemctl.Enable(ctx, AppConfig.ServiceName, options)
	} else {
		return systemctl.Disable(ctx, AppConfig.ServiceName, options)
	}
}

func OllamaSetActive(active bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if active {
		return systemctl.Start(ctx, AppConfig.ServiceName, options)
	} else {
		return systemctl.Stop(ctx, AppConfig.ServiceName, options)
	}
}
