package controllers

import (
	"errors"
	"log"
	"net/http"
	"unicode/utf8"

	"github.com/AdityaKK0407/loquihub/models"
	"github.com/AdityaKK0407/loquihub/services"
	"github.com/AdityaKK0407/loquihub/views"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{}

func ServeWS(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("ServeWS:", err)
		return
	}
	username := c.GetString("username")

	client := &services.Client{Username: username, Conn: conn, Send: make(chan views.Message, 16)}

	services.Hubs.Register <- client

	go client.ReadPump()
	go client.WritePump()
}

func GetRoomsList(c *gin.Context) {
	username := c.GetString("username")
	rooms, err := models.GetDBRooms(username)
	if err != nil {
		serverError(c, "GetRoomsList", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"rooms": rooms})
}

func CreateRoom(c *gin.Context) {
	username := c.GetString("username")
	var room RoomAuth
	if err := c.ShouldBindJSON(&room); err != nil {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	if room.Name == "" || room.Password == "" || utf8.RuneCountInString(room.Name) > 50 {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	created, err := models.CreateNewRoom(room.Name, room.Password, username)
	if err != nil {
		serverError(c, "CreateRoom", err)
		return
	}

	if !created {
		c.JSON(http.StatusConflict, nil)
		return
	}

	reply := make(chan bool, 1)
	services.Hubs.JoinRoom <- &services.RoomRequest{Room: room.Name, Username: username, Reply: reply}
	if !<-reply {
		serverError(c, "CreateRoom", errors.New("no websocket connection for "+username))
		return
	}

	c.JSON(http.StatusOK, nil)
}

func RoomExists(c *gin.Context) {
	var room RoomName
	if err := c.ShouldBindJSON(&room); err != nil {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	exists, err := models.ValidateRoomExists(room.Name)
	if err != nil {
		serverError(c, "RoomExists", err)
		return
	}
	if !exists {
		c.JSON(http.StatusNotFound, nil)
		return
	}
	c.JSON(http.StatusOK, nil)
}

func JoinRoom(c *gin.Context) {
	username := c.GetString("username")

	var room RoomAuth
	if err := c.ShouldBindJSON(&room); err != nil {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	exists, err := models.ValidateRoomExists(room.Name)
	if err != nil {
		serverError(c, "JoinRoom", err)
		return
	}
	if !exists {
		c.JSON(http.StatusNotFound, nil)
		return
	}

	member, err := models.UserInRoom(room.Name, username)
	if err != nil {
		serverError(c, "JoinRoom member", err)
		return
	}

	if !member {
		success, err := models.RoomAuth(room.Name, room.Password)
		if err != nil {
			serverError(c, "JoinRoom auth", err)
			return
		}

		if !success {
			c.JSON(http.StatusUnauthorized, nil)
			return
		}

		err = models.AddUserToRoom(room.Name, username, "member")
		if err != nil {
			serverError(c, "JoinRoom add", err)
			return
		}
	}

	reply := make(chan bool, 1)
	services.Hubs.JoinRoom <- &services.RoomRequest{Room: room.Name, Username: username, Reply: reply}
	if !<-reply {
		serverError(c, "JoinRoom", errors.New("no websocket connection for "+username))
		return
	}

	messages, err := models.ReadMessages(room.Name, username)
	if err != nil {
		serverError(c, "JoinRoom history", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"messages": messages})
}
