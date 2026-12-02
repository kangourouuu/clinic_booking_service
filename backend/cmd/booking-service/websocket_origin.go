package main

import (
	"net/http"
	"os"
	"slices"
	"strings"

	"github.com/gorilla/websocket"
)

func newWebSocketUpgrader() *websocket.Upgrader {
	allowed := allowedWebSocketOrigins()
	return &websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return slices.Contains(allowed, r.Header.Get("Origin"))
		},
	}
}

func allowedWebSocketOrigins() []string {
	var origins []string
	for _, origin := range strings.Split(os.Getenv("ALLOWED_ORIGINS"), ",") {
		if trimmed := strings.TrimSpace(origin); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}
	if frontend := strings.TrimSpace(os.Getenv("FRONTEND_URL")); frontend != "" {
		origins = append(origins, frontend)
	}
	return origins
}
