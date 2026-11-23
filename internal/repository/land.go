package repository

import (
	"context"
	"database/sql"
	"fmt"
	"zamin/internal/models"
)

func CreateLand(ctx context.Context, land models.Land, db *sql.DB) (models.Land, error) {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
	})

	if err != nil {
		return models.Land{}, fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer tx.Rollback()
	createdLand, err := InsertIntoLand(land, tx)
	if err != nil {
		return models.Land{}, fmt.Errorf("failed to insert land: %w", err)
	}

	err = InsertIntoLandImages(land.Images, createdLand.ID, tx)
	if err != nil {
		return models.Land{}, fmt.Errorf("failed to insert land images: %w", err)
	}

	err = InsertIntoLandTranslation(land.Translations, createdLand.ID, tx)
	if err != nil {
		return models.Land{}, fmt.Errorf("failed to insert land images: %w", err)
	}
	err = tx.Commit()

	if err != nil {
		return models.Land{}, fmt.Errorf("failed to commit land transaction: %w", err)
	}
	return createdLand, nil
}

func InsertIntoLand(land models.Land, tx *sql.Tx) (models.Land, error) {

	query := `
		INSERT INTO lands (
			title,
			description,
			area_sqm,
			price,
			address,
			latitude,
			longitude,
			map_link,
			status,
			created_at,
			updated_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6,$7, $8, $9, $10, $11
		)
		RETURNING id
	`

	err := tx.QueryRow(
		query,
		land.Title,
		land.Description,
		land.AreaSqm,
		land.Price,
		land.Address,
		land.Latitude,
		land.Longitude,
		land.MapLink,
		land.Status,
		land.CreatedAt,
		land.UpdatedAt,
	).Scan(&land.ID)

	if err != nil {
		return models.Land{}, fmt.Errorf("failed to insert land and retrieve ID: %w", err)
	}

	return land, nil
}
