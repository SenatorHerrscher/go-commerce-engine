package dto

import "time"

// giris yap
type InputUser struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}
type OutputUser struct {
	Id         int       `json:"id"`
	Name       string    `json:"name"`
	Role       string    `json:"role"`
	Email      string    `json:"email"`
	Created_at time.Time `json:"created_at"`
}

type InputLogin struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type OutputLogin struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}
type OnputProduction struct {
	Id         int                    `json:"id"`
	Name       string                 `json:"name"`
	Price      float64                `json:"price"`
	Stock      int                    `json:"stock"`
	Features   map[string]interface{} `json:"features"`
	Created_at time.Time              `json:"created_at"`
}

// alisveris verisi gonder
type InputOrders struct {
	UserId        int `json:"user_id"` //<---JWT is gonna change that....
	ProductionsId int `json:"productions_id"`
	Amount        int `json:"amount"`
}
type OutputOrders struct {
	ID             int       `json:"id"`
	User_id        int       `json:"user_id"`
	Productions_id int       `json:"productions_id"`
	Amount         int       `json:"amount"`
	AllPrice       float64   `json:"all_price"`
	CreatedAt      time.Time `json:"created_at"`
}
