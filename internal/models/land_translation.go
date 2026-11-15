package models

import "time"

type LandTranslation struct {
	ID           int64     `json:"id"`
	LandID       int64     `json:"land_id"`
	LanguageCode string    `json:"language_code"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
