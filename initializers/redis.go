package initializers

import (
	"context"
	"log"
	"os"

	"github.com/redis/go-redis/v9"
)

var RDB *redis.Client

func ConnectRedis() {
	opt, err := redis.ParseURL(os.Getenv("REDIS_ADDR"))
	if err != nil {
		log.Fatalf("Invalid REDIS_ADDR: %v", err)
	}
	RDB = redis.NewClient(opt)

	if err := RDB.Ping(context.Background()).Err(); err != nil {
		log.Printf("Unable to reach redis: %v", err)
	}
}
