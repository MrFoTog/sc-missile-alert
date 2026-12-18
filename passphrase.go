package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
)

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
