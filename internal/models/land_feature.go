package models

import "time"

type LandFeature struct {
	LandID    int64     `json:"landId"`
	FeatureID int64     `json:"featureId"`
	CreatedAt time.Time `json:"createdAt"`
}
