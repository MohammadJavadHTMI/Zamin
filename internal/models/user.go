package models

import "time"

type User struct {
	ID              int64      `json:"id"`
	FirstName       string     `json:"firstName"`
	LastName        string     `json:"lastName"`
	Phone           string     `json:"phone"`
	Email           *string    `json:"email"`
	NationalID      *string    `json:"nationalId"`
	PasswordHash    *string    `json:"-"`
	PhoneVerifiedAt *time.Time `json:"phoneVerifiedAt"`
	IsActive        bool       `json:"isActive"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
	DeletedAt       *time.Time `json:"deletedAt,omitempty"`
	Roles           []string   `json:"roles"`
}

type UpdateUser struct {
	ID         int64   `id`
	FirstName  *string `json:"firstName"`
	LastName   *string `json:"lastName"`
	Phone      *string `json:"phone"`
	Email      *string `json:"email"`
	NationalID *string `json:"nationalId"`
}
