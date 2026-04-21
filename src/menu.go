package main

import (
	"fmt"

	"github.com/dustin/go-humanize"
	"github.com/energye/systray"
	"golang.design/x/clipboard"

	"klazarev.com/x/ollama-tray/static"
)

func buildRunningModelMenu(model OllamaModel) {
	size := humanize.Bytes(model.Size)
	var usage = "100% GPU"
	if model.Size != model.SizeVram {
		var gpu = (float64(model.SizeVram) / float64(model.Size)) * 100.0
		usage = fmt.Sprintf("%.f%%/%.f%% CPU/GPU", 100.0-gpu, gpu)
	}

	status := fmt.Sprintf("%s | Context: %d", usage, model.ContextLength)

	mModel := systray.AddMenuItem(fmt.Sprintf("%s (%s)", model.Name, size), status)
	mModel.Click(func() {
		OllamaRunModel(model.Name)
	})

	mStatus := mModel.AddSubMenuItem(status, status)
	mStatus.Disable()

	mCopy := mModel.AddSubMenuItem("Copy model name", "")
	mCopy.Click(func() {
		clipboard.Write(clipboard.FmtText, []byte(model.Name))
	})

	mChat := mModel.AddSubMenuItem("Open chat", "")
	mChat.Click(func() {
		OllamaRunModel(model.Name)
	})

	mStop := mModel.AddSubMenuItem("Stop model", "")
	mStop.Click(func() {
		OllamaStopModel(model.Name)
		RunStatusPoll()
	})
}

func updateStatusIcon() {
	tooltip := "Status: Stopped"
	if AppStatus.Active {
		activeCount := len(AppStatus.RunningModels)
		if activeCount == 0 {
			tooltip = fmt.Sprintf("Status: Running\nVersion: %s", AppStatus.Version)
		} else {
			usedSize := humanize.Bytes(AppStatus.UsedVram)
			tooltip = fmt.Sprintf("Status: Running (%d)\nUsed VRAM: %s\nVersion: %s", activeCount, usedSize, AppStatus.Version)
		}
	}
	systray.SetTooltip(tooltip)

	if !AppStatus.Active {
		systray.SetIcon(static.IconInactive)
		return
	}
	if len(AppStatus.RunningModels) != 0 {
		systray.SetIcon(static.IconRunning)
		return
	}
	systray.SetIcon(static.IconDefault)
}

func BuildMenu() {
	systray.ResetMenu()
	systray.CreateMenu()
	updateStatusIcon()

	for _, model := range AppStatus.RunningModels {
		buildRunningModelMenu(model)
	}
	if len(AppStatus.RunningModels) != 0 {
		systray.AddSeparator()
	}

	mModels := systray.AddMenuItem("Run model...", "Open model chat in terminal")
	if len(AppStatus.AllModels) == 0 {
		mModels.Disable()
	}
	for _, model := range AppStatus.AllModels {
		size := humanize.Bytes(model.Size)
		mModel := mModels.AddSubMenuItem(fmt.Sprintf("%s (%s)", model.Name, size), "")
		mModel.Click(func() {
			OllamaRunModel(model.Name)
		})
	}

	systray.AddSeparator()

	mEnabled := systray.AddMenuItemCheckbox("Autostart", "Enable or disabled ollama service", AppStatus.Enabled)
	mEnabled.Click(func() {
		err := OllamaSetEnabled(!mEnabled.Checked())
		if err == nil {
			RunStatusPoll()
			return
		}
		if mEnabled.Checked() {
			mEnabled.Check()
		} else {
			mEnabled.Uncheck()
		}
	})

	if AppStatus.Active {
		mRestart := systray.AddMenuItem("Restart", "Restart ollama service")
		mRestart.Click(func() {
			OllamaRestart()
		})

		mStop := systray.AddMenuItem("Stop", "Stop ollama service")
		mStop.Click(func() {
			err := OllamaSetActive(false)
			if err == nil {
				RunStatusPoll()
			}
		})
	} else {
		mStart := systray.AddMenuItem("Start", "Start ollama service")
		mStart.Click(func() {
			err := OllamaSetActive(true)
			if err == nil {
				RunStatusPoll()
			}
		})
	}

	systray.AddSeparator()

	mQuit := systray.AddMenuItem("Quit", "Hide tray icon")
	mQuit.Click(func() {
		systray.Quit()
	})
}
