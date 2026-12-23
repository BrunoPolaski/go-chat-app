package entity

import (
	"net/http/httptest"
	"testing"
)

func TestOriginAllowed(t *testing.T) {
	t.Setenv("ALLOWED_ORIGINS", "https://chat.example.com")
	cases := map[string]bool{"": true, "https://chat.example.com": true, "https://evil.com": false}
	for origin, want := range cases {
		r := httptest.NewRequest("GET", "/ws", nil)
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		if got := originAllowed(r); got != want {
			t.Errorf("origin %q: got %v want %v", origin, got, want)
		}
	}
}
