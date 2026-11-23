package repository

import (
	"database/sql"
	"fmt"
	"zamin/internal/models"
)

func InsertIntoLandTranslation(landTranslations []models.LandTranslation, landID int64, tx *sql.Tx) error {
	if len(landTranslations) == 0 {
		return nil
	}
	query := `INSERT INTO land_translation (
		land_id,
		language_code,
		title,
		description,
		created_at,
		updated_at
		) VALUES`

	args := make([]any, 0, len(landTranslations)*6)

	for i, tl := range landTranslations {

		if i > 0 {
			query += ","
		}

		query += fmt.Sprintf(
			"($%d, $%d, $%d, $%d, $%d, $%d)",
			i*6+1, i*6+2, i*6+3, i*6+4, i*6+5, i*6+6,
		)

		args = append(args,
			landID,
			tl.LanguageCode,
			tl.Title,
			tl.Description,
			tl.CreatedAt,
			tl.UpdatedAt,
		)
	}
	_, err := tx.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("failed to insert land translations: %w", err)
	}

	return nil
}
