package models

import "time"

type ContactMessage struct {
	ID         int64      `json:"id"`
	UserID     *int64     `json:"userId"`
	Name       string     `json:"name"`
	Email      *string    `json:"email"`
	Phone      *string    `json:"phone"`
	Subject    *string    `json:"subject"`
	Message    string     `json:"message"`
	Status     string     `json:"status"`
	AnsweredBy *int64     `json:"answeredBy"`
	AnsweredAt *time.Time `json:"answeredAt"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
}
