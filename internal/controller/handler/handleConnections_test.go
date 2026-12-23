package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	entity "github.com/BrunoPolaski/go-chat-app/internal/domain/entity/http"
	"github.com/BrunoPolaski/go-chat-app/internal/infra/thirdparty/jwt"
	"github.com/gorilla/websocket"
)

type noopLogger struct{}

func (noopLogger) Info(string)  {}
func (noopLogger) Error(string) {}

func tokenFor(t *testing.T, email string) string {
	t.Helper()
	token, err := (&jwt.JWTAdapter{}).GenerateToken(map[string]interface{}{
		"email": email,
		"exp":   time.Now().Add(time.Hour).Unix(),
	})
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func wsURL(srv *httptest.Server) string {
	return "ws" + strings.TrimPrefix(srv.URL, "http")
}

func dialAs(t *testing.T, srv *httptest.Server, email string) *websocket.Conn {
	t.Helper()
	conn, _, err := websocket.DefaultDialer.Dial(wsURL(srv)+"?token="+tokenFor(t, email), nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

func dial(t *testing.T, srv *httptest.Server) *websocket.Conn {
	t.Helper()
	return dialAs(t, srv, "user@example.com")
}

func dialStatus(t *testing.T, url string, header http.Header) int {
	t.Helper()
	conn, resp, err := websocket.DefaultDialer.Dial(url, header)
	if err == nil {
		conn.Close()
		return http.StatusSwitchingProtocols
	}
	if resp == nil {
		t.Fatalf("dial: %v", err)
	}
	return resp.StatusCode
}

func read(conn *websocket.Conn) (string, error) {
	conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	_, msg, err := conn.ReadMessage()
	return string(msg), err
}

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	t.Setenv("JWT_SECRET", "test-signing-key")
	hc := NewHandleConnections(noopLogger{}, NewHandleMessages(noopLogger{}), &jwt.JWTAdapter{})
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
	srv := newServer(t)
	defer srv.Close()

	a := dialAs(t, srv, "alice@example.com")
	b := dialAs(t, srv, "bob@example.com")
	waitClients(t, 2)

	if err := a.WriteMessage(websocket.TextMessage, []byte("hi")); err != nil {
		t.Fatal(err)
	}

	got, err := read(b)
	if err != nil || got != "alice@example.com: hi" {
		t.Fatalf("B did not receive message: %q, %v", got, err)
	}
	if got, err := read(a); err == nil {
		t.Fatalf("A received its own message: %q", got)
	}
}

func TestDisconnectKeepsOtherClients(t *testing.T) {
	srv := newServer(t)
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

func TestBearerHeaderIsAccepted(t *testing.T) {
	srv := newServer(t)
	defer srv.Close()

	header := http.Header{"Authorization": {"Bearer " + tokenFor(t, "alice@example.com")}}
	if got := dialStatus(t, wsURL(srv), header); got != http.StatusSwitchingProtocols {
		t.Fatalf("status %d", got)
	}
}

func TestMissingOrBadTokenIsUnauthorized(t *testing.T) {
	srv := newServer(t)
	defer srv.Close()

	expired, _ := (&jwt.JWTAdapter{}).GenerateToken(map[string]interface{}{
		"email": "alice@example.com",
		"exp":   time.Now().Add(-time.Hour).Unix(),
	})
	t.Setenv("JWT_SECRET", "another-key")
	foreign := tokenFor(t, "alice@example.com")
	t.Setenv("JWT_SECRET", "test-signing-key")

	for name, url := range map[string]string{
		"missing": wsURL(srv),
		"garbage": wsURL(srv) + "?token=abc",
		"expired": wsURL(srv) + "?token=" + expired,
		"foreign": wsURL(srv) + "?token=" + foreign,
	} {
		if got := dialStatus(t, url, nil); got != http.StatusUnauthorized {
			t.Fatalf("%s: status %d", name, got)
		}
	}
	if n := clientCount(); n != 0 {
		t.Fatalf("expected no clients, got %d", n)
	}
}

func TestDisallowedOriginIsRefused(t *testing.T) {
	srv := newServer(t)
	defer srv.Close()
	t.Setenv("ALLOWED_ORIGINS", "https://chat.example.com, https://other.example.com")
	url := wsURL(srv) + "?token=" + tokenFor(t, "alice@example.com")

	if got := dialStatus(t, url, http.Header{"Origin": {"https://evil.example.com"}}); got != http.StatusForbidden {
		t.Fatalf("evil origin: status %d", got)
	}
	if got := dialStatus(t, url, http.Header{"Origin": {"https://other.example.com"}}); got != http.StatusSwitchingProtocols {
		t.Fatalf("allowed origin: status %d", got)
	}
}
