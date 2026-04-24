package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type OllamaModel struct {
	Name          string `json:"name"`
	Size          uint64 `json:"size"`
	SizeVram      uint64 `json:"size_vram"`
	ContextLength uint64 `json:"context_length"`
}

type ollamaModels struct {
	Models []OllamaModel `json:"models"`
}

type ollamaVersion struct {
	Version string `json:"version"`
}

var client = http.Client{Timeout: time.Duration(5) * time.Second}

func callOllamaApi(prefix string) (*http.Response, error) {
	res, err := client.Get(AppConfig.Url + prefix)
	if err == nil && res.StatusCode != http.StatusOK {
		return res, fmt.Errorf("Ollama API response not OK: %s", AppConfig.Url+prefix)
	}
	return res, err
}

func OllamaGetRunningModels() ([]OllamaModel, error) {
	res, err := callOllamaApi("/api/ps")
	if err != nil {
		return []OllamaModel{}, err
	}
	defer res.Body.Close()

	var models ollamaModels
	err = json.NewDecoder(res.Body).Decode(&models)
	if err != nil {
		return []OllamaModel{}, err
	}

	return models.Models, nil
}

func OllamaGetAllModels() ([]OllamaModel, error) {
	res, err := callOllamaApi("/api/tags")
	if err != nil {
		return []OllamaModel{}, err
	}
	defer res.Body.Close()

	var models ollamaModels
	err = json.NewDecoder(res.Body).Decode(&models)
	if err != nil {
		return []OllamaModel{}, err
	}

	return models.Models, nil
}

func OllamaGetVersion() (string, error) {
	res, err := callOllamaApi("/api/version")
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	var version ollamaVersion
	err = json.NewDecoder(res.Body).Decode(&version)
	if err != nil {
		return "", err
	}

	return version.Version, nil
}
