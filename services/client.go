package services

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/AdityaKK0407/loquihub/views"
	"github.com/gorilla/websocket"
)

type Client struct {
	Username   string
	Conn       *websocket.Conn
	Send       chan views.Message
	mu         sync.Mutex
	activeRoom *Room
}

func (client *Client) getRoom() *Room {
	client.mu.Lock()
	defer client.mu.Unlock()
	return client.activeRoom
}

func (client *Client) setRoom(room *Room) {
	client.mu.Lock()
	client.activeRoom = room
	client.mu.Unlock()
}

func (client *Client) disconnect(reason string) {
	msg := websocket.FormatCloseMessage(websocket.ClosePolicyViolation, reason)
	err := client.Conn.WriteControl(websocket.CloseMessage, msg, time.Now().Add(time.Second))
	if err != nil {
		log.Printf("disconnect %s: %v", client.Username, err)
	}
	time.Sleep(2 * time.Second)
	client.Conn.Close()
}

func (client *Client) ReadPump() {
	defer func() {
		Hubs.Unregister <- client
		client.Conn.Close()
	}()

	for {
		_, msg, err := client.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure, websocket.CloseNoStatusReceived, websocket.ClosePolicyViolation) {
				log.Printf("ReadPump %s: %v", client.Username, err)
			}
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

		room := client.getRoom()
		if room == nil {
			continue
		}

		select {
		case room.broadcast <- views.Message{Text: message["message"], Sender: client.Username, Room: room.name, Time: time.Now().UTC(), IsSelf: false}:
		case <-room.done:
		}
	}
}

func (client *Client) WritePump() {
	defer client.Conn.Close()

	for msg := range client.Send {
		msg.IsSelf = msg.Sender == client.Username
		jsonMsg, err := json.Marshal(msg)
		if err != nil {
			log.Printf("WritePump %s: %v", client.Username, err)
			continue
		}
		if err := client.Conn.WriteMessage(websocket.TextMessage, jsonMsg); err != nil {
			break
		}
		if msg.Notice != "" {
			go client.disconnect(msg.Notice)
		}
	}
}
