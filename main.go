package main

import (
	"github.com/AdityaKK0407/loquihub/helpers"
	"github.com/AdityaKK0407/loquihub/initializers"
	"github.com/AdityaKK0407/loquihub/routes"
	"github.com/AdityaKK0407/loquihub/services"
	"github.com/gin-gonic/gin"
	"log"
	"os"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectDatabase()
	initializers.ConnectRedis()
}

func main() {
	defer func() {
		initializers.Pool.Close()
		initializers.RDB.Close()
	}()

	go services.Hubs.Run()
	go helpers.CleanVisitors()

	router := gin.Default()

	routes.DefineStaticFiles(router)
	routes.DefineCookie(router)
	routes.DefineRoutes(router)

	log.Println("Server running on port http://localhost:" + os.Getenv("PORT"))
	err := router.Run(":" + os.Getenv("PORT"))
	if err != nil {
		log.Fatal(err)
	}
}
