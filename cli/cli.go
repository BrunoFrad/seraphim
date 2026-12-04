// Package cli provides utilities for seraphim CLI parsing
// and execution
package cli

import (
	"brunofrad/seraphim/server"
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
		Commands: []*cli.Command{
			{
				Name:    "watch",
				Aliases: []string{"w"},
				Usage:   "Runs seraphim server with no interactivity",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return server.Watch(cmd.Uint16("port"))
				},
				Flags: []cli.Flag{
					&cli.Uint16Flag{
						Name:  "port",
						Usage: "Which port to bind the server",
						Value: 7777,
					},
				},
			},
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		return fmt.Errorf("cli failed to start, the error was: %w", err)
	}

	return nil
}
