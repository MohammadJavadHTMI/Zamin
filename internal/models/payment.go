package models

import "time"

type Payment struct {
	ID            int64      `json:"id"`
	PreorderID    int64      `json:"preorderId"`
	InstallmentID *int64     `json:"installmentId"`
	UserID        int64      `json:"userId"`
	Amount        int64      `json:"amount"`
	TrackingCode  *string    `json:"trackingCode"`
	Gateway       string     `json:"gateway"`
	Status        string     `json:"status"`
	PaidAt        *time.Time `json:"paidAt"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
}
