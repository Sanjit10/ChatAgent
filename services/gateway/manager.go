package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var websocketUpgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     CORSManager,
}

type Manager struct {
	clients ClientList
	sync.RWMutex
	otps RetentionMap

	handlers map[string]EventHandler
}

func NewManager(ctx context.Context) *Manager {
	m := &Manager{
		clients:  make(ClientList),
		handlers: make(map[string]EventHandler),
		otps:     NewRetentionMap(ctx, 5*time.Second),
	}
	m.setupEventHandlers()
	return m
}

func (m *Manager) routeEvent(event Event, c *Client) error {
	if handler, ok := m.handlers[event.Type]; ok {
		if err := handler(event, c); err != nil {
			return err
		}
		return nil
	} else {
		return errors.New("no such handler")
	}
}

func SendMessage(event Event, c *Client) error {
	fmt.Println(event)
	return nil
}

func (wsm *Manager) setupEventHandlers() {
	wsm.handlers[EventSendMessage] = SendMessage
}

// loginHandler is used to verify an user authentication and return a one time password
func (wsm *Manager) loginHandler(w http.ResponseWriter, r *http.Request) {

	type userLoginRequest struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	var req userLoginRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Authenticate user / Verify Access token, what ever auth method you use
	if req.Username == "sanjit" && req.Password == "123" {
		// format to return otp in to the frontend
		type response struct {
			OTP string `json:"otp"`
		}

		// add a new OTP
		otp := wsm.otps.NewOTP()

		resp := response{
			OTP: otp.Key,
		}

		data, err := json.Marshal(resp)
		if err != nil {
			log.Println(err)
			return
		}
		// Return a response to the Authenticated user with the OTP
		w.WriteHeader(http.StatusOK)
		w.Write(data)
		return
	}

	// Failure to auth
	w.WriteHeader(http.StatusUnauthorized)
}

func (wsm *Manager) serveWS(w http.ResponseWriter, r *http.Request) {
	// Grab the OTP in the Get param
	otp := r.URL.Query().Get("otp")
	if otp == "" {
		// Tell the user its not authorized
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	// Verify OTP is existing
	if !wsm.otps.VerifyOTP(otp) {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	// upgrade regular http connection to websocket
	wsConn, err := websocketUpgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Printf("Error: %v", err)
	}

	// create a new client on new connection
	client := NewClient(wsConn, wsm)
	wsm.addClient(client)

	// Start Client Processes
	go client.readMessages()
	go client.writeMessages()
}

func (wsm *Manager) addClient(client *Client) {
	wsm.Lock()
	defer wsm.Unlock()
	wsm.clients[client] = true
}

func (wsm *Manager) removeClient(client *Client) {
	wsm.Lock()
	defer wsm.Unlock()

	if _, ok := wsm.clients[client]; ok {
		client.connection.Close()
		delete(wsm.clients, client)
	}

}
func CORSManager(r *http.Request) bool {
	// switch r.Header.Get("Origin") {
	// case "http://localhost:8080":
	// 	return true
	// default:
	// 	return false
	// }
	return true
}
