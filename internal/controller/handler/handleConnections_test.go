package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	entity "github.com/BrunoPolaski/go-chat-app/internal/domain/entity/http"
	"github.com/gorilla/websocket"
)

type noopLogger struct{}

func (noopLogger) Info(string)  {}
func (noopLogger) Error(string) {}

func dial(t *testing.T, srv *httptest.Server) *websocket.Conn {
	t.Helper()
	url := "ws" + strings.TrimPrefix(srv.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

func read(conn *websocket.Conn) (string, error) {
	conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	_, msg, err := conn.ReadMessage()
	return string(msg), err
}

func newServer() *httptest.Server {
	hc := NewHandleConnections(noopLogger{}, NewHandleMessages(noopLogger{}))
	return httptest.NewServer(http.HandlerFunc(hc.Handle))
}

func waitClients(t *testing.T, want int) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if clientCount() == want {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("expected %d clients, got %d", want, clientCount())
}

func TestTwoClientsExchangeMessages(t *testing.T) {
	srv := newServer()
	defer srv.Close()

	a := dial(t, srv)
	b := dial(t, srv)
	waitClients(t, 2)

	if err := a.WriteMessage(websocket.TextMessage, []byte("hi")); err != nil {
		t.Fatal(err)
	}

	got, err := read(b)
	if err != nil || !strings.Contains(got, "hi") {
		t.Fatalf("B did not receive message: %q, %v", got, err)
	}
	if got, err := read(a); err == nil {
		t.Fatalf("A received its own message: %q", got)
	}
}

func TestDisconnectKeepsOtherClients(t *testing.T) {
	srv := newServer()
	defer srv.Close()

	a := dial(t, srv)
	b := dial(t, srv)
	c := dial(t, srv)
	waitClients(t, 3)

	a.Close()
	waitClients(t, 2)

	if err := b.WriteMessage(websocket.TextMessage, []byte("still here")); err != nil {
		t.Fatal(err)
	}
	got, err := read(c)
	if err != nil || !strings.Contains(got, "still here") {
		t.Fatalf("C did not receive message: %q, %v", got, err)
	}
}

func clientCount() int {
	entity.ServerInstance.Mutex.Lock()
	defer entity.ServerInstance.Mutex.Unlock()
	return len(entity.ServerInstance.Clients)
}
