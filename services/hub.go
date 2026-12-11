package services

import (
	"github.com/AdityaKK0407/loquihub/views"
)

type Hub struct {
	Rooms   map[string]*Room
	Clients map[string]*Client

	Register   chan *Client
	Unregister chan *Client
	JoinRoom   chan *RoomRequest
}

var Hubs = &Hub{
	Rooms:      make(map[string]*Room),
	Clients:    make(map[string]*Client),
	Register:   make(chan *Client),
	Unregister: make(chan *Client),
	JoinRoom:   make(chan *RoomRequest),
}

func (hub *Hub) leaveRoom(client *Client) {
	room := client.getRoom()
	if room == nil {
		return
	}
	if room.removeClient(client) == 0 {
		delete(hub.Rooms, room.name)
		close(room.done)
	}
	client.setRoom(nil)
}

func (hub *Hub) Run() {
	for {
		select {
		case client := <-hub.Register:
			old, ok := hub.Clients[client.Username]
			if ok {
				select {
				case old.Send <- views.Message{Notice: "opened in another tab"}:
				default:
					go old.disconnect("opened in another tab")
				}
			}
			hub.Clients[client.Username] = client

		case client := <-hub.Unregister:
			if hub.Clients[client.Username] == client {
				delete(hub.Clients, client.Username)
			}
			hub.leaveRoom(client)
			close(client.Send)

		case request := <-hub.JoinRoom:
			client, ok := hub.Clients[request.Username]
			if !ok {
				request.Reply <- false
				continue
			}

			room, ok := hub.Rooms[request.Room]
			if !ok {
				room = &Room{
					name:      request.Room,
					clients:   make(map[*Client]struct{}),
					broadcast: make(chan views.Message),
					done:      make(chan struct{}),
				}
				hub.Rooms[request.Room] = room
				go room.run()
			}

			if client.getRoom() != room {
				hub.leaveRoom(client)
				room.addClient(client)
				client.setRoom(room)
			}
			request.Reply <- true
		}
	}
}
