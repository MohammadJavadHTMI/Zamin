package repository

import (
	"database/sql"
	"fmt"
	"zamin/internal/models"
)

func InsertLandFeatures(features []models.LandFeature, landID int64, tx *sql.Tx) error {
	if len(features) == 0 {
		return nil
	}

	query := insertFeatures

	args := make([]any, 0, len(features)*2)

	for i, feature := range features {
		if i > 0 {
			query += ","
		}

		query += fmt.Sprintf("($%d, $%d)", i*2+1, i*2+2)

		args = append(args, landID, feature.ID)
	}

	_, err := tx.Exec(query, args...)
	return err
}

const insertFeatures = " INSERT INTO land_features ( land_id, feature_id )  VALUES "
const queryFeature = "SELECT lf.land_id,f.name,f.slug,lf.created_at FROM land_features lf  INNER JOIN  features f  ON f.id = lf.feature_id "
const deleteFeatures = "DELETE FROM land_features "

func GetLandFeatureByLandID(land_id int64, db *sql.DB) ([]models.LandFeature, error) {
	query := queryFeature + "WHERE lf.land_id = $1"
	return QueryFeature(query, []any{land_id}, db)
}
func QueryFeature(query string, args []any, db *sql.DB) ([]models.LandFeature, error) {
	var features []models.LandFeature
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var feature models.LandFeature
		err := rows.Scan(&feature.LandID, &feature.Name, &feature.Slug, &feature.CreatedAt)
		if err != nil {
			return nil, err
		}
		features = append(features, feature)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return features, nil
}
func GetFeaturesByLandIDs(landIDs []int64, db *sql.DB) ([]models.LandFeature, error) {
	if len(landIDs) == 0 {
		return []models.LandFeature{}, nil
	}
	query := queryFeature + " WHERE land_id = ANY($1) ORDER BY land_id, feature_id"
	return QueryFeature(query, []any{landIDs}, db)
}

func ReplaceLandFeatures(features []models.LandFeature, landID int64, tx *sql.Tx) error {
	if landID <= 0 {
		return fmt.Errorf("invalid land ID")
	}

	if err := DeleteFeaturesByLandID(landID, tx); err != nil {
		return err
	}

	return InsertLandFeatures(features, landID, tx)
}

func DeleteFeaturesByLandID(landID int64, tx *sql.Tx) error {
	if landID <= 0 {
		return fmt.Errorf("invalid land ID")
	}

	_, err := tx.Exec(deleteFeatures+" WHERE land_id = $1", landID)
	if err != nil {
		return fmt.Errorf("failed to delete land features: %w", err)
	}

	return nil
}
