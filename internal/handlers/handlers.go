package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"shopping-api/internal/dto"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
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

func OrderHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		var input dto.InputOrders
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "Invalid Json", http.StatusBadGateway)
			return
		}
		if len(input.Items) == 0 {
			http.Error(w, "Productions have to filled....", http.StatusBadRequest)
			return
		}
		sort.Slice(input.Items, func(i, j int) bool { return input.Items[i].ProductionsId < input.Items[j].ProductionsId })
		tx, err := pool.Begin(ctx) //<--- Transaction Begin
		if err != nil {
			http.Error(w, "Server Error:Begin Not Started", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback(ctx) //<---Transaction Rollback

		type pricedItems struct {
			ProductionsId int
			Amount        int
			UnitPrice     decimal.Decimal
		}
		priced := make([]dto.OrdersItemsOutput, 0, len(input.Items))
		totalPrice := decimal.Zero

		for _, item := range input.Items {
			if item.Amount <= 0 {
				http.Error(w, "Must amount > 0", http.StatusBadRequest)
				return
			}
			var price decimal.Decimal
			var newstock int
			err := tx.QueryRow(ctx, "UPDATE productions SET stock=stock-$1 WHERE id=$2 AND stock>=$1 RETURNING price,stock", item.Amount, item.ProductionsId).Scan(&price, &newstock)
			if err == pgx.ErrNoRows {
				var stock int
				_ = tx.QueryRow(ctx, "SELECT stock FROM productions WHERE id=$1", item.ProductionsId).Scan(&stock)
				http.Error(w, fmt.Sprintf("Yetersiz stock:Urun:%d-%d kaldi, sen %d bu kadar istedin", item.ProductionsId, stock, item.Amount), http.StatusConflict)
				return
			}
			if err != nil {
				fmt.Println("Update Error:", err)
				http.Error(w, "Server Error", http.StatusInternalServerError)
				return
			}

			priced = append(priced, dto.OrdersItemsOutput{
				ProductionsId: item.ProductionsId,
				Amount:        item.Amount,
				UnitPrice:     price,
			})
			totalPrice = totalPrice.Add(price.Mul(decimal.NewFromInt(int64(item.Amount))))

		}
		//Orders INSERT ADD

		var orderID int
		var createdAt time.Time
		err = tx.QueryRow(ctx, "INSERT INTO orders(user_id,all_price)VALUES($1,$2) RETURNING id,created_at", input.UserId, totalPrice).Scan(&orderID, &createdAt) //<----Hata Kontrolu
		if err != nil {
			fmt.Println("Error code:", err)
			http.Error(w, "Server Error:Insert orders", http.StatusInternalServerError)
			return
		}
		for _, p := range priced {
			_, err = tx.Exec(ctx, "INSERT INTO order_items(order_id,productions_id,amount,unit_price) VALUES($1,$2,$3,$4)", orderID, p.ProductionsId, p.Amount, p.UnitPrice)
			if err != nil {
				fmt.Println("Error code:", err)
				http.Error(w, "Server Error:Insert items", http.StatusInternalServerError)
				return
			}
		}
		if err := tx.Commit(ctx); err != nil {
			fmt.Println("Error code:", err)
			http.Error(w, "Server Error:Commit Not Completed", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(dto.OutputOrders{
			Id:        orderID,
			UserId:    input.UserId,
			AllPrice:  totalPrice,
			Items:     priced,
			CreatedAt: createdAt,
		})
	}
}
