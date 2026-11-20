package models

import "time"

type User struct {
	ID              int64      `json:"id"`
	FirstName       string     `json:"first_name"`
	LastName        string     `json:"last_name"`
	Phone           string     `json:"phone"`
	Email           *string    `json:"email"`
	NationalID      *string    `json:"national_id"`
	PasswordHash    *string    `json:"-"`
	PhoneVerifiedAt *time.Time `json:"phone_verified_at"`
	IsActive        bool       `json:"is_active"`
	Roles           []string   `json:"roles"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}
type UpdateUser struct {
	ID         int64   `json:"id"`
	FirstName  *string `json:"first_name"`
	LastName   *string `json:"last_name"`
	Phone      *string `json:"phone"`
	Email      *string `json:"email"`
	NationalID *string `json:"national_id"`
}
