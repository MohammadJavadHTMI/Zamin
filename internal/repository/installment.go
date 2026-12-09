package repository

import (
	"database/sql"
	"fmt"

	"zamin/internal/models"
)

const queryInstallment = "SELECT id, preorder_id, installment_number, amount,due_date, status, paid_at, created_at, updated_at FROM installments;"

func CreateInstallment(installment models.Installment, db DBTX) (models.Installment, error) {
	if installment.PreorderID <= 0 {
		return models.Installment{}, fmt.Errorf("invalid preorder ID")
	}

	if installment.InstallmentNumber <= 0 {
		return models.Installment{}, fmt.Errorf("invalid installment number")
	}

	if installment.Amount <= 0 {
		return models.Installment{}, fmt.Errorf("invalid installment amount")
	}

	query := "INSERT INTO installments (preorder_id,installment_number,amount,due_date ) VALUES ($1, $2, $3, $4) RETURNING id, preorder_id, installment_number, amount,due_date, status, paid_at, created_at, updated_at"

	return scanInstallment(db.QueryRow(
		query,
		installment.PreorderID,
		installment.InstallmentNumber,
		installment.Amount,
		installment.DueDate,
	))
}

func GetInstallmentByID(installmentID int64, db DBTX) (models.Installment, error) {
	query := queryInstallment + " WHERE id = $1"

	installment, err := scanInstallment(db.QueryRow(query, installmentID))
	if err != nil {
		return models.Installment{}, err
	}

	return installment, nil
}

func GetInstallmentsByPreorderID(preorderID int64, db DBTX) ([]models.Installment, error) {
	if preorderID <= 0 {
		return nil, fmt.Errorf("invalid preorder ID")
	}

	query := queryInstallment + " WHERE preorder_id = $1 ORDER BY installment_number"

	return QueryInstallments(query, []any{preorderID}, db)
}

func QueryInstallments(query string, args []any, db DBTX) ([]models.Installment, error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var installments []models.Installment

	for rows.Next() {
		installment, err := scanInstallment(rows)
		if err != nil {
			return nil, err
		}

		installments = append(installments, installment)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return installments, nil
}

func UpdateInstallmentStatus(installmentID int64, status string, db DBTX) error {

	result, err := db.Exec("UPDATE installmentsSET status = $1,updated_at = CURRENT_TIMESTAMP WHERE id = $2", status, installmentID)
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

func MarkInstallmentPaid(installmentID int64, db DBTX) error {
	query := "UPDATE installments SET status = 'paid',paid_at = CURRENT_TIMESTAMP,updated_at = CURRENT_TIMESTAMP WHERE id = $1"

	result, err := db.Exec(query, installmentID)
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
