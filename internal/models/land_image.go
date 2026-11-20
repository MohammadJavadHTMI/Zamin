package models

import "time"

type LandImage struct {
	ID         int64     `json:"id"`
	LandID     int64     `json:"landId"`
	StorageKey string    `json:"storageKey"`
	AltText    *string   `json:"altText"`
	SortOrder  int       `json:"sortOrder"`
	IsPrimary  bool      `json:"isPrimary"`
	CreatedAt  time.Time `json:"createdAt"`
}
