package api_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BrunoPolaski/go-chat-app/api"
	"github.com/BrunoPolaski/go-chat-app/internal/controller"
	"github.com/BrunoPolaski/go-chat-app/internal/domain/entity"
	"github.com/BrunoPolaski/go-chat-app/internal/domain/service"
	"github.com/BrunoPolaski/go-chat-app/internal/infra/thirdparty/bcrypt"
	"github.com/BrunoPolaski/go-chat-app/internal/infra/thirdparty/jwt"
	"github.com/BrunoPolaski/go-chat-app/pkg/utility"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	xbcrypt "golang.org/x/crypto/bcrypt"
)

type fakeRepo struct{ user entity.User }

func (f fakeRepo) FindUser(email string) (entity.User, *utility.RestErr) {
	if f.user == nil || f.user.GetEmail() != email {
		return nil, utility.NewNotFoundError("User not found")
	}
	return f.user, nil
}

type noopLogger struct{}

func (noopLogger) Info(string)  {}
func (noopLogger) Error(string) {}

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	t.Setenv("JWT_SECRET", "test-signing-key")
	hash, err := xbcrypt.GenerateFromPassword([]byte("pw1234"), xbcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	repo := fakeRepo{user: entity.NewUser("1", "Alice", "alice@example.com", string(hash))}
	svc := service.NewAuthService(repo, &bcrypt.BcryptAdapter{}, &jwt.JWTAdapter{})

	gin.SetMode(gin.TestMode)
	r := gin.New()
	api.Init(&r.RouterGroup, noopLogger{}, controller.NewAuthController(svc))
	ts := httptest.NewServer(r)
	t.Cleanup(ts.Close)
	return ts
}

func login(t *testing.T, ts *httptest.Server, password string) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/auth/login", nil)
	req.SetBasicAuth("alice@example.com", password)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	buf := new(strings.Builder)
	b := make([]byte, 4096)
	n, _ := resp.Body.Read(b)
	buf.Write(b[:n])
	return resp, buf.String()
}

func TestLoginReturnsSignedToken(t *testing.T) {
	ts := newServer(t)
	resp, body := login(t, ts, "pw1234")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d body %s", resp.StatusCode, body)
	}
	const prefix = `{"accessToken":"`
	if !strings.HasPrefix(body, prefix) {
		t.Fatalf("body %s", body)
	}
	token := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(body), prefix), `"}`)
	claims, err := (&jwt.JWTAdapter{}).ParseToken(token)
	if err != nil {
		t.Fatalf("token does not verify with JWT_SECRET: %v", err)
	}
	if claims["email"] != "alice@example.com" || claims["sub"] != "1" {
		t.Fatalf("claims %v", claims)
	}
}

func TestLoginWithWrongPasswordIsUnauthorized(t *testing.T) {
	ts := newServer(t)
	resp, body := login(t, ts, "wrong")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d", resp.StatusCode)
	}
	if strings.Contains(body, "accessToken") {
		t.Fatalf("token leaked: %s", body)
	}
}

func TestLoginAndWebSocketShareOneServer(t *testing.T) {
	ts := newServer(t)
	resp, body := login(t, ts, "pw1234")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login status %d", resp.StatusCode)
	}
	token := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(body), `{"accessToken":"`), `"}`)
	conn, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(ts.URL, "http")+"/ws?token="+token, nil)
	if err != nil {
		t.Fatalf("ws dial: %v", err)
	}
	defer conn.Close()
	if resp.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("ws status %d", resp.StatusCode)
	}
}
