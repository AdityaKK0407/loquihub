package services

import (
	"encoding/json"
	"github.com/AdityaKK0407/loquihub/views"
	"github.com/gorilla/websocket"
	"time"
)

type Client struct {
	Username   string
	Conn       *websocket.Conn
	ActiveRoom *Room
	Send       chan views.Message
}

func (client *Client) ReadPump() {
	defer func() {
		Hubs.Unregister <- client
		client.Conn.Close()
	}()

	for {
		_, msg, err := client.Conn.ReadMessage()
		if err != nil {
			break
		}

		var message map[string]string
		err = json.Unmarshal(msg, &message)
		if err != nil {
			continue
		}

		if message["message"] == "" {
			continue
		}

		if client.ActiveRoom == nil {
			break
		}
		client.ActiveRoom.broadcast <- views.Message{Text: message["message"], Sender: client.Username, Room: client.ActiveRoom.name, Time: time.Now().UTC(), IsSelf: false}
	}
}

func (client *Client) WritePump() {
	defer func() {
		Hubs.Unregister <- client
		client.Conn.Close()
	}()

	for msg := range client.Send {
		msg.IsSelf = msg.Sender == client.Username
		jsonMsg, err := json.Marshal(msg)
		if err != nil {
			continue
		}
		if err := client.Conn.WriteMessage(websocket.TextMessage, jsonMsg); err != nil {
			break
		}
	}
}
