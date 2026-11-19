package repository

import (
	"database/sql"
	"errors"
	"zamin/internal/models"
)

func CreateUser(user models.User, db *sql.DB) (models.User, error) {
	tx, err := db.Begin()
	if err != nil {
		return models.User{}, err
	}

	defer tx.Rollback()

	user, err = InsertUser(user, tx)
	if err != nil {
		return models.User{}, err
	}

	err = InsertUserRole(user.ID, user.Roles, tx)
	if err != nil {
		return models.User{}, err
	}

	if err := tx.Commit(); err != nil {
		return models.User{}, err
	}

	return user, nil
}

func InsertUser(user models.User, tx *sql.Tx) (models.User, error) {

	query := "INSERT INTO users (first_name, last_name, phone, email, national_id, password_hash, phone_verified_at, is_active, created_at, updated_at ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id"

	err := tx.QueryRow(query, user.FirstName, user.LastName, user.Phone, user.Email, user.NationalID, user.PasswordHash, user.PhoneVerifiedAt, user.IsActive, user.CreatedAt, user.UpdatedAt).Scan(&user.ID)

	if err != nil {
		return models.User{}, err
	}

	return user, nil
}

func GetRoleID(roleName string, tx *sql.Tx) (int64, error) {
	var roleID int64
	err := tx.QueryRow("SELECT id FROM roles WHERE name = $1 ", roleName).Scan(&roleID)
	if err != nil {
		return 0, err
	}
	return roleID, nil
}

func InsertUserRole(userID int64, roleNames []string, tx *sql.Tx) error {
	if len(roleNames) == 0 {
		return errors.New("user must have at least one role")
	}
	for _, roleName := range roleNames {

		roleID, err := GetRoleID(roleName, tx)
		if err != nil {
			return err
		}
		_, err = tx.Exec("INSERT INTO user_role (user_id,role_id) VALUES($1,$2)", userID, roleID)
		if err != nil {
			return err
		}

	}

	return nil
}
