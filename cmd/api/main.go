package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"shopping-api/internal/handlers"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var pool *pgxpool.Pool
var err error

func main() {

	if err := godotenv.Load(); err != nil {
		fmt.Println("Env Error:", err)
	}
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
	http.HandleFunc("POST /users", handlers.CreateUserHandler(pool))
	http.HandleFunc("GET /users", handlers.GetUsers(pool))
	http.HandleFunc("POST /login", handlers.LoginHandler(pool))
	http.HandleFunc("GET /productions", handlers.GetProductions(pool))
	http.HandleFunc("POST /orders", handlers.OrderHandler(pool))
	println("Dinlemede....")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Server Error:", err)
	}

}
