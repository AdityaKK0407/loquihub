package views

import "time"

type Message struct {
	Text   string    `json:"text"`
	Sender string    `json:"sender"`
	Room   string    `json:"room"`
	Time   time.Time `json:"time"`
	IsSelf bool      `json:"isSelf"`
	Notice string    `json:"notice,omitempty"`
}

type RoomList struct {
	Name  string `json:"name"`
	Admin string `json:"admin"`
}
