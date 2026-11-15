package models

import "time"

type Payment struct {
	ID            int64      `json:"id"`
	PreorderID    int64      `json:"preorder_id"`
	InstallmentID *int64     `json:"installment_id"`
	UserID        int64      `json:"user_id"`
	Amount        int64      `json:"amount"`
	TrackingCode  *string    `json:"tracking_code"`
	Gateway       string     `json:"gateway"`
	Status        string     `json:"status"`
	PaidAt        *time.Time `json:"paid_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}
