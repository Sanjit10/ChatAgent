package main

import (
	"encoding/json"
	"log"
	"time"

	"github.com/gorilla/websocket"
)

type ClientList map[*Client]bool

type Client struct {
	connection *websocket.Conn
	manager    *Manager
	// gorilla only supports one write at a time so egress is required
	egress chan Event
}

var (
	pongWait     = 10 * time.Second
	pingInterval = 9 * pongWait / 10
)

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

	if err := client.connection.SetReadDeadline(time.Now().Add(pongWait)); err != nil {
		log.Println(err)
		return
	}
	client.connection.SetPongHandler(client.pongHandler)
	client.connection.SetReadLimit(512)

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

	pingTimer := time.NewTicker(pingInterval)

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
				return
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
				return
			}
			log.Println("message sent")
		case _ = <-pingTimer.C:
			if err := client.connection.WriteMessage(
				websocket.PingMessage,
				[]byte(``),
			); err != nil {
				log.Println("failed to send ping message: ", err)
				return
			}
			log.Println("ping sent")

		}
	}
}

func (c *Client) pongHandler(pongMsg string) error {
	log.Println("Pong received")
	if err := c.connection.SetReadDeadline(time.Now().Add(pongWait)); err != nil {
		log.Println(err)
		return err
	}
	return nil
}
