package models

import "time"

type ContactMessage struct {
	ID         int64      `json:"id"`
	UserID     *int64     `json:"user_id"`
	Name       string     `json:"name"`
	Email      *string    `json:"email"`
	Phone      *string    `json:"phone"`
	Subject    *string    `json:"subject"`
	Message    string     `json:"message"`
	Status     string     `json:"status"`
	AnsweredBy *int64     `json:"answered_by"`
	AnsweredAt *time.Time `json:"answered_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}
