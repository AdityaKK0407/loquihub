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

func (hub *Hub) Run() {
	for {
		select {
		case client := <-hub.Register:
			hub.Clients[client.Username] = client

		case client := <-hub.Unregister:
			delete(hub.Clients, client.Username)
			if client.ActiveRoom != nil {
				client.ActiveRoom.removeClient(client)
				if len(client.ActiveRoom.clients) == 0 {
					delete(hub.Rooms, client.ActiveRoom.name)
				}
			}

		case request := <-hub.JoinRoom:
			room, ok := hub.Rooms[request.Room]
			if !ok {
				room = &Room{
					name:      request.Room,
					clients:   make(map[*Client]struct{}),
					admin:     request.Client,
					broadcast: make(chan views.Message),
				}
				hub.Rooms[request.Room] = room
				go room.run()
			}
			if request.Client.ActiveRoom != nil {
				request.Client.ActiveRoom.removeClient(request.Client)
			}
			room.addClient(request.Client)
			request.Client.ActiveRoom = room
		}
	}
}
