package models

import "time"

type LandTranslation struct {
	ID           int64     `json:"id"`
	LandID       int64     `json:"landId"`
	LanguageCode string    `json:"languageCode"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}
