package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"shopping-api/internal/auth"
	"shopping-api/internal/dto"
	"shopping-api/internal/middleware"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
	"golang.org/x/crypto/bcrypt"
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
		hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			log.Println("bcrypt hata:", err)
			http.Error(w, "Server Error", http.StatusInternalServerError)
			return
		}
		var id int
		var role string
		var created_at time.Time
		err = pool.QueryRow(ctx, "INSERT INTO users(name, email, password) VALUES($1,$2,$3) RETURNING id,role,created_at", input.Name, input.Email, string(hashed)).Scan(&id, &role, &created_at)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				http.Error(w, "This email already using", http.StatusConflict)
				return
			}
			if errors.As(err, &pgErr) && pgErr.Code == "23502" {
				http.Error(w, "You have to fill all neceassery informs", http.StatusBadRequest)
				return
			}
			log.Println("Server Error Code:", err)
			http.Error(w, "Server Error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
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
		var name, role, hashed string
		err := pool.QueryRow(ctx, "SELECT id,name,role,password FROM users WHERE email=$1", input.Email).Scan(&id, &name, &role, &hashed)
		if err == pgx.ErrNoRows {
			http.Error(w, "Email Or Password Not Correct...", http.StatusUnauthorized)
			return
		}
		if err != nil {
			fmt.Println("Error Code:", err)
			http.Error(w, "DataBase Error", http.StatusInternalServerError)
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(hashed), []byte(input.Password)); err != nil {
			http.Error(w, "Email or Password Not Correct...", http.StatusUnauthorized)
			return
		}

		token, err := auth.GenerationToken(id, role)
		if err != nil {
			fmt.Println("Error Code", err)
			http.Error(w, "Token Creation Failed", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"id":    id,
			"name":  name,
			"role":  role,
			"token": token,
		})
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

// OrderHandler — user_id artık TOKEN'dan geliyor (body'den DEĞİL)
func OrderHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		// ← YENİ: user_id context'ten
		userID, ok := middleware.GetUserID(r)
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		var input dto.InputOrders
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "Invalid Json", http.StatusBadRequest)
			return
		}
		if len(input.Items) == 0 {
			http.Error(w, "Productions have to filled....", http.StatusBadRequest)
			return
		}
		sort.Slice(input.Items, func(i, j int) bool { return input.Items[i].ProductionsId < input.Items[j].ProductionsId })
		tx, err := pool.Begin(ctx)
		if err != nil {
			http.Error(w, "Server Error:Begin Not Started", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback(ctx)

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

		var orderID int
		var createdAt time.Time
		// ← DEĞİŞTİ: input.UserId → userID
		err = tx.QueryRow(ctx, "INSERT INTO orders(user_id,all_price)VALUES($1,$2) RETURNING id,created_at", userID, totalPrice).Scan(&orderID, &createdAt)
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
			UserId:    userID, // ← DEĞİŞTİ: input.UserId → userID
			AllPrice:  totalPrice,
			Items:     priced,
			CreatedAt: createdAt,
		})
	}
}

// GetOrders — sadece kendi siparişlerini göster (user_id context'ten)
func GetOrders(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := middleware.GetUserID(r)
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		// ← DEĞİŞTİ: WHERE o.user_id = $1 eklendi
		rows, err := pool.Query(ctx, `SELECT o.id,o.user_id, u.name, o.all_price,o.created_at
							FROM orders o
							INNER JOIN users u ON u.id=o.user_id
							WHERE o.user_id = $1
							ORDER BY o.created_at DESC
							LIMIT 50
							;`, userID)

		if err != nil {
			log.Println("Error code:", err)
			http.Error(w, "Server Error:Not Filled orders rows", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		orders := []dto.OutputOrders{}
		ordersID := []int{}

		for rows.Next() {
			var a dto.OutputOrders
			if err := rows.Scan(&a.Id, &a.UserId, &a.UserName, &a.AllPrice, &a.CreatedAt); err != nil {
				fmt.Println("Scan order error:", err)
				continue
			}
			a.Items = []dto.OrdersItemsOutput{}
			orders = append(orders, a)
			ordersID = append(ordersID, a.Id)
		}
		if len(ordersID) == 0 {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(orders)
			return
		}

		itemRows, err := pool.Query(ctx, `SELECT order_id,productions_id,amount,unit_price
										FROM order_items
										WHERE order_id= ANY($1);`, ordersID)
		if err != nil {
			fmt.Println("Error Code:", err)
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
		defer itemRows.Close()

		byOrder := map[int][]dto.OrdersItemsOutput{}
		for itemRows.Next() {
			var orderId int
			var iT dto.OrdersItemsOutput
			if err := itemRows.Scan(&orderId, &iT.ProductionsId, &iT.Amount, &iT.UnitPrice); err != nil {
				fmt.Println("Error code:", err)
				continue
			}
			byOrder[orderId] = append(byOrder[orderId], iT)
		}

		for i := range orders {
			if items, ok := byOrder[orders[i].Id]; ok {
				orders[i].Items = items
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(orders)
	}
}
