package main

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAllowedWebSocketOriginsReadsEnvList(t *testing.T) {
	t.Setenv("ALLOWED_ORIGINS", " https://a.example.com, ,https://b.example.com ")
	t.Setenv("FRONTEND_URL", "https://front.example.com")

	assert.Equal(t, []string{"https://a.example.com", "https://b.example.com", "https://front.example.com"}, allowedWebSocketOrigins())
}

func TestWebSocketUpgraderOnlyAcceptsListedOrigins(t *testing.T) {
	t.Setenv("ALLOWED_ORIGINS", "https://app.example.com")
	t.Setenv("FRONTEND_URL", "")
	upgrader := newWebSocketUpgrader()

	cases := map[string]bool{
		"https://app.example.com":          true,
		"https://evil.example.com":         false,
		"https://app.example.com.evil.net": false,
		"":                                 false,
	}
	for origin, want := range cases {
		req, _ := http.NewRequest(http.MethodGet, "/ws/queues", nil)
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		assert.Equal(t, want, upgrader.CheckOrigin(req), "origin=%q", origin)
	}
}

func TestWebSocketUpgraderRejectsAllWhenNoOriginConfigured(t *testing.T) {
	t.Setenv("ALLOWED_ORIGINS", "")
	t.Setenv("FRONTEND_URL", "")
	req, _ := http.NewRequest(http.MethodGet, "/ws/queues", nil)
	req.Header.Set("Origin", "https://app.example.com")
	assert.False(t, newWebSocketUpgrader().CheckOrigin(req))
}
