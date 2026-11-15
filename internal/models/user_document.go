package models

import "time"

type UserDocument struct {
	ID              int64      `json:"id"`
	UserID          int64      `json:"user_id"`
	DocumentType    string     `json:"document_type"`
	FileURL         string     `json:"file_url"`
	Status          string     `json:"status"`
	VerifiedBy      *int64     `json:"verified_by"`
	VerifiedAt      *time.Time `json:"verified_at"`
	RejectionReason *string    `json:"rejection_reason"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}
