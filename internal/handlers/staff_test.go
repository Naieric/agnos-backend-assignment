package handlers

import (
	"context"
	"testing"
	"time"

	"agnos/internal/database"
	"agnos/internal/utils"

	"github.com/jackc/pgx/v5/pgxpool"
)

func setupTestDB(t *testing.T) *pgxpool.Pool {
	cfg := database.Config{
		Host:     "localhost",
		Port:     "5432",
		User:     "postgres",
		Password: "postgres",
		DBName:   "agnos_test",
		SSLMode:  "disable",
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := database.NewPostgresPool(ctx, cfg)
	if err != nil {
		t.Fatalf("db conn: %v", err)
	}
	return pool
}

func TestLoginGenerateJWT(t *testing.T) {
	// unit test for GenerateJWT
	token, err := utils.GenerateJWT(1, 2)
	if err != nil || token == "" {
		t.Fatalf("failed to generate token: %v", err)
	}
}
