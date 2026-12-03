package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"zamin/internal/models"
)

type DBTX interface {
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
	Exec(query string, args ...any) (sql.Result, error)
}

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
		return models.Land{}, fmt.Errorf("failed to insert land translations: %w", err)
	}

	if err = InsertLandFeatures(land.Features, createdLand.ID, tx); err != nil {
		return models.Land{}, fmt.Errorf("failed to insert land features: %w", err)
	}

	if err = tx.Commit(); err != nil {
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
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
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

func UpdateLand(landUpdate models.UpdateLand, db *sql.DB) (models.Land, error) {
	landID := landUpdate.LandInfo.ID
	if landID <= 0 {
		return models.Land{}, fmt.Errorf("invalid land ID")
	}

	tx, err := db.Begin()
	if err != nil {
		return models.Land{}, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	land, err := UpdateLandInfo(landUpdate.LandInfo, tx)
	if err != nil {
		return models.Land{}, err
	}

	if landUpdate.Images != nil {
		if err := ReplaceLandImages(landUpdate.Images, landID, tx); err != nil {
			return models.Land{}, err
		}
		land.Images = landUpdate.Images
	}

	if landUpdate.Features != nil {
		if err := ReplaceLandFeatures(landUpdate.Features, landID, tx); err != nil {
			return models.Land{}, err
		}
		land.Features = landUpdate.Features
	}

	if landUpdate.Translations != nil {
		if err := ReplaceLandTranslations(landUpdate.Translations, landID, tx); err != nil {
			return models.Land{}, err
		}
		land.Translations = landUpdate.Translations
	}

	if err := tx.Commit(); err != nil {
		return models.Land{}, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return land, nil
}

func UpdateLandInfo(landInfo models.UpdateLandInfo, tx *sql.Tx) (models.Land, error) {
	if landInfo.ID <= 0 {
		return models.Land{}, fmt.Errorf("invalid land ID")
	}

	var setClauses []string
	var args []any

	if landInfo.Title != nil {
		setClauses = append(setClauses, fmt.Sprintf("title = $%d", len(args)+1))
		args = append(args, *landInfo.Title)
	}

	if landInfo.Description != nil {
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", len(args)+1))
		args = append(args, *landInfo.Description)
	}

	if landInfo.AreaSqm != nil {
		setClauses = append(setClauses, fmt.Sprintf("area_sqm = $%d", len(args)+1))
		args = append(args, *landInfo.AreaSqm)
	}

	if landInfo.Price != nil {
		setClauses = append(setClauses, fmt.Sprintf("price = $%d", len(args)+1))
		args = append(args, *landInfo.Price)
	}

	if landInfo.Address != nil {
		setClauses = append(setClauses, fmt.Sprintf("address = $%d", len(args)+1))
		args = append(args, *landInfo.Address)
	}

	if landInfo.Longitude != nil {
		setClauses = append(setClauses, fmt.Sprintf("longitude = $%d", len(args)+1))
		args = append(args, *landInfo.Longitude)
	}

	if landInfo.Latitude != nil {
		setClauses = append(setClauses, fmt.Sprintf("latitude = $%d", len(args)+1))
		args = append(args, *landInfo.Latitude)
	}

	if landInfo.MapLink != nil {
		setClauses = append(setClauses, fmt.Sprintf("map_link = $%d", len(args)+1))
		args = append(args, *landInfo.MapLink)
	}

	if landInfo.Status != nil {
		setClauses = append(setClauses, fmt.Sprintf("status = $%d", len(args)+1))
		args = append(args, *landInfo.Status)
	}

	if len(setClauses) == 0 {
		return GetLandByID(landInfo.ID, tx)
	}

	setClauses = append(setClauses, fmt.Sprintf("updated_at = $%d", len(args)+1))
	args = append(args, time.Now().UTC())

	query := `
		UPDATE lands
		SET ` + strings.Join(setClauses, ", ") + `
		WHERE id = $` + fmt.Sprint(len(args)+1) + `
		AND deleted_at IS NULL
		RETURNING
			id,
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
	`

	args = append(args, landInfo.ID)

	var land models.Land

	err := tx.QueryRow(query, args...).Scan(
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
		if errors.Is(err, sql.ErrNoRows) {
			return models.Land{}, fmt.Errorf("land with ID %d not found", landInfo.ID)
		}
		return models.Land{}, fmt.Errorf("failed to update land: %w", err)
	}

	return land, nil
}

func DeleteLand(landID int64, db *sql.DB) error {
	if landID <= 0 {
		return fmt.Errorf("invalid land ID")
	}

	query := `
		UPDATE lands
		SET deleted_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`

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
	if landID <= 0 {
		return models.Land{}, fmt.Errorf("invalid land ID")
	}

	query := queryLand + " WHERE id = $1 AND deleted_at IS NULL"

	land, err := QueryLand(query, []any{landID}, db)
	if err != nil {
		return models.Land{}, fmt.Errorf("failed to get land: %w", err)
	}

	land.Images, err = GetImagesByLandID(landID, db)
	if err != nil {
		return models.Land{}, fmt.Errorf("failed to get land images: %w", err)
	}

	land.Translations, err = GetLandTranslationByLandID(landID, db)
	if err != nil {
		return models.Land{}, fmt.Errorf("failed to get land translations: %w", err)
	}

	land.Features, err = GetLandFeatureByLandID(landID, db)
	if err != nil {
		return models.Land{}, fmt.Errorf("failed to get land features: %w", err)
	}

	return land, nil
}

// ---------------- query

const queryLand = `
	SELECT
		id,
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
	FROM lands
`

func QueryLand(query string, args []any, db DBTX) (models.Land, error) {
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
		return models.Land{}, fmt.Errorf("failed to scan land: %w", err)
	}

	return land, nil
}

func QueryLands(query string, args []any, db *sql.DB) ([]models.Land, error) {
	lands := make([]models.Land, 0)

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query lands: %w", err)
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
			return nil, fmt.Errorf("failed to scan land row: %w", err)
		}

		lands = append(lands, land)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed while iterating land rows: %w", err)
	}

	return lands, nil
}

// ---------------- pagination

func GetLandsPaginated(limit, offset int, db *sql.DB) ([]models.Land, error) {
	query := queryLand + " WHERE deleted_at IS NULL ORDER BY created_at DESC"

	return QueryPaginatedLands(query, nil, limit, offset, db)
}

func QueryPaginatedLands(query string, args []any, limit, offset int, db *sql.DB) ([]models.Land, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("invalid limit")
	}

	if offset < 0 {
		return nil, fmt.Errorf("invalid offset")
	}

	args = append(args, limit)
	query += fmt.Sprintf(" LIMIT $%d", len(args))

	args = append(args, offset)
	query += fmt.Sprintf(" OFFSET $%d", len(args))

	lands, err := QueryLands(query, args, db)
	if err != nil {
		return nil, err
	}

	lands, err = LoadLandRelations(lands, db)
	if err != nil {
		return nil, err
	}

	return lands, nil
}

// ---------------- load relations

func LoadLandRelations(lands []models.Land, db *sql.DB) ([]models.Land, error) {
	if len(lands) == 0 {
		return lands, nil
	}

	landIDs := ExtractLandIDs(lands)

	images, err := GetImagesByLandIDs(landIDs, db)
	if err != nil {
		return nil, fmt.Errorf("failed to load land images: %w", err)
	}

	features, err := GetFeaturesByLandIDs(landIDs, db)
	if err != nil {
		return nil, fmt.Errorf("failed to load land features: %w", err)
	}

	translations, err := GetTranslationsByLandIDs(landIDs, db)
	if err != nil {
		return nil, fmt.Errorf("failed to load land translations: %w", err)
	}

	return AttachLandRelations(lands, images, features, translations), nil
}

func AttachLandRelations(
	lands []models.Land,
	images []models.LandImage,
	features []models.LandFeature,
	translations []models.LandTranslation,
) []models.Land {
	imageMap := make(map[int64][]models.LandImage)
	featureMap := make(map[int64][]models.LandFeature)
	translationMap := make(map[int64][]models.LandTranslation)

	for _, image := range images {
		imageMap[image.LandID] = append(imageMap[image.LandID], image)
	}

	for _, feature := range features {
		featureMap[feature.LandID] = append(featureMap[feature.LandID], feature)
	}

	for _, translation := range translations {
		translationMap[translation.LandID] = append(
			translationMap[translation.LandID],
			translation,
		)
	}

	for i, land := range lands {
		lands[i].Images = imageMap[land.ID]
		if lands[i].Images == nil {
			lands[i].Images = []models.LandImage{}
		}

		lands[i].Features = featureMap[land.ID]
		if lands[i].Features == nil {
			lands[i].Features = []models.LandFeature{}
		}

		lands[i].Translations = translationMap[land.ID]
		if lands[i].Translations == nil {
			lands[i].Translations = []models.LandTranslation{}
		}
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

// ---------------- filter

func FilterLands(filters models.LandFilter, limit, offset int, db *sql.DB) ([]models.Land, error) {
	query, args, err := BuildLandQuery(filters, limit, offset)
	if err != nil {
		return nil, err
	}

	return QueryPaginatedLands(query, args, limit, offset, db)
}

func BuildLandQuery(filters models.LandFilter, limit, offset int) (string, []any, error) {
	if err := validatePagination(limit, offset); err != nil {
		return "", nil, err
	}

	conditions, args, err := buildLandConditions(filters)
	if err != nil {
		return "", nil, err
	}

	query := queryLand + " WHERE " + strings.Join(conditions, " AND ")

	return query + " ORDER BY created_at DESC", args, nil
}

func buildLandConditions(filters models.LandFilter) ([]string, []any, error) {
	var conditions []string
	var args []any

	conditions = append(conditions, "deleted_at IS NULL")

	if filters.Status != nil {
		if strings.TrimSpace(*filters.Status) == "" {
			return nil, nil, fmt.Errorf("invalid status")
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

	if filters.MinPrice != nil && filters.MaxPrice != nil {
		if *filters.MinPrice > *filters.MaxPrice {
			return nil, nil, fmt.Errorf("invalid price range")
		}
	}

	if filters.MinArea != nil && filters.MaxArea != nil {
		if *filters.MinArea > *filters.MaxArea {
			return nil, nil, fmt.Errorf("invalid area range")
		}
	}

	return conditions, args, nil
}

// ---------------- search

func SearchLand(search models.LandSearch, limit, offset int, db *sql.DB) ([]models.Land, error) {
	if err := validatePagination(limit, offset); err != nil {
		return nil, err
	}

	hasSpecificSearch := search.Title != nil || search.Description != nil || search.Address != nil

	if search.Search != nil && hasSpecificSearch {
		return nil, errors.New("general and specific search cannot be used together")
	}

	conditions, args, err := buildLandConditions(search.Filter)
	if err != nil {
		return nil, err
	}

	if search.Search != nil {
		searchText := strings.TrimSpace(*search.Search)

		if searchText == "" {
			return nil, fmt.Errorf("search text cannot be empty")
		}

		args = append(args, "%"+searchText+"%")
		placeholder := fmt.Sprintf("$%d", len(args))

		conditions = append(conditions, fmt.Sprintf(
			"(title ILIKE %s OR description ILIKE %s OR address ILIKE %s)",
			placeholder,
			placeholder,
			placeholder,
		))
	}

	if hasSpecificSearch {
		var searchConditions []string

		if search.Title != nil {
			title := strings.TrimSpace(*search.Title)
			if title == "" {
				return nil, fmt.Errorf("title search cannot be empty")
			}

			args = append(args, "%"+title+"%")
			searchConditions = append(
				searchConditions,
				fmt.Sprintf("title ILIKE $%d", len(args)),
			)
		}

		if search.Description != nil {
			description := strings.TrimSpace(*search.Description)
			if description == "" {
				return nil, fmt.Errorf("description search cannot be empty")
			}

			args = append(args, "%"+description+"%")
			searchConditions = append(
				searchConditions,
				fmt.Sprintf("description ILIKE $%d", len(args)),
			)
		}

		if search.Address != nil {
			address := strings.TrimSpace(*search.Address)
			if address == "" {
				return nil, fmt.Errorf("address search cannot be empty")
			}

			args = append(args, "%"+address+"%")
			searchConditions = append(
				searchConditions,
				fmt.Sprintf("address ILIKE $%d", len(args)),
			)
		}

		conditions = append(
			conditions,
			"("+strings.Join(searchConditions, " OR ")+")",
		)
	}

	query := queryLand + " WHERE " + strings.Join(conditions, " AND ")
	query += " ORDER BY created_at DESC"

	return QueryPaginatedLands(query, args, limit, offset, db)
}

func validatePagination(limit, offset int) error {
	if limit <= 0 {
		return fmt.Errorf("invalid limit")
	}

	if offset < 0 {
		return fmt.Errorf("invalid offset")
	}

	return nil
}
func GetLandByID(landID int64, db DBTX) (models.Land, error) {
	if landID <= 0 {
		return models.Land{}, fmt.Errorf("invalid land ID")
	}

	land, err := QueryLand(
		queryLand+" WHERE id = $1 AND deleted_at IS NULL",
		[]any{landID},
		db,
	)
	if err != nil {
		return models.Land{}, err
	}

	return land, nil
}
