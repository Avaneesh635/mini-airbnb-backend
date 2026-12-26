package main

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func connectDB() *pgxpool.Pool {
	_ = godotenv.Load()

	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL not set")
	}

	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		log.Fatal("unable to create pool:", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		log.Fatal("unable to ping the database", err)
	}

	return pool

}
