package main

import (
	"errors"
	"fmt"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var websocketUpgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

type Manager struct {
	clients ClientList
	sync.RWMutex

	handlers map[string]EventHandler
}

func NewManager() *Manager {
	m := &Manager{
		clients:  make(ClientList),
		handlers: make(map[string]EventHandler),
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

func (wsm *Manager) loginHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"otp":"dev"}`))
}

func (wsm *Manager) serveWS(w http.ResponseWriter, r *http.Request) {
	// upgrade regular http connection to websocket
	wsConn, err := websocketUpgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Printf("Error: %v", err)
	}
	defer wsConn.Close()

	// create a new client on new connection
	client := NewClient(wsConn, wsm)
	wsm.addClient(client)

	// Start Client Processes
	go client.readMessages()
	client.writeMessages()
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
