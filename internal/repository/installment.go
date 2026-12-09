package repository

import (
	"context"
	"database/sql"
	"fmt"

	"zamin/internal/models"
)

const queryInstallment = `
	SELECT id, preorder_id, installment_number, amount,
	       due_date, status, paid_at, created_at, updated_at
	FROM installments
`

func CreateInstallment(ctx context.Context, installment models.Installment, db DBTX) (models.Installment, error) {
	if installment.PreorderID <= 0 {
		return models.Installment{}, fmt.Errorf("invalid preorder ID")
	}

	if installment.InstallmentNumber <= 0 {
		return models.Installment{}, fmt.Errorf("invalid installment number")
	}

	if installment.Amount <= 0 {
		return models.Installment{}, fmt.Errorf("invalid installment amount")
	}

	query := `
		INSERT INTO installments (
			preorder_id, installment_number, amount, due_date
		)
		VALUES ($1, $2, $3, $4)
		RETURNING id, preorder_id, installment_number, amount,
		          due_date, status, paid_at, created_at, updated_at
	`

	installment, err := scanInstallment(db.QueryRowContext(
		ctx,
		query,
		installment.PreorderID,
		installment.InstallmentNumber,
		installment.Amount,
		installment.DueDate,
	))
	if err != nil {
		return models.Installment{}, fmt.Errorf("failed to create installment: %w", err)
	}

	return installment, nil
}

func GetInstallmentByID(ctx context.Context, installmentID int64, db DBTX) (models.Installment, error) {
	query := queryInstallment + " WHERE id = $1"

	installment, err := scanInstallment(
		db.QueryRowContext(ctx, query, installmentID),
	)
	if err != nil {
		return models.Installment{}, fmt.Errorf("failed to get installment: %w", err)
	}

	return installment, nil
}

func GetInstallmentsByPreorderID(ctx context.Context, preorderID int64, db DBTX) ([]models.Installment, error) {
	if preorderID <= 0 {
		return nil, fmt.Errorf("invalid preorder ID")
	}

	query := queryInstallment + " WHERE preorder_id = $1 ORDER BY installment_number"

	return QueryInstallments(ctx, query, []any{preorderID}, db)
}

func QueryInstallments(ctx context.Context, query string, args []any, db DBTX) ([]models.Installment, error) {
	return queryRows(ctx, query, args, db, scanInstallment)
}

func UpdateInstallmentStatus(ctx context.Context, installmentID int64, status string, db DBTX) error {
	query := `
		UPDATE installments
		SET status = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
	`

	result, err := db.ExecContext(ctx, query, status, installmentID)
	if err != nil {
		return fmt.Errorf("failed to update installment status: %w", err)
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

func MarkInstallmentPaid(ctx context.Context, installmentID int64, db DBTX) error {
	query := `
		UPDATE installments
		SET status = 'paid',
		    paid_at = CURRENT_TIMESTAMP,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`

	result, err := db.ExecContext(ctx, query, installmentID)
	if err != nil {
		return fmt.Errorf("failed to mark installment as paid: %w", err)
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

func scanInstallment(row Scanner) (models.Installment, error) {
	var installment models.Installment

	err := row.Scan(
		&installment.ID,
		&installment.PreorderID,
		&installment.InstallmentNumber,
		&installment.Amount,
		&installment.DueDate,
		&installment.Status,
		&installment.PaidAt,
		&installment.CreatedAt,
		&installment.UpdatedAt,
	)
	if err != nil {
		return models.Installment{}, err
	}

	return installment, nil
}
