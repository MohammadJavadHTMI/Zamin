package repository

import (
	"context"
	"fmt"

	"zamin/internal/models"
)

// ---------------- insert

func InsertIntoLandImages(ctx context.Context, images []models.LandImage, landID int64, tx DBTX) error {
	if landID <= 0 {
		return fmt.Errorf("invalid land ID")
	}

	if len(images) == 0 {
		return nil
	}

	query := insertImages
	args := make([]any, 0, len(images)*6)

	for i, img := range images {
		if i > 0 {
			query += ","
		}

		query += fmt.Sprintf(
			"($%d, $%d, $%d, $%d, $%d, $%d)",
			i*6+1, i*6+2, i*6+3, i*6+4, i*6+5, i*6+6,
		)

		args = append(args,
			landID,
			img.StorageKey,
			img.AltText,
			img.SortOrder,
			img.IsPrimary,
			img.CreatedAt,
		)
	}

	_, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to insert land images: %w", err)
	}

	return nil
}

// ---------------- query

const insertImages = `
	INSERT INTO land_images (
		land_id, storage_key, alt_text,
		sort_order, is_primary, created_at
	) VALUES
`

const queryImages = `
	SELECT id, land_id, storage_key, alt_text,
	       sort_order, is_primary, created_at
	FROM land_images
`

const deleteImages = "DELETE FROM land_images"

func GetImagesByLandID(ctx context.Context, landID int64, db DBTX) ([]models.LandImage, error) {
	if landID <= 0 {
		return nil, fmt.Errorf("invalid land ID")
	}

	query := queryImages + " WHERE land_id = $1 ORDER BY sort_order ASC"

	return QueryImages(ctx, query, []any{landID}, db)
}

func GetImagesByLandIDs(ctx context.Context, landIDs []int64, db DBTX) ([]models.LandImage, error) {
	if len(landIDs) == 0 {
		return []models.LandImage{}, nil
	}

	query := queryImages + " WHERE land_id = ANY($1) ORDER BY land_id, sort_order"

	return QueryImages(ctx, query, []any{landIDs}, db)
}

func QueryImages(ctx context.Context, query string, args []any, db DBTX) ([]models.LandImage, error) {
	return queryRows(ctx, query, args, db, scanImage)
}

func scanImage(row Scanner) (models.LandImage, error) {
	var image models.LandImage

	err := row.Scan(
		&image.ID,
		&image.LandID,
		&image.StorageKey,
		&image.AltText,
		&image.SortOrder,
		&image.IsPrimary,
		&image.CreatedAt,
	)
	if err != nil {
		return models.LandImage{}, err
	}

	return image, nil
}

// ---------------- update

func ReplaceLandImages(ctx context.Context, images []models.LandImage, landID int64, tx DBTX) error {
	if landID <= 0 {
		return fmt.Errorf("invalid land ID")
	}

	if err := DeleteImagesByLandID(ctx, landID, tx); err != nil {
		return err
	}

	return InsertIntoLandImages(ctx, images, landID, tx)
}

func DeleteImagesByLandID(ctx context.Context, landID int64, tx DBTX) error {
	if landID <= 0 {
		return fmt.Errorf("invalid land ID")
	}

	_, err := tx.ExecContext(ctx, deleteImages+" WHERE land_id = $1", landID)
	if err != nil {
		return fmt.Errorf("failed to delete land images: %w", err)
	}

	return nil
}
