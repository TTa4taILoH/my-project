package model

import "time"

type User struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}
type Product struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	CategoryID  int64     `json:"category_id"`
	Category    string    `json:"category,omitempty"`
	SellerID    int64     `json:"seller_id"`
	Images      []Image   `json:"images,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}
type Image struct {
	ID        int64  `json:"id"`
	URL       string `json:"url"`
	ObjectKey string `json:"-"`
}
type Category struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}
