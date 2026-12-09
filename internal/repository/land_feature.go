package repository

import (
	"context"
	"fmt"

	"zamin/internal/models"
)

const insertFeatures = `
	INSERT INTO land_features (land_id, feature_id)
	VALUES
`

const queryFeature = `
	SELECT lf.land_id, f.name, f.slug, lf.created_at
	FROM land_features lf
	INNER JOIN features f ON f.id = lf.feature_id
`

const deleteFeatures = "DELETE FROM land_features"

func InsertLandFeatures(ctx context.Context, features []models.LandFeature, landID int64, tx DBTX) error {
	if landID <= 0 {
		return fmt.Errorf("invalid land ID")
	}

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

	_, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to insert land features: %w", err)
	}

	return nil
}

func GetLandFeatureByLandID(ctx context.Context, landID int64, db DBTX) ([]models.LandFeature, error) {
	if landID <= 0 {
		return nil, fmt.Errorf("invalid land ID")
	}

	query := queryFeature + " WHERE lf.land_id = $1"

	return QueryFeature(ctx, query, []any{landID}, db)
}

func QueryFeature(ctx context.Context, query string, args []any, db DBTX) ([]models.LandFeature, error) {
	return queryRows(ctx, query, args, db, scanFeature)
}

func scanFeature(row Scanner) (models.LandFeature, error) {
	var feature models.LandFeature

	err := row.Scan(
		&feature.LandID,
		&feature.Name,
		&feature.Slug,
		&feature.CreatedAt,
	)
	if err != nil {
		return models.LandFeature{}, err
	}

	return feature, nil
}

func GetFeaturesByLandIDs(ctx context.Context, landIDs []int64, db DBTX) ([]models.LandFeature, error) {
	if len(landIDs) == 0 {
		return []models.LandFeature{}, nil
	}

	query := queryFeature + `
		WHERE lf.land_id = ANY($1)
		ORDER BY lf.land_id, lf.feature_id
	`

	return QueryFeature(ctx, query, []any{landIDs}, db)
}

func ReplaceLandFeatures(ctx context.Context, features []models.LandFeature, landID int64, tx DBTX) error {
	if landID <= 0 {
		return fmt.Errorf("invalid land ID")
	}

	if err := DeleteFeaturesByLandID(ctx, landID, tx); err != nil {
		return err
	}

	return InsertLandFeatures(ctx, features, landID, tx)
}

func DeleteFeaturesByLandID(ctx context.Context, landID int64, tx DBTX) error {
	if landID <= 0 {
		return fmt.Errorf("invalid land ID")
	}

	_, err := tx.ExecContext(ctx, deleteFeatures+" WHERE land_id = $1", landID)
	if err != nil {
		return fmt.Errorf("failed to delete land features: %w", err)
	}

	return nil
}
