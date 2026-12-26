package main

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func createTables(db *pgxpool.Pool) {
	query := `
		CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL,
			email TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL,
			role TEXT NOT NULL DEFAULT 'user',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);

		CREATE TABLE IF NOT EXISTS houses (
			id SERIAL PRIMARY KEY,
			owner_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			occupants INT NOT NULL DEFAULT 0,
			price_per_night INT NOT NULL DEFAULT 0,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);

		CREATE TABLE IF NOT EXISTS bookings (
			id SERIAL PRIMARY KEY,
			user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			house_id INT NOT NULL REFERENCES houses(id) ON DELETE CASCADE,
			nights INT NOT NULL CHECK (nights > 0),
			status TEXT NOT NULL DEFAULT 'pending',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);

		CREATE TABLE IF NOT EXISTS payments (
			id SERIAL PRIMARY KEY,
			booking_id INT UNIQUE NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
			amount INT NOT NULL,
			provider TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'pending',
			external_ref TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`

	_, err := db.Exec(context.Background(), query)
	if err != nil {
		log.Fatal("failed to create tables:", err)
	}
}
