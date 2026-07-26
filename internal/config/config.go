package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const AppIDEnvironment = "ESTAT_APP_ID"

type Config struct {
	AppID string `json:"app_id"`
}

type Loaded struct {
	Config Config
	Path   string
	Source string
}

func Load() (Loaded, error) {
	path, err := Path()
	if err != nil {
		return Loaded{}, err
	}
	if appID := os.Getenv(AppIDEnvironment); appID != "" {
		return Loaded{
			Config: Config{AppID: appID},
			Path:   path,
			Source: "environment",
		}, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Loaded{Path: path, Source: "none"}, nil
	}
	if err != nil {
		return Loaded{}, fmt.Errorf("read config %s: %w", path, err)
	}
	var value Config
	if err := json.Unmarshal(data, &value); err != nil {
		return Loaded{}, fmt.Errorf("parse config %s: %w", path, err)
	}
	return Loaded{Config: value, Path: path, Source: "file"}, nil
}

func Path() (string, error) {
	if explicit := os.Getenv("ESTAT_CONFIG"); explicit != "" {
		return explicit, nil
	}
	directory, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find user config directory: %w", err)
	}
	return filepath.Join(directory, "estat", "config.json"), nil
}

func Save(appID string) (string, error) {
	appID = strings.TrimSpace(appID)
	if appID == "" {
		return "", errors.New("application ID must not be empty")
	}
	path, err := Path()
	if err != nil {
		return "", err
	}
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return "", fmt.Errorf("create config directory: %w", err)
	}
	temporary, err := os.CreateTemp(directory, ".config-*.json")
	if err != nil {
		return "", fmt.Errorf("create temporary config: %w", err)
	}
	temporaryName := temporary.Name()
	defer os.Remove(temporaryName)
	if err := temporary.Chmod(0o600); err != nil {
		temporary.Close()
		return "", fmt.Errorf("protect temporary config: %w", err)
	}
	encoder := json.NewEncoder(temporary)
	if err := encoder.Encode(Config{AppID: appID}); err != nil {
		temporary.Close()
		return "", fmt.Errorf("write temporary config: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return "", fmt.Errorf("sync temporary config: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return "", fmt.Errorf("close temporary config: %w", err)
	}
	if err := os.Rename(temporaryName, path); err != nil {
		return "", fmt.Errorf("replace config: %w", err)
	}
	return path, nil
}
