// Package server provides a WebSocket Server for seraphim
package server

import (
	"fmt"
	"net/http"
)

func Watch(port uint16) error {
	addr := fmt.Sprintf("127.0.0.1:%v", port)

	return fmt.Errorf("server failed to start, the error was: %w", http.ListenAndServe(addr, nil))
}
