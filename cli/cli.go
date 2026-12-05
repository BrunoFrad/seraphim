// Package cli provides utilities for seraphim CLI parsing
// and execution
package cli

import (
	"context"
	"fmt"
	"image/color"
	"os"

	"brunofrad/seraphim/server"

	"charm.land/lipgloss/v2"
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
					port := cmd.Uint16("port")

					renderServerWatchBanner(port)

					s := server.Server{DB: nil}
					err := s.Watch(port)

					return err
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

	return cmd.Run(context.Background(), os.Args)
}

func renderServerWatchBanner(port uint16) {
	serverAddr := lipgloss.NewStyle().Underline(true).Render(fmt.Sprintf("ws://127.0.0.1:%v/", port))

	seraphimWatchMessage := fmt.Sprintf("󰈈 seraphim is watching\n server is binded on %v\n\nPress Ctrl+C to exit", serverAddr)
	seraphimWatchMessageStyle := lipgloss.NewStyle().Foreground(lipgloss.White).Margin(2, 1).AlignVertical(lipgloss.Center).Padding(1, 2).Border(lipgloss.RoundedBorder()).BorderForegroundBlend(rainbow...)

	fmt.Println(seraphimWatchMessageStyle.Render(seraphimWatchMessage))
}

var rainbow = []color.Color{
	lipgloss.Color("#FF5555"),
	lipgloss.Color("#FFB86C"),
	lipgloss.Color("#F1FA8C"),
	lipgloss.Color("#50FA7B"),
	lipgloss.Color("#8BE9FD"),
	lipgloss.Color("#BD93F9"),
	lipgloss.Color("#FF79C6"),
	lipgloss.Color("#FF5555"),
}
