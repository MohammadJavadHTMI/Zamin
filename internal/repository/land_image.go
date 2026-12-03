package repository

import (
	"database/sql"
	"fmt"
	"zamin/internal/models"
)

// ---------------- insert
func InsertIntoLandImages(landImages []models.LandImage, landID int64, tx *sql.Tx) error {
	if len(landImages) == 0 {
		return nil
	}
	query := insertImages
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

func GetImagesByLandIDs(landIDs []int64, db *sql.DB) ([]models.LandImage, error) {
	if len(landIDs) == 0 {
		return []models.LandImage{}, nil
	}
	query := queryImages + " WHERE land_id = ANY($1) ORDER BY land_id, sort_order"
	return QueryImages(query, []any{landIDs}, db)
}

// ---------------- query
const insertImages = "INSERT INTO land_images (land_id, storage_key, alt_text, sort_order, is_primary, created_at ) VALUES "
const queryImages = "SELECT id,land_id,storage_key,alt_text,sort_order,id_primary,created_at FROM land_images ORDER BY sort_order ASC"
const deleteImages = "DELETE FROM land_images "

func GetImagesByLandID(landID int64, db *sql.DB) ([]models.LandImage, error) {
	query := queryImages + "WHERE land_id = $1"
	return QueryImages(query, []any{landID}, db)
}
func QueryImages(query string, args []any, db *sql.DB) ([]models.LandImage, error) {
	var images []models.LandImage
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var image models.LandImage
		err := rows.Scan(&image.ID, &image.LandID, &image.StorageKey, &image.AltText, &image.SortOrder, &image.IsPrimary, &image.CreatedAt)
		if err != nil {
			return nil, err
		}
		images = append(images, image)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return images, nil
}

// ---------------- update

func ReplaceLandImages(images []models.LandImage, landID int64, tx *sql.Tx) error {
	if landID <= 0 {
		return fmt.Errorf("invalid land ID")
	}

	if err := DeleteImagesByLandID(landID, tx); err != nil {
		return err
	}

	return InsertIntoLandImages(images, landID, tx)
}

func DeleteImagesByLandID(landID int64, tx *sql.Tx) error {
	if landID <= 0 {
		return fmt.Errorf("invalid land ID")
	}

	_, err := tx.Exec(deleteImages+" WHERE land_id = $1", landID)
	if err != nil {
		return fmt.Errorf("failed to delete land images: %w", err)
	}

	return nil
}
