package repository

import (
	"context"
	"database/sql"
	"fmt"

	"zamin/internal/models"
)

const queryPayment = `
    SELECT
        id, preorder_id, installment_id, user_id, amount,
        tracking_code, gateway, status, paid_at, created_at, updated_at
    FROM payments
`

// ---------------- create

func CreatePayment(
	ctx context.Context,
	payment models.Payment,
	db DBTX,
) (models.Payment, error) {
	if payment.PreorderID <= 0 {
		return models.Payment{}, fmt.Errorf("invalid preorder ID")
	}

	if payment.UserID <= 0 {
		return models.Payment{}, fmt.Errorf("invalid user ID")
	}

	if payment.Amount <= 0 {
		return models.Payment{}, fmt.Errorf("invalid payment amount")
	}

	if payment.Gateway == "" {
		return models.Payment{}, fmt.Errorf("invalid payment gateway")
	}

	query := `
        INSERT INTO payments (
            preorder_id, installment_id, user_id, amount, gateway
        )
        VALUES ($1, $2, $3, $4, $5)
        RETURNING
            id, preorder_id, installment_id, user_id, amount,
            tracking_code, gateway, status, paid_at, created_at, updated_at
    `

	return scanPayment(db.QueryRowContext(
		ctx,
		query,
		payment.PreorderID,
		payment.InstallmentID,
		payment.UserID,
		payment.Amount,
		payment.Gateway,
	))
}

// ---------------- getters

func GetPaymentByID(
	ctx context.Context,
	paymentID int64,
	db DBTX,
) (models.Payment, error) {
	if paymentID <= 0 {
		return models.Payment{}, fmt.Errorf("invalid payment ID")
	}

	query := queryPayment + " WHERE id = $1"

	return scanPayment(db.QueryRowContext(ctx, query, paymentID))
}

func GetPaymentsByPreorderID(
	ctx context.Context,
	preorderID int64,
	db DBTX,
) ([]models.Payment, error) {
	if preorderID <= 0 {
		return nil, fmt.Errorf("invalid preorder ID")
	}

	query := queryPayment + " WHERE preorder_id = $1 ORDER BY created_at DESC"

	return QueryPayments(ctx, query, []any{preorderID}, db)
}

func GetPaymentsByUserID(
	ctx context.Context,
	userID int64,
	db DBTX,
) ([]models.Payment, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("invalid user ID")
	}

	query := queryPayment + " WHERE user_id = $1 ORDER BY created_at DESC"

	return QueryPayments(ctx, query, []any{userID}, db)
}

func QueryPayments(
	ctx context.Context,
	query string,
	args []any,
	db DBTX,
) ([]models.Payment, error) {
	return queryRows(ctx, query, args, db, scanPayment)
}

// ---------------- updater

func UpdatePaymentStatus(
	ctx context.Context,
	paymentID int64,
	status string,
	db DBTX,
) error {
	if paymentID <= 0 {
		return fmt.Errorf("invalid payment ID")
	}

	if status == "" {
		return fmt.Errorf("invalid payment status")
	}

	query := `
        UPDATE payments
        SET status = $1, updated_at = CURRENT_TIMESTAMP
        WHERE id = $2
    `

	result, err := db.ExecContext(ctx, query, status, paymentID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func UpdatePaymentTrackingCode(
	ctx context.Context,
	paymentID int64,
	trackingCode string,
	db DBTX,
) error {
	if paymentID <= 0 {
		return fmt.Errorf("invalid payment ID")
	}

	if trackingCode == "" {
		return fmt.Errorf("invalid tracking code")
	}

	query := `
        UPDATE payments
        SET tracking_code = $1, updated_at = CURRENT_TIMESTAMP
        WHERE id = $2
    `

	result, err := db.ExecContext(ctx, query, trackingCode, paymentID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// ---------------- scanner

func scanPayment(row Scanner) (models.Payment, error) {
	var payment models.Payment

	err := row.Scan(
		&payment.ID,
		&payment.PreorderID,
		&payment.InstallmentID,
		&payment.UserID,
		&payment.Amount,
		&payment.TrackingCode,
		&payment.Gateway,
		&payment.Status,
		&payment.PaidAt,
		&payment.CreatedAt,
		&payment.UpdatedAt,
	)
	if err != nil {
		return models.Payment{}, err
	}

	return payment, nil
}
