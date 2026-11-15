package models

import "time"

type LandImage struct {
	ID         int64     `json:"id"`
	LandID     int64     `json:"land_id"`
	StorageKey string    `json:"storage_key"`
	AltText    *string   `json:"alt_text"`
	SortOrder  int       `json:"sort_order"`
	IsPrimary  bool      `json:"is_primary"`
	CreatedAt  time.Time `json:"created_at"`
}
