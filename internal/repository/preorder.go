package repository

import (
	"context"
	"database/sql"
	"fmt"

	"zamin/internal/models"
)

// ---------------- scanner

func scanPreorder(scanner Scanner) (models.Preorder, error) {
	var preorder models.Preorder

	err := scanner.Scan(
		&preorder.ID,
		&preorder.LandID,
		&preorder.UserID,
		&preorder.Amount,
		&preorder.Status,
		&preorder.CreatedAt,
		&preorder.UpdatedAt,
	)

	if err != nil {
		return models.Preorder{}, err
	}

	return preorder, nil
}

// ---------------- create

func CreatePreorder(
	ctx context.Context,
	preorder models.Preorder,
	db DBTX,
) (models.Preorder, error) {
	if preorder.LandID <= 0 || preorder.UserID <= 0 {
		return models.Preorder{}, fmt.Errorf("invalid land or user ID")
	}

	if preorder.Amount <= 0 {
		return models.Preorder{}, fmt.Errorf("invalid preorder amount")
	}

	query := `
		INSERT INTO preorders (
			land_id,
			user_id,
			amount
		)
		VALUES ($1, $2, $3)
		RETURNING
			id,
			land_id,
			user_id,
			amount,
			status,
			created_at,
			updated_at
	`

	createdPreorder, err := scanPreorder(
		db.QueryRowContext(
			ctx,
			query,
			preorder.LandID,
			preorder.UserID,
			preorder.Amount,
		),
	)

	if err != nil {
		return models.Preorder{}, fmt.Errorf("failed to create preorder: %w", err)
	}

	return createdPreorder, nil
}

// ---------------- getters

func GetPreorderByID(
	ctx context.Context,
	preorderID int64,
	db DBTX,
) (models.Preorder, error) {
	if preorderID <= 0 {
		return models.Preorder{}, fmt.Errorf("invalid preorder ID")
	}

	query := `
		SELECT
			id,
			land_id,
			user_id,
			amount,
			status,
			created_at,
			updated_at
		FROM preorders
		WHERE id = $1
	`

	preorder, err := scanPreorder(
		db.QueryRowContext(ctx, query, preorderID),
	)

	if err != nil {
		return models.Preorder{}, fmt.Errorf("failed to get preorder: %w", err)
	}

	return preorder, nil
}

func GetPreordersByUserID(
	ctx context.Context,
	userID int64,
	limit, offset int,
	db DBTX,
) ([]models.Preorder, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("invalid user ID")
	}

	if err := validatePagination(limit, offset); err != nil {
		return nil, err
	}

	query := `
		SELECT
			id, land_id, user_id, amount,
			status, created_at, updated_at
		FROM preorders
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	return queryRows(
		ctx,
		query,
		[]any{userID, limit, offset},
		db,
		scanPreorder,
	)
}

func GetPreordersByLandID(
	ctx context.Context,
	landID int64,
	limit, offset int,
	db DBTX,
) ([]models.Preorder, error) {
	if landID <= 0 {
		return nil, fmt.Errorf("invalid land ID")
	}

	if err := validatePagination(limit, offset); err != nil {
		return nil, err
	}

	query := `
		SELECT
			id, land_id, user_id, amount,
			status, created_at, updated_at
		FROM preorders
		WHERE land_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	return queryRows(
		ctx,
		query,
		[]any{landID, limit, offset},
		db,
		scanPreorder,
	)
}

func GetPreorders(
	ctx context.Context,
	limit, offset int,
	db DBTX,
) ([]models.Preorder, error) {
	if err := validatePagination(limit, offset); err != nil {
		return nil, err
	}

	query := `
		SELECT
			id, land_id, user_id, amount,
			status, created_at, updated_at
		FROM preorders
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	return queryRows(
		ctx,
		query,
		[]any{limit, offset},
		db,
		scanPreorder,
	)
}

// ---------------- updater

func UpdatePreorderStatus(
	ctx context.Context,
	preorderID int64,
	status string,
	db DBTX,
) error {
	if preorderID <= 0 {
		return fmt.Errorf("invalid preorder ID")
	}

	switch status {
	case "pending", "confirmed", "cancelled", "completed":
	default:
		return fmt.Errorf("invalid preorder status")
	}

	query := `
		UPDATE preorders
		SET
			status = $1,
			updated_at = NOW()
		WHERE id = $2
	`

	result, err := db.ExecContext(ctx, query, status, preorderID)
	if err != nil {
		return fmt.Errorf("failed to update preorder status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
