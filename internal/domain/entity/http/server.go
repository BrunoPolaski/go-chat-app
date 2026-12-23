package entity

import (
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/gorilla/websocket"
)

type Server struct {
	Clients map[string]*Client
	Mutex   sync.Mutex
}

var ServerInstance = &Server{
	Clients: make(map[string]*Client),
	Mutex:   sync.Mutex{},
}

var Upgrader = websocket.Upgrader{
	CheckOrigin: originAllowed,
}

func originAllowed(r *http.Request) bool {
	allowed := os.Getenv("ALLOWED_ORIGINS")
	if allowed == "" {
		return true
	}

	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}

	for _, o := range strings.Split(allowed, ",") {
		if strings.TrimSpace(o) == origin {
			return true
		}
	}

	return false
}
