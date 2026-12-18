package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type credentials struct {
	Address    string `json:"address"`
	Passphrase string `json:"passphrase"`
}

func getConfigPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "sc-missile-alert", "config.json"), nil
}

func loadPassphrase(address string) string {
	path, err := getConfigPath()
	if err != nil {
		return ""
	}
	data, err := os.ReadFile(path)
	var saved credentials
	if err != nil || json.Unmarshal(data, &saved) != nil || saved.Address != address {
		return ""
	}
	return saved.Passphrase
}

func savePassphrase(address, passphrase string) error {
	path, err := getConfigPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.Marshal(credentials{Address: address, Passphrase: passphrase})
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func promptPassphrase(ctx context.Context) (string, error) {
	fmt.Fprint(os.Stderr, "Paste Game Telemetry Passphrase: ")
	input := bufio.NewScanner(os.Stdin)
	done := make(chan bool, 1)
	go func() { done <- input.Scan() }()

	select {
	case <-ctx.Done():
		return "", context.Cause(ctx)
	case ok := <-done:
		if !ok && input.Err() == nil {
			return "", fmt.Errorf("no passphrase provided")
		}
		return input.Text(), input.Err()
	}
}
