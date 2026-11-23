package repository

import (
	"database/sql"
	"fmt"
	"zamin/internal/models"
)

func InsertIntoLandImages(landImages []models.LandImage, landID int64, tx *sql.Tx) error {
	if len(landImages) == 0 {
		return nil
	}

	query := `
		INSERT INTO land_images (
			land_id,
			storage_key,
			alt_text,
			sort_order,
			is_primary,
			created_at
		)
		VALUES
	`

	args := make([]any, 0, len(landImages)*6)

	for i, img := range landImages {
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

	_, err := tx.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("failed to insert land images: %w", err)
	}

	return nil
}
