// Package cli provides utilities for seraphim CLI parsing
// and execution
package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/urfave/cli/v3"
)

func Run() error {
	cmd := cli.Command{
		Name:    "seraphim",
		Usage:   "An easy-to-use, fast and full-featured CLI for managing logs",
		Version: "0.1.0",
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		return fmt.Errorf("cli failed to start\nThe error was: %w", err)
	}

	return nil
}
