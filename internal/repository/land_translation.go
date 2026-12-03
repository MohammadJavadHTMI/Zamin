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

const queryTranslations = "SELECT id,land_id,language_code,title,description,created_at,updated_at FROM land_translations"
const deleteTranslations = "DELETE FROM land_images "

func GetLandTranslationByLandID(land_id int64, db *sql.DB) ([]models.LandTranslation, error) {
	query := queryTranslations + "WHERE land_id = $1"
	return QueryTranslations(query, []any{land_id}, db)
}
func QueryTranslations(query string, args []any, db *sql.DB) ([]models.LandTranslation, error) {
	var translations []models.LandTranslation
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var translation models.LandTranslation
		err := rows.Scan(&translation.ID, &translation.LandID, &translation.LanguageCode, &translation.Title, &translation.Description, &translation.CreatedAt, &translation.UpdatedAt)
		if err != nil {
			return nil, err
		}
		translations = append(translations, translation)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return translations, nil
}
func GetTranslationsByLandIDs(landIDs []int64, db *sql.DB) ([]models.LandTranslation, error) {
	if len(landIDs) == 0 {
		return []models.LandTranslation{}, nil
	}
	query := queryTranslations + " WHERE land_id = ANY($1) ORDER BY land_id, language_code"
	return QueryTranslations(query, []any{landIDs}, db)
}

func ReplaceLandTranslations(translations []models.LandTranslation, landID int64, tx *sql.Tx) error {
	if landID <= 0 {
		return fmt.Errorf("invalid land ID")
	}

	if err := DeleteTranslationsByLandID(landID, tx); err != nil {
		return err
	}

	return InsertIntoLandTranslation(translations, landID, tx)
}

func DeleteTranslationsByLandID(landID int64, tx *sql.Tx) error {
	if landID <= 0 {
		return fmt.Errorf("invalid land ID")
	}

	_, err := tx.Exec(deleteTranslations+" WHERE land_id = $1", landID)
	if err != nil {
		return fmt.Errorf("failed to delete land translations: %w", err)
	}

	return nil
}
