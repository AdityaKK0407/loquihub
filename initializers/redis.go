package initializers

import (
	"os"

	"github.com/redis/go-redis/v9"
)

var RDB *redis.Client

func ConnectRedis() {
	opt, _ := redis.ParseURL(os.Getenv("REDIS_ADDR"))
	RDB = redis.NewClient(opt)
}
