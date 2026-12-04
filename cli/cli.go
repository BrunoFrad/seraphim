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
		Name:  "seraphim",
		Usage: "An easy-to-use, fast and full-featured CLI for managing logs",
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		return fmt.Errorf("fatal: cli failed to start\nThe error was: %v", err)
	}

	return nil
}
