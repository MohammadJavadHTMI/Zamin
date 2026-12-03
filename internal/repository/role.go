package repository

import (
	"database/sql"
)

func GetRoleID(roleName string, tx *sql.Tx) (int64, error) {
	var roleID int64

	query := "SELECT id FROM roles WHERE name = $1"
	err := tx.QueryRow(query, roleName).Scan(&roleID)

	return roleID, err
}
