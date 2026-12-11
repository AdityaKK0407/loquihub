package services

import (
	"sync"

	"github.com/AdityaKK0407/loquihub/models"
	"github.com/AdityaKK0407/loquihub/views"
)

type Room struct {
	name      string
	mu        sync.Mutex
	clients   map[*Client]struct{}
	broadcast chan views.Message
	done      chan struct{}
}

type RoomRequest struct {
	Room     string
	Username string
	Reply    chan bool
}

func (room *Room) addClient(client *Client) {
	room.mu.Lock()
	room.clients[client] = struct{}{}
	room.mu.Unlock()
}

func (room *Room) removeClient(client *Client) int {
	room.mu.Lock()
	defer room.mu.Unlock()
	delete(room.clients, client)
	return len(room.clients)
}

func (room *Room) run() {
	for {
		select {
		case msg := <-room.broadcast:
			err := models.StoreMessage(msg)
			if err != nil {
				continue
			}
			room.mu.Lock()
			for client := range room.clients {
				select {
				case client.Send <- msg:
				default:
					client.Conn.Close()
				}
			}
			room.mu.Unlock()

		case <-room.done:
			return
		}
	}
}
