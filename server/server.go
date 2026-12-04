// Package server provides a WebSocket Server for seraphim
package server

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

func handleConnection(w http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{}

	c, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("error while upgrading websocket connection: %v", err)
		return
	}
	defer c.Close()

	for {
		_, message, err := c.ReadMessage()
		if err != nil {
			log.Printf("error while reading connection message: %v", err)
			break
		}
		log.Printf("received this message: %s", message)
	}
}

func Watch(port uint16) error {
	addr := fmt.Sprintf("127.0.0.1:%v", port)

	http.HandleFunc("/", handleConnection)

	return fmt.Errorf("server failed to start, the error was: %w", http.ListenAndServe(addr, nil))
}
