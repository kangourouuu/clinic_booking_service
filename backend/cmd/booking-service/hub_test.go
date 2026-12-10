package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func socketPair(t *testing.T) (*websocket.Conn, *websocket.Conn) {
	t.Helper()
	serverSide := make(chan *websocket.Conn, 1)
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		serverSide <- conn
	}))
	t.Cleanup(srv.Close)

	clientSide, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = clientSide.Close() })

	select {
	case conn := <-serverSide:
		t.Cleanup(func() { _ = conn.Close() })
		return conn, clientSide
	case <-time.After(5 * time.Second):
		t.Fatal("server side never upgraded")
		return nil, nil
	}
}

func startHub(t *testing.T) *Hub {
	t.Helper()
	hub := newHub()
	go hub.run()
	return hub
}

func TestHubDeliversBroadcastToLiveClient(t *testing.T) {
	hub := startHub(t)
	serverConn, clientConn := socketPair(t)
	client := newWSClient(serverConn)
	go client.writePump()
	hub.register <- client

	hub.broadcast <- []byte(`{"type":"queue_updated"}`)

	require.NoError(t, clientConn.SetReadDeadline(time.Now().Add(5*time.Second)))
	_, message, err := clientConn.ReadMessage()
	require.NoError(t, err)
	assert.Equal(t, `{"type":"queue_updated"}`, string(message))
}

func TestHubDropsClientWhoseBufferOverflows(t *testing.T) {
	hub := startHub(t)
	serverConn, _ := socketPair(t)
	slow := newWSClient(serverConn)
	hub.register <- slow

	for i := 0; i < wsSendBufferSize+1; i++ {
		hub.broadcast <- []byte("update")
	}

	select {
	case <-slow.done:
	case <-time.After(5 * time.Second):
		t.Fatal("slow client was not dropped after its buffer overflowed")
	}
}

func TestEnqueueRejectsMessageWhenBufferFull(t *testing.T) {
	serverConn, _ := socketPair(t)
	client := newWSClient(serverConn)

	for i := 0; i < wsSendBufferSize; i++ {
		require.True(t, client.enqueue([]byte("x")))
	}
	assert.False(t, client.enqueue([]byte("overflow")))
}

func TestUnregisterClosesClientAndStopsDelivery(t *testing.T) {
	hub := startHub(t)
	serverConn, _ := socketPair(t)
	client := newWSClient(serverConn)
	hub.register <- client
	hub.unregister <- client

	select {
	case <-client.done:
	case <-time.After(5 * time.Second):
		t.Fatal("unregistered client was not closed")
	}
}
