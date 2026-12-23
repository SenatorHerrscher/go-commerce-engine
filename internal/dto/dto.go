package dto

import (
	"time"

	"github.com/shopspring/decimal"
)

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
	Price      decimal.Decimal        `json:"price"`
	Stock      int                    `json:"stock"`
	Features   map[string]interface{} `json:"features"`
	Created_at time.Time              `json:"created_at"`
}

// alisveris verisi gonder
type OrdersItemsInput struct {
	ProductionsId int `json:"productions_id"`
	Amount        int `json:"amount"`
}
type InputOrders struct {
	UserId int                `json:"user_id"` //<-- JWT buraya
	Items  []OrdersItemsInput `json:"items"`
}
type OrdersItemsOutput struct {
	ProductionsId int             `json:"productions_id"`
	Amount        int             `json:"amount"`
	UnitPrice     decimal.Decimal `json:"unitprice"`
}
type OutputOrders struct {
	Id        int                 `json:"id"`
	UserId    int                 `json:"user_id"`
	UserName  string              `json:"username,omitempty"` //<-- null gelirse atla
	AllPrice  decimal.Decimal     `json:"allprice"`
	Items     []OrdersItemsOutput `json:"items"`
	CreatedAt time.Time           `json:"created_at"`
}
