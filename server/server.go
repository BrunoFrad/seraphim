// Package server provides a WebSocket Server struct for seraphim
package server

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"

	"brunofrad/seraphim/database"

	"charm.land/lipgloss/v2"
	"charm.land/log/v2"
	"github.com/gorilla/websocket"
)

func (s *Server) handleConnection(w http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{}
	logger := s.newLogger()

	c, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		logger.Errorf(" failed to upgrade websocket connection: %v\n", err)
		return
	}
	defer func() {
		if err := c.Close(); err != nil {
			logger.Errorf("%v", err.Error())
		}
	}()

	for {
		_, message, err := c.ReadMessage()
		if err != nil {
			if websocket.IsCloseError(
				err,
				websocket.CloseNormalClosure,
				websocket.CloseGoingAway,
			) {
				logger.Warn("connection was closed\n")
			} else {
				logger.Errorf("failed to read connection message: %v\n", err)
			}
			break
		}

		logger.Infof("received this message: %v\n", string(message))
	}
}

func (s *Server) Watch(port uint16) error {
	addr := fmt.Sprintf("127.0.0.1:%v", port)

	db, err := database.Open("seraphim.db")
	if err != nil {
		return err
	}
	s.DB = db

	http.HandleFunc("/", s.handleConnection)

	return http.ListenAndServe(addr, nil)
}

func (s *Server) newLogger() *log.Logger {
	logger := log.New(os.Stdout)

	styles := log.DefaultStyles()

	styles.Levels[log.InfoLevel] = lipgloss.NewStyle().SetString("INFO").Background(lipgloss.Color("#BD93F9")).Padding(0, 2).Margin(0, 2).Foreground(lipgloss.Color("#ffffff"))
	styles.Levels[log.ErrorLevel] = lipgloss.NewStyle().SetString("ERROR").Background(lipgloss.Color("#FF5555")).Padding(0, 2).Margin(0, 2).Foreground(lipgloss.Color("#ffffff"))
	styles.Levels[log.WarnLevel] = lipgloss.NewStyle().SetString("WARNING").Background(lipgloss.Color("#FFC107")).Padding(0, 2).Margin(0, 2).Foreground(lipgloss.Color("#ffffff"))

	logger.SetStyles(styles)

	return logger
}

type Server struct {
	DB *sql.DB
}
