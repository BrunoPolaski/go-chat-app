package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"

	entity "github.com/BrunoPolaski/go-chat-app/internal/domain/entity/http"
	"github.com/BrunoPolaski/go-chat-app/internal/infra/thirdparty/thirdparty_contract"
)

var nextClientID atomic.Uint64

type HandleConnections struct {
	logger         thirdparty_contract.LoggerContract
	handleMessages HandleMessages
	jwt            thirdparty_contract.JWTContract
}

func NewHandleConnections(logger thirdparty_contract.LoggerContract, handleMessages HandleMessages, jwt thirdparty_contract.JWTContract) HandleConnections {
	return HandleConnections{
		logger:         logger,
		handleMessages: handleMessages,
		jwt:            jwt,
	}
}

func bearerToken(r *http.Request) string {
	if header := r.Header.Get("Authorization"); strings.HasPrefix(header, "Bearer ") {
		return strings.TrimPrefix(header, "Bearer ")
	}

	return r.URL.Query().Get("token")
}

func (hc *HandleConnections) authenticate(r *http.Request) (string, bool) {
	token := bearerToken(r)
	if token == "" {
		return "", false
	}

	claims, restErr := hc.jwt.ParseToken(token)
	if restErr != nil {
		return "", false
	}

	name, _ := claims["email"].(string)
	return name, name != ""
}

func (hc *HandleConnections) Handle(w http.ResponseWriter, r *http.Request) {
	name, ok := hc.authenticate(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	conn, err := entity.Upgrader.Upgrade(w, r, nil)
	if err != nil {
		hc.logger.Error(fmt.Sprintf("Could not upgrade connection, error: %v", err))
		return
	}

	client := &entity.Client{
		Conn: conn,
		ID:   strconv.FormatUint(nextClientID.Add(1), 10),
		Name: name,
	}

	entity.ServerInstance.Mutex.Lock()
	entity.ServerInstance.Clients[client.ID] = client
	entity.ServerInstance.Mutex.Unlock()

	defer func() {
		entity.ServerInstance.Mutex.Lock()
		delete(entity.ServerInstance.Clients, client.ID)
		entity.ServerInstance.Mutex.Unlock()
		client.Conn.Close()
	}()

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			hc.logger.Error(fmt.Sprintf("Could not read message, error: %v", err))
			break
		}

		hc.handleMessages.handle(client.ID, client.Name, string(message))
	}
}
