package initializers

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"os"
)

var Pool *pgxpool.Pool

func ConnectDatabase() {
	dsn := os.Getenv("DB_URL")

	var err error

	Pool, err = pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}

	if err := Pool.Ping(context.Background()); err != nil {
		log.Printf("Unable to reach database: %v", err)
	}
}
