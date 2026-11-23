package repository

import (
	"database/sql"
	"fmt"
	"zamin/internal/models"
)

func InsertLandFeatures(landFeatures []models.LandFeature, landID int64, tx *sql.Tx) error {
	if len(landFeatures) == 0 {
		return nil
	}

	query := `
		INSERT INTO land_features (
			land_id,
			feature_id
		)
		VALUES
	`

	args := make([]any, 0, len(landFeatures)*2)

	for i, feature := range landFeatures {
		if i > 0 {
			query += ","
		}

		query += fmt.Sprintf("($%d, $%d)", i*2+1, i*2+2)

		args = append(args, landID, feature.FeatureID)
	}

	_, err := tx.Exec(query, args...)
	return err
}
