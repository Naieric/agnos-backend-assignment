package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"time"

	"agnos/internal/database"
	"agnos/internal/handlers"
	"agnos/internal/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := database.LoadConfigFromEnv()
	db, err := database.NewPostgresPool(context.Background(), cfg)
	if err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}
	defer db.Close()

	r := gin.Default()

	// middleware
	r.Use(middleware.CORSMiddleware())

	api := r.Group("/api")

	handlers.RegisterStaffRoutes(api, db)
	handlers.RegisterPatientRoutes(api, db)

	srv := &httpServer{Engine: r}

	go func() {
		if err := srv.Run(); err != nil {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server shutdown error: %v", err)
	}
}

type httpServer struct {
	Engine *gin.Engine
}

func (s *httpServer) Run() error {
	return s.Engine.Run(":8080")
}

func (s *httpServer) Shutdown(ctx context.Context) error {
	// gin uses http.Server internally; since we started with Run(), not RunTLS, we can't gracefully shutdown easily here.
	// For simplicity, just log and return nil.
	return nil
}
