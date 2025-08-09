package database

import (
	"context"
	"database/sql"
	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
	"github.com/redis/go-redis/v9"
	"log"
	"math/rand"
	"os"
	"time"
)

var (
	DB    *sql.DB
	Redis *redis.Client
	Ctx   context.Context
)

func init() {
	_, _ = os.Create(".log")
	var err error
	if err = godotenv.Load(".env"); err != nil {
		log.Fatal("Error loading .env file")
	}

	rand.Seed(time.Now().UnixNano())

	DB, err = sql.Open("sqlite3", os.Getenv("DATABASE_PATH"))
	if err != nil {
		log.Fatal(err)
	} else if err = DB.Ping(); err != nil {
		log.Fatal(err)
	}

	Redis = redis.NewClient(&redis.Options{
		Addr: os.Getenv("REDIS_ADDR"),
	})

	Ctx = context.Background()

	if err = Redis.Ping(Ctx).Err(); err != nil {
		log.Fatal(err)
	}

}

func Shutdown() {
	if DB != nil {
		if err := DB.Close(); err != nil {
			log.Fatal(err)
		}
	}

	if Redis != nil {
		if err := Redis.Close(); err != nil {
			log.Fatal(err)
		}
	}
}
