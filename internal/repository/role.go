package repository

import (
	"context"

	"fmt"
)

func GetRoleID(
	ctx context.Context,
	roleName string,
	db DBTX,
) (int64, error) {
	if roleName == "" {
		return 0, fmt.Errorf("invalid role name")
	}

	var roleID int64

	query := "SELECT id FROM roles WHERE name = $1"

	err := db.QueryRowContext(ctx, query, roleName).Scan(&roleID)
	if err != nil {
		return 0, err
	}

	return roleID, nil
}
