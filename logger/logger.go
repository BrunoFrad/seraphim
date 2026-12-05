// Package logger provides a charm's log instance for seraphim
package logger

import (
	"os"

	"charm.land/lipgloss/v2"
	"charm.land/log/v2"
)

func NewLogger() *log.Logger {
	logger := log.New(os.Stdout)

	styles := log.DefaultStyles()

	styles.Levels[log.InfoLevel] = lipgloss.NewStyle().SetString("INFO").Background(lipgloss.Color("#BD93F9")).Padding(0, 2).Margin(0, 2).Foreground(lipgloss.Color("#ffffff"))
	styles.Levels[log.ErrorLevel] = lipgloss.NewStyle().SetString("ERROR").Background(lipgloss.Color("#FF5555")).Padding(0, 2).Margin(0, 2).Foreground(lipgloss.Color("#ffffff"))

	logger.SetStyles(styles)

	return logger
}
