package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRouterLogOmitsQuery(t *testing.T) {
	var buf bytes.Buffer
	r := newRouterWithLogOutput(&buf)
	r.GET("/ws", func(c *gin.Context) {})
	req := httptest.NewRequest(http.MethodGet, "/ws?token=secret-jwt", nil)
	r.ServeHTTP(httptest.NewRecorder(), req)
	if strings.Contains(buf.String(), "secret-jwt") || !strings.Contains(buf.String(), "/ws") {
		t.Fatalf("unexpected log: %q", buf.String())
	}
}
