// Package server provides a WebSocket Server for seraphim
package server

import (
	"brunofrad/seraphim/logger"
	"fmt"
	"net/http"

	"github.com/gorilla/websocket"
)

func handleConnection(w http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{}
	logger := logger.NewLogger()

	c, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		logger.Errorf(" failed to upgrade websocket connection: %v\n", err)
		return
	}
	defer c.Close()

	for {
		_, message, err := c.ReadMessage()
		if err != nil {
			logger.Errorf("failed to read connection message: %v\n", err)
			break
		}
		logger.Infof("received this message: %v\n", string(message))
	}
}

func Watch(port uint16) error {
	addr := fmt.Sprintf("127.0.0.1:%v", port)

	http.HandleFunc("/", handleConnection)

	return http.ListenAndServe(addr, nil)
}
