package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
	"zamin/internal/models"
)

// ---------------- create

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

	if err = InsertIntoLandImages(land.Images, createdLand.ID, tx); err != nil {
		return models.Land{}, fmt.Errorf("failed to insert land images: %w", err)
	}

	if err = InsertIntoLandTranslation(land.Translations, createdLand.ID, tx); err != nil {
		return models.Land{}, fmt.Errorf("failed to insert land images: %w", err)
	}

	if err := InsertLandFeatures(land.Features, createdLand.ID, tx); err != nil {
		return models.Land{}, err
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

// ---------------- updater

func UpdateLand(land models.UpdateLand, db *sql.DB) (models.UpdateLand, error) {

	if land.ID <= 0 {
		return models.UpdateLand{}, fmt.Errorf("invalid land ID")
	}

	query := "UPDATE lands SET "

	var setClauses []string
	var args []any

	if land.Title != nil {
		setClauses = append(setClauses, fmt.Sprintf("title = $%d", len(args)+1))
		args = append(args, *land.Title)
	}

	if land.Description != nil {
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", len(args)+1))
		args = append(args, *land.Description)
	}

	if land.AreaSqm != nil {
		setClauses = append(setClauses, fmt.Sprintf("area_sqm = $%d", len(args)+1))
		args = append(args, *land.AreaSqm)
	}

	if land.Price != nil {
		setClauses = append(setClauses, fmt.Sprintf("price = $%d", len(args)+1))
		args = append(args, *land.Price)
	}

	if land.Address != nil {
		setClauses = append(setClauses, fmt.Sprintf("address = $%d", len(args)+1))
		args = append(args, *land.Address)
	}

	if land.Longitude != nil {
		setClauses = append(setClauses, fmt.Sprintf("longitude = $%d", len(args)+1))
		args = append(args, *land.Longitude)
	}

	if land.Latitude != nil {
		setClauses = append(setClauses, fmt.Sprintf("latitude = $%d", len(args)+1))
		args = append(args, *land.Latitude)
	}

	if land.MapLink != nil {
		setClauses = append(setClauses, fmt.Sprintf("map_link = $%d", len(args)+1))
		args = append(args, *land.MapLink)
	}

	if land.Status != nil {
		setClauses = append(setClauses, fmt.Sprintf("status = $%d", len(args)+1))
		args = append(args, *land.Status)
	}

	if len(setClauses) == 0 {
		return models.UpdateLand{}, fmt.Errorf("no fields provided for update")
	}

	land.UpdatedAt = time.Now()

	setClauses = append(setClauses, fmt.Sprintf("updated_at = $%d", len(args)+1))
	args = append(args, land.UpdatedAt)

	query += strings.Join(setClauses, ", ")

	query += fmt.Sprintf(" WHERE id = $%d", len(args)+1)
	args = append(args, land.ID)

	result, err := db.Exec(query, args...)
	if err != nil {
		return models.UpdateLand{}, fmt.Errorf("failed to update land: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return models.UpdateLand{}, fmt.Errorf("failed to get affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return models.UpdateLand{}, fmt.Errorf("land with ID %d not found", land.ID)
	}

	return land, nil
}

func DeleteLand(landID int64, db *sql.DB) error {
	if landID <= 0 {
		return fmt.Errorf("invalid land ID")
	}

	query := "UPDATE lands SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL"

	result, err := db.Exec(query, landID)
	if err != nil {
		return fmt.Errorf("failed to delete land: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("land with ID %d not found", landID)
	}

	return nil
}

// ---------------- getters

func GetLandsByID(landID int64, db *sql.DB) (models.Land, error) {
	query := queryLand + " WHERE id = $1"
	land, err := QueryLand(query, []any{landID}, db)
	if err != nil {
		return models.Land{}, err
	}

	land.Images, err = GetImagesByLandID(landID, db)
	if err != nil {
		return models.Land{}, err
	}
	land.Translations, err = GetLandTranslationByLandID(landID, db)
	if err != nil {
		return models.Land{}, err
	}
	land.Features, err = GetLandFeatureByLandID(landID, db)
	if err != nil {
		return models.Land{}, err
	}

	return land, nil
}

// ---------------- query
const queryLand = "SELECT id,title,description,area_sqm,price,address,latitude,longitude,map_link,status,created_at,updated_at FROM lands "

func QueryLand(query string, args []any, db *sql.DB) (models.Land, error) {
	var land models.Land
	err := db.QueryRow(query, args...).Scan(
		&land.ID,
		&land.Title,
		&land.Description,
		&land.AreaSqm,
		&land.Price,
		&land.Address,
		&land.Latitude,
		&land.Longitude,
		&land.MapLink,
		&land.Status,
		&land.CreatedAt,
		&land.UpdatedAt,
	)
	if err != nil {
		return models.Land{}, err
	}

	return land, nil
}
func QueryLands(query string, args []any, db *sql.DB) ([]models.Land, error) {
	var lands []models.Land

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var land models.Land
		err := rows.Scan(
			&land.ID,
			&land.Title,
			&land.Description,
			&land.AreaSqm,
			&land.Price,
			&land.Address,
			&land.Latitude,
			&land.Longitude,
			&land.MapLink,
			&land.Status,
			&land.CreatedAt,
			&land.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		lands = append(lands, land)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return lands, nil
}
func GetLandsPaginated(limit, offset int, db *sql.DB) ([]models.Land, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("invalid limit")
	}

	if offset < 0 {
		return nil, fmt.Errorf("invalid offset")
	}

	query := queryLand + " WHERE deleted_at IS NULL ORDER BY created_at DESC LIMIT $1 OFFSET $2"

	lands, err := QueryLands(query, []any{limit, offset}, db)
	if err != nil {
		return nil, err
	}
	lands, err = LoadLandRelations(lands, db)

	if err != nil {
		return nil, err
	}
	return lands, nil
}
func LoadLandRelations(lands []models.Land, db *sql.DB) ([]models.Land, error) {
	landsIDs := ExtractLandIDs(lands)
	images, err := GetImagesByLandIDs(landsIDs, db)
	if err != nil {
		return nil, err
	}
	features, err := GetFeaturesByLandIDs(landsIDs, db)
	if err != nil {
		return nil, err
	}
	translations, err := GetTranslationsByLandIDs(landsIDs, db)
	if err != nil {
		return nil, err
	}
	lands = AttachLandRelations(lands, images, features, translations)
	return lands, nil
}
func AttachLandRelations(lands []models.Land, images []models.LandImage, features []models.LandFeature, translations []models.LandTranslation) []models.Land {
	imageMap := make(map[int64][]models.LandImage)
	translationMap := make(map[int64][]models.LandTranslation)
	featureMap := make(map[int64][]models.LandFeature)
	for _, image := range images {
		imageMap[image.LandID] = append(imageMap[image.LandID], image)
	}
	for _, translations := range translations {
		translationMap[translations.LandID] = append(translationMap[translations.LandID], translations)
	}

	for _, feature := range features {
		featureMap[feature.LandID] = append(featureMap[feature.LandID], feature)
	}

	for i, land := range lands {
		lands[i].Images = imageMap[land.ID]
		lands[i].Features = featureMap[land.ID]
		lands[i].Translations = translationMap[land.ID]
	}

	return lands
}

func ExtractLandIDs(lands []models.Land) []int64 {
	if len(lands) == 0 {
		return nil
	}

	landIDs := make([]int64, 0, len(lands))

	for _, land := range lands {
		if land.ID > 0 {
			landIDs = append(landIDs, land.ID)
		}
	}

	return landIDs
}
func FilterLands(filters models.LandFilter, limit, offset int, db *sql.DB) ([]models.Land, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("invalid limit")
	}

	if offset < 0 {
		return nil, fmt.Errorf("invalid offset")
	}

	var conditions []string
	var args []any

	conditions = append(conditions, "deleted_at IS NULL")

	if filters.Status != nil {
		if *filters.Status == "" {
			return nil, fmt.Errorf("invalid status")
		}

		args = append(args, *filters.Status)
		conditions = append(conditions, fmt.Sprintf("status = $%d", len(args)))
	}

	if filters.MinPrice != nil {
		args = append(args, *filters.MinPrice)
		conditions = append(conditions, fmt.Sprintf("price >= $%d", len(args)))
	}

	if filters.MaxPrice != nil {
		args = append(args, *filters.MaxPrice)
		conditions = append(conditions, fmt.Sprintf("price <= $%d", len(args)))
	}

	if filters.MinArea != nil {
		args = append(args, *filters.MinArea)
		conditions = append(conditions, fmt.Sprintf("area_sqm >= $%d", len(args)))
	}

	if filters.MaxArea != nil {
		args = append(args, *filters.MaxArea)
		conditions = append(conditions, fmt.Sprintf("area_sqm <= $%d", len(args)))
	}

	query := queryLand + " WHERE " + strings.Join(conditions, " AND ")

	args = append(args, limit)
	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d", len(args))

	args = append(args, offset)
	query += fmt.Sprintf(" OFFSET $%d", len(args))

	return QueryLands(query, args, db)
}
func SearchLand(search models.LandSearch, limit, offset int, db *sql.DB) ([]models.Land, error) {
	return nil, nil
}
