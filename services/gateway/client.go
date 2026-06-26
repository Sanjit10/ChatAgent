package main

import (
	"encoding/json"
	"log"

	"github.com/gorilla/websocket"
)

type ClientList map[*Client]bool

type Client struct {
	connection *websocket.Conn
	manager    *Manager
	// gorilla only supports one write at a time so egress is required
	egress chan Event
}

func NewClient(conn *websocket.Conn, wsm *Manager) *Client {
	return &Client{
		connection: conn,
		manager:    wsm,
		egress:     make(chan Event),
	}
}

func (client *Client) readMessages() {
	defer func() {
		// cleanup connection
		client.manager.removeClient(client)
	}()
	for {
		_, payload, err := client.connection.ReadMessage()
		if err != nil {
			// connection closed
			if websocket.IsCloseError(
				err,
				websocket.CloseAbnormalClosure,
				websocket.CloseGoingAway,
			) {
				log.Printf("Error reading message: %v", err)
			}
			break
		}
		// Unmarshal message to event
		var request Event

		if err := json.Unmarshal(payload, &request); err != nil {
			log.Printf("error unmarshalling event %v", err)
			continue
		}

		if err := client.manager.routeEvent(request, client); err != nil {
			log.Printf("error routing message: %v", err)
			continue
		}

	}
}

func (client *Client) writeMessages() {
	defer func() {
		// cleanup connection
		client.manager.removeClient(client)
	}()

	for {
		select {
		case message, ok := <-client.egress:
			if !ok {
				if err := client.connection.WriteMessage(
					websocket.CloseMessage,
					nil,
				); err != nil {
					log.Println("connection closed: ", err)
				}
			}

			data, err := json.Marshal(message)
			if err != nil {
				log.Println(err)
				return
			}

			if err := client.connection.WriteMessage(
				websocket.TextMessage,
				data,
			); err != nil {
				log.Println("failed to send message: ", err)
			}
			log.Println("message sent")
		}
	}
}
