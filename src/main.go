package main

import (
	"flag"
	"fmt"
	"reflect"
	"time"

	"github.com/energye/systray"
	"golang.design/x/clipboard"
)

type Config struct {
	Url          string
	ServiceName  string
	TerminalArg  string
	Binary       string
	PollInterval int
}

type Status struct {
	Active        bool
	Enabled       bool
	Version       string
	AllModels     []OllamaModel
	RunningModels []OllamaModel
	UsedVram      uint64
}

var AppConfig Config
var AppStatus Status

var prevAppStatus Status
var pollTicker *time.Ticker

func main() {
	flag.StringVar(&AppConfig.Url, "api", "http://localhost:11434", "ollama api url")
	flag.StringVar(&AppConfig.ServiceName, "service", "ollama.service", "systemd service name")
	flag.StringVar(&AppConfig.Binary, "cli", "ollama", "ollama cli binary")
	flag.IntVar(&AppConfig.PollInterval, "poll", 5, "poll interval in seconds")
	flag.StringVar(&AppConfig.TerminalArg, "term", "-e", "terminal argument to pass command")
	flag.Parse()
	fmt.Printf("Config: %+v\n", AppConfig)

	InitTerminal()

	err := clipboard.Init()
	if err != nil {
		panic(err)
	}

	systray.Run(onReady, onExit)
}

func fetchAppStatus() (Status, error) {
	var err error
	var status Status
	status.Enabled = false
	status.Active = false
	status.AllModels = []OllamaModel{}
	status.RunningModels = []OllamaModel{}
	status.UsedVram = 0

	status.Enabled, err = OllamaGetEnabled()
	if err != nil {
		return status, err
	}
	status.Active, err = OllamaGetActive()
	if err != nil {
		return status, err
	}

	if !status.Active {
		return status, nil
	}

	status.Version, err = OllamaGetVersion()
	if err != nil {
		status.Active = false
		return status, err
	}
	status.AllModels, err = OllamaGetAllModels()
	if err != nil {
		return status, err
	}
	if len(status.AllModels) != 0 {
		status.RunningModels, err = OllamaGetRunningModels()
		if err != nil {
			return status, err
		}
		for _, model := range status.RunningModels {
			status.UsedVram += model.SizeVram
		}
	}

	return status, nil
}

func RunStatusPoll() {
	pollTicker.Reset(time.Duration(AppConfig.PollInterval) * time.Second)
	time.Sleep(500 * time.Millisecond)
	pollStatusTick()
}

func pollStatusTick() {
	var err error
	prevAppStatus = AppStatus
	AppStatus, err = fetchAppStatus()
	if err != nil {
		fmt.Printf("Unable to update Ollama status: %v\n", err)
	}
	if !reflect.DeepEqual(prevAppStatus, AppStatus) {
		BuildMenu()
	}
}

func onReady() {
	systray.SetTitle("Ollama")
	systray.SetOnClick(func(menu systray.IMenu) {
		OllamaLaunch()
	})
	pollTicker = time.NewTicker(time.Duration(AppConfig.PollInterval) * time.Second)
	pollStatusTick()
	for range pollTicker.C {
		pollStatusTick()
	}
	pollTicker.Stop()
}

func onExit() {
	fmt.Printf("Quit\n")
	pollTicker.Stop()
}
