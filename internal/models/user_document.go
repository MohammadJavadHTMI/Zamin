package models

import "time"

type UserDocument struct {
	ID              int64      `json:"id"`
	UserID          int64      `json:"userId"`
	DocumentType    string     `json:"documentType"`
	FileURL         string     `json:"fileUrl"`
	Status          string     `json:"status"`
	VerifiedBy      *int64     `json:"verifiedBy"`
	VerifiedAt      *time.Time `json:"verifiedAt"`
	RejectionReason *string    `json:"rejectionReason"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}
