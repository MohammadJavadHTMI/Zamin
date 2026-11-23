package models

import "time"

type LandFeature struct {
	ID        int64     `json:"id"`
	LandID    int64     `json:"landID"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"createdAt"`
}
