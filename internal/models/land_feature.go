package models

import "time"

type LandFeature struct {
	LandID    int64     `json:"land_id"`
	FeatureID int64     `json:"feature_id"`
	CreatedAt time.Time `json:"created_at"`
}
