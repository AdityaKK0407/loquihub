package initializers

import (
	"log"

	"github.com/joho/godotenv"
)

func LoadEnvVariables() {
	err := godotenv.Load("configs/.env")
	if err != nil {
		log.Println("configs/.env not found, using environment variables")
	}
}
