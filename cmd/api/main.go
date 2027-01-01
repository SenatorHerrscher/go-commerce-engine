package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"shopping-api/internal/auth"
	"shopping-api/internal/handlers"
	"shopping-api/internal/middleware"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Println("Env Error:", err)
	}
	auth.InitJWTSecret()

	connstr := os.Getenv("DATABASE_URL")
	if connstr == "" {
		fmt.Println("Not Found ENV")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, connstr)
	if err != nil {
		fmt.Println("Pool not found:", err)
		os.Exit(1)
	}
	defer pool.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /users", handlers.CreateUserHandler(pool))
	mux.HandleFunc("GET /users", handlers.GetUsers(pool))
	mux.HandleFunc("POST /login", handlers.LoginHandler(pool))
	mux.HandleFunc("GET /productions", handlers.GetProductions(pool))
	mux.Handle("POST /orders", middleware.AuthMiddleware(handlers.OrderHandler(pool)))
	mux.Handle("GET /orders", middleware.AuthMiddleware(handlers.GetOrders(pool)))

	server := &http.Server{
		Addr:              ":8080",
		Handler:           middleware.CORSMiddleware(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       80 * time.Second,
	}

	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErr := make(chan error, 1)
	go func() {
		log.Println(":8080 Port listening....")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("Server Error: %v", err)
			serverErr <- err
		}
	}()

	select {
	case <-signalCtx.Done():
		log.Println("Signal received, shutting down...")
	case err := <-serverErr:
		log.Printf("Server failed to start: %v", err)
		return
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Graceful Shutdown error: %v", err)
		if closeErr := server.Close(); closeErr != nil {
			log.Printf("Server Close Error: %v", closeErr)
		}
	}

	log.Println("Server closed.")
}
