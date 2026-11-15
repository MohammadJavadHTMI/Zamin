package models

import "time"

type Installment struct {
	ID                int64      `json:"id"`
	PreorderID        int64      `json:"preorder_id"`
	InstallmentNumber int        `json:"installment_number"`
	Amount            int64      `json:"amount"`
	DueDate           time.Time  `json:"due_date"`
	Status            string     `json:"status"`
	PaidAt            *time.Time `json:"paid_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}
