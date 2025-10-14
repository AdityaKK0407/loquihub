package services

import (
	"github.com/AdityaKK0407/loquihub/models"
	"github.com/AdityaKK0407/loquihub/views"
)

type Room struct {
	name      string
	clients   map[*Client]bool
	admin     *Client
	broadcast chan views.Message
}

type RoomRequest struct {
	Room   string
	Client *Client
}

func (room *Room) addClient(client *Client) {
	room.clients[client] = true
}

func (room *Room) removeClient(client *Client) {
	delete(room.clients, client)
}

func (room *Room) run() {
	for msg := range room.broadcast {
		err := models.StoreMessage(msg)
		if err != nil {
			continue
		}
		for client := range room.clients {
			select {
			case client.Send <- msg:
			default:
				close(client.Send)
				room.removeClient(client)
			}
		}
	}
}
