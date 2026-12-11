package initializers

import (
	"github.com/joho/godotenv"
)

func LoadEnvVariables() {
	err := godotenv.Load("configs/.env")
	if err != nil {
	}
}
