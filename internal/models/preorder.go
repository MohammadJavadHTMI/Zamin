package models

import "time"

type Preorder struct {
	ID        int64     `json:"id"`
	LandID    int64     `json:"land_id"`
	UserID    int64     `json:"user_id"`
	Amount    int64     `json:"amount"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
