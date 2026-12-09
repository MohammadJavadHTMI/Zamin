package repository

import (
	"context"
	"fmt"

	"zamin/internal/models"
)

const insertTranslations = `
	INSERT INTO land_translations (
		land_id,
		language_code,
		title,
		description,
		created_at,
		updated_at
	) VALUES
`

const queryTranslations = `
	SELECT id, land_id, language_code, title,
	       description, created_at, updated_at
	FROM land_translations
`

const deleteTranslations = "DELETE FROM land_translations"

func InsertIntoLandTranslation(ctx context.Context, translations []models.LandTranslation, landID int64, tx DBTX) error {
	if landID <= 0 {
		return fmt.Errorf("invalid land ID")
	}

	if len(translations) == 0 {
		return nil
	}

	query := insertTranslations
	args := make([]any, 0, len(translations)*6)

	for i, translation := range translations {
		if i > 0 {
			query += ","
		}

		query += fmt.Sprintf(
			"($%d, $%d, $%d, $%d, $%d, $%d)",
			i*6+1, i*6+2, i*6+3, i*6+4, i*6+5, i*6+6,
		)

		args = append(args,
			landID,
			translation.LanguageCode,
			translation.Title,
			translation.Description,
			translation.CreatedAt,
			translation.UpdatedAt,
		)
	}

	_, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to insert land translations: %w", err)
	}

	return nil
}

func GetLandTranslationByLandID(ctx context.Context, landID int64, db DBTX) ([]models.LandTranslation, error) {
	if landID <= 0 {
		return nil, fmt.Errorf("invalid land ID")
	}

	query := queryTranslations + " WHERE land_id = $1"

	return QueryTranslations(ctx, query, []any{landID}, db)
}

func QueryTranslations(ctx context.Context, query string, args []any, db DBTX) ([]models.LandTranslation, error) {
	return queryRows(ctx, query, args, db, scanTranslation)
}

func scanTranslation(row Scanner) (models.LandTranslation, error) {
	var translation models.LandTranslation

	err := row.Scan(
		&translation.ID,
		&translation.LandID,
		&translation.LanguageCode,
		&translation.Title,
		&translation.Description,
		&translation.CreatedAt,
		&translation.UpdatedAt,
	)
	if err != nil {
		return models.LandTranslation{}, err
	}

	return translation, nil
}

func GetTranslationsByLandIDs(ctx context.Context, landIDs []int64, db DBTX) ([]models.LandTranslation, error) {
	if len(landIDs) == 0 {
		return []models.LandTranslation{}, nil
	}

	query := queryTranslations + `
		WHERE land_id = ANY($1)
		ORDER BY land_id, language_code
	`

	return QueryTranslations(ctx, query, []any{landIDs}, db)
}

func ReplaceLandTranslations(ctx context.Context, translations []models.LandTranslation, landID int64, tx DBTX) error {
	if landID <= 0 {
		return fmt.Errorf("invalid land ID")
	}

	if err := DeleteTranslationsByLandID(ctx, landID, tx); err != nil {
		return err
	}

	return InsertIntoLandTranslation(ctx, translations, landID, tx)
}

func DeleteTranslationsByLandID(ctx context.Context, landID int64, tx DBTX) error {
	if landID <= 0 {
		return fmt.Errorf("invalid land ID")
	}

	_, err := tx.ExecContext(ctx, deleteTranslations+" WHERE land_id = $1", landID)
	if err != nil {
		return fmt.Errorf("failed to delete land translations: %w", err)
	}

	return nil
}
