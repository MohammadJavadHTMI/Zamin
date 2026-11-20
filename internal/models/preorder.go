package models

import "time"

type Preorder struct {
	ID        int64     `json:"id"`
	LandID    int64     `json:"landId"`
	UserID    int64     `json:"userId"`
	Amount    int64     `json:"amount"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
