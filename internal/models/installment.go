package models

import "time"

type Installment struct {
	ID                int64      `json:"id"`
	PreorderID        int64      `json:"preorderId"`
	InstallmentNumber int        `json:"installmentNumber"`
	Amount            int64      `json:"amount"`
	DueDate           time.Time  `json:"dueDate"`
	Status            string     `json:"status"`
	PaidAt            *time.Time `json:"paidAt"`
	CreatedAt         time.Time  `json:"createdAt"`
	UpdatedAt         time.Time  `json:"updatedAt"`
}
