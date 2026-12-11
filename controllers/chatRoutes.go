package controllers

import (
	"github.com/AdityaKK0407/loquihub/models"
	"github.com/AdityaKK0407/loquihub/services"
	"github.com/AdityaKK0407/loquihub/views"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"net/http"
)

var upgrader = websocket.Upgrader{}

func ServeWS(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	username := c.GetString("username")

	client := &services.Client{Username: username, Conn: conn, ActiveRoom: nil, Send: make(chan views.Message, 16)}

	services.Hubs.Register <- client

	go client.ReadPump()
	go client.WritePump()
}

func GetRoomsList(c *gin.Context) {
	username := c.GetString("username")
	rooms, err := models.GetDBRooms(username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}
	c.JSON(http.StatusOK, gin.H{"rooms": rooms})
}

func CreateRoom(c *gin.Context) {
	username := c.GetString("username")
	var room RoomAuth
	c.Bind(&room)

	exists, err := models.ValidateRoomExists(room.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	if exists {
		c.JSON(http.StatusConflict, nil)
		return
	}

	err = models.CreateNewRoom(room.Name, room.Password, username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	err = models.AddUserToRoom(room.Name, username, "admin")
	if err != nil {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	client, ok := services.Hubs.Clients[username]
	if !ok {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	roomReq := &services.RoomRequest{Room: room.Name, Client: client}
	services.Hubs.JoinRoom <- roomReq

	c.JSON(http.StatusOK, nil)
}

func RoomExists(c *gin.Context) {
	var room RoomName

	c.Bind(&room)

	exists, err := models.ValidateRoomExists(room.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}
	if !exists {
		c.JSON(http.StatusBadRequest, nil)
		return
	}
	c.JSON(http.StatusOK, nil)
}

func JoinRoom(c *gin.Context) {
	username := c.GetString("username")

	var room RoomAuth
	c.Bind(&room)

	exists, err := models.ValidateRoomExists(room.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}
	if !exists {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	member, err := models.UserInRoom(room.Name, username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	if !member {
		success, err := models.RoomAuth(room.Name, room.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, nil)
			return
		}

		if !success {
			c.JSON(http.StatusUnauthorized, nil)
			return
		}

		err = models.AddUserToRoom(room.Name, username, "member")
		if err != nil {
			c.JSON(http.StatusInternalServerError, nil)
			return
		}
	}

	client, ok := services.Hubs.Clients[username]
	if !ok {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}
	roomReq := &services.RoomRequest{Room: room.Name, Client: client}

	messages, err := models.ReadMessages(room.Name, username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	c.JSON(http.StatusOK, gin.H{"messages": messages})
	services.Hubs.JoinRoom <- roomReq
}
