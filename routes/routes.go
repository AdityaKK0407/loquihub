package routes

import (
	"github.com/AdityaKK0407/loquihub/controllers"
	"github.com/AdityaKK0407/loquihub/middleware"
	"github.com/gin-gonic/gin"
	"net/http"
)

func DefineStaticFiles(router *gin.Engine) {
	router.LoadHTMLGlob("./public/templates/*")
	router.Static("/static", "./public/static")
}

func DefineRoutes(router *gin.Engine) {
	router.Use(middleware.RateLimiter)

	router.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "welcome.html", nil)
	})

	router.GET("/login", func(c *gin.Context) {
		c.HTML(http.StatusOK, "login.html", nil)
	})

	router.GET("/register", func(c *gin.Context) {
		c.HTML(http.StatusOK, "register.html", nil)
	})

	router.POST("/loginAuth", controllers.HandleLogin)
	router.POST("/forgotPassword", controllers.ForgotPassword)
	router.POST("/verifyEmailAuth", controllers.VerifyEmailAuth)
	router.POST("/registerAuth", controllers.HandleRegister)

	router.GET("/ws", middleware.RequireAuth, controllers.ServeWS)

	core := router.Group("/chat")
	core.Use(middleware.RequireAuth)

	core.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "chat.html", struct {
			Username string
		}{Username: c.GetString("username")})
	})

	core.GET("/roomsList", controllers.GetRoomsList)

	core.POST("/createRoom", controllers.CreateRoom)

	core.POST("/roomExists", controllers.RoomExists)

	core.POST("/joinRoom", controllers.JoinRoom)

	core.GET("/logout", controllers.LogoutUser)
}
