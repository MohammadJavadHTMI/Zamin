package models

import "time"

type Land struct {
	ID          int64   `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	AreaSqm     float64 `json:"areaSqm"`
	Price       int64   `json:"price"`
	Address     *string `json:"address"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	MapLink     *string `json:"mapLink"`
	Status      string  `json:"status"`

	Images       []LandImage       `json:"images"`
	Translations []LandTranslation `json:"translations"`
	Features     []LandFeature     `json:"features"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
type UpdateLand struct {
	LandInfo     UpdateLandInfo
	Images       []LandImage
	Features     []LandFeature
	Translations []LandTranslation
}
type UpdateLandInfo struct {
	ID          int64     `json:"id"`
	Title       *string   `json:"title"`
	Description *string   `json:"description"`
	AreaSqm     *float64  `json:"areaSqm"`
	Price       *int64    `json:"price"`
	Address     *string   `json:"address"`
	Latitude    *float64  `json:"latitude"`
	Longitude   *float64  `json:"longitude"`
	MapLink     *string   `json:"mapLink"`
	Status      *string   `json:"status"`
	UpdatedAt   time.Time `json:"updatedAt"`
}
type LandFilter struct {
	Status   *string
	MinPrice *int64
	MaxPrice *int64
	MinArea  *float64
	MaxArea  *float64
}
type LandSearch struct {
	Search      *string
	Title       *string
	Description *string
	Address     *string
	Filter      LandFilter
}
