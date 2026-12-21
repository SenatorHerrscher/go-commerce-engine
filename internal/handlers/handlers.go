package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"shopping-api/internal/dto"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateUserHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		var input dto.InputUser
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "Invalid Json", http.StatusBadRequest)
			return
		}
		var id int
		var role string
		var created_at time.Time
		err := pool.QueryRow(ctx, "INSERT INTO users(name, email, password) VALUES($1,$2,$3) RETURNING id,role,created_at", input.Name, input.Email, input.Password).Scan(&id, &role, &created_at)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				http.Error(w, "This email already using", http.StatusConflict) //409 Error code
				return
			}

			if errors.As(err, &pgErr) && pgErr.Code == "23502" {
				http.Error(w, "You have to fill all neceassery informs", http.StatusBadRequest) //400 error code
				return
			}

			log.Println("Server Error Code:", err)
			http.Error(w, "Server Error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated) //201 http Code
		json.NewEncoder(w).Encode(dto.OutputUser{Id: id, Name: input.Name, Role: role, Created_at: created_at})
	}
}

func GetUsers(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		rows, err := pool.Query(ctx, "SELECT id,name,email,role,created_at FROM users;")
		if err != nil {
			http.Error(w, "Query doesnt not filled", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		users := []dto.OutputUser{}
		for rows.Next() {
			var u dto.OutputUser
			if err := rows.Scan(&u.Id, &u.Name, &u.Email, &u.Role, &u.Created_at); err != nil {
				fmt.Println("Scan hatası:", err)
				continue
			}
			users = append(users, u)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(users)
	}
}

func LoginHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		var input dto.InputLogin
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "Invalid Json", http.StatusBadRequest)
			return
		}

		var id int
		var name, role string
		err := pool.QueryRow(ctx, "SELECT id,name,role FROM users WHERE email=$1 AND password=$2", input.Email, input.Password).Scan(&id, &name, &role)
		if err == pgx.ErrNoRows {
			http.Error(w, "Email Or Password Not Correct...", http.StatusUnauthorized) //401 error code
			return
		}
		if err != nil {
			http.Error(w, "DataBase Error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(dto.OutputLogin{Id: id, Name: name, Role: role})
	}
}
func GetProductions(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		rows, err := pool.Query(ctx, "SELECT id,name,price,stock,features,created_at FROM productions ORDER BY id;")
		if err != nil {
			http.Error(w, "Server Error", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		producitons := []dto.OnputProduction{}
		for rows.Next() {
			var p dto.OnputProduction
			if err := rows.Scan(&p.Id, &p.Name, &p.Price, &p.Stock, &p.Features, &p.Created_at); err != nil {
				fmt.Println("Scan error:", err)
				continue
			}
			producitons = append(producitons, p)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(producitons)
	}

}
