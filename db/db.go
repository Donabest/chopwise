package db

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var DBpool *pgxpool.Pool
var Ctx context.Context

func DBInit() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal(err)
	}

	dbURL := os.Getenv("DATABASE_URL")
	Ctx = context.Background()

	DBpool, err = pgxpool.New(Ctx, dbURL)
	if err != nil {
		log.Fatal("Unable to create database pool:", err)
	}

	pingCtx, cancel := context.WithTimeout(Ctx, 5*time.Second)

	defer cancel()

	err = DBpool.Ping(pingCtx)

	if err != nil {
		DBpool.Close()
		log.Fatal("Unable to connect to database:", err)
	}

	log.Println("Successfully connected to Chopwise database!")
}
