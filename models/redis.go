package models

import (
	"context"
	"github.com/AdityaKK0407/loquihub/initializers"
	"github.com/redis/go-redis/v9"
	"time"
)

func StoreOTP(username string, otp string) error {
	err := initializers.RDB.Set(context.Background(), username, otp, 10*time.Minute).Err()
	if err != nil {
		return err
	}
	return nil
}

func GetOTP(username string, code string) (bool, error) {
	otp, err := initializers.RDB.Get(context.Background(), username).Result()
	if err == redis.Nil {
		return true, err
	} else if err != nil {
		return false, err
	}
	return otp == code, nil
}

func ClearOTP(username string) error {
	err := initializers.RDB.Del(context.Background(), username).Err()
	if err != nil {
		return err
	}
	return nil
}
