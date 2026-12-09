package repository

import (
	"database/sql"
	"zamin/internal/models"
)

const queryInstallment = "SELECT id,preorder_id,installment_number,amount,due_date,status,created_at,Updated_at FROM installments "

func GetInstallmentByID(installmentID int64, db DBTX) (models.Installment, error) {
	query := queryInstallment + "WHERE id = $1"
	installments, err := QueryInstallments(query, []any{installmentID}, db)
	if err != nil {
		return models.Installment{}, err
	}
	if len(installments) != 1 {
		if len(installments) == 0 {
			return models.Installment{}, sql.ErrNoRows
		}
	}
	return installments[0], nil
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
		&installment.CreatedAt,
		&installment.UpdatedAt,
	)

	if err != nil {
		return models.Installment{}, err
	}

	return installment, nil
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
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return installments, nil
}
