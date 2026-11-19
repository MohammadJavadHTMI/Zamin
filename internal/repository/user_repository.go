package repository

import (
	"database/sql"
	"errors"
	"zamin/internal/models"
)

// ---------------- create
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

// ------------- get role

func GetRoleID(roleName string, tx *sql.Tx) (int64, error) {
	var roleID int64
	err := tx.QueryRow("SELECT id FROM roles WHERE name = $1 ", roleName).Scan(&roleID)
	if err != nil {
		return 0, err
	}
	return roleID, nil
}

func QueryRoles(query string, args []any, db *sql.DB) ([]string, error) {

	rows, err := db.Query(query, args...)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []string

	for rows.Next() {
		var role string

		if err := rows.Scan(&role); err != nil {
			return nil, err
		}

		roles = append(roles, role)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return roles, nil
}

// ------------- get user
func QueryUser(query string, args []any, db *sql.DB) (models.User, error) {
	var user models.User

	err := db.QueryRow(query, args...).Scan(
		&user.ID,
		&user.FirstName,
		&user.LastName,
		&user.Phone,
		&user.Email,
		&user.NationalID,
		&user.PasswordHash,
		&user.PhoneVerifiedAt,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return models.User{}, err
	}

	user.Roles, err = GetUserRoleByUserID(user.ID, db)
	if err != nil {
		return models.User{}, err
	}

	return user, nil
}

func GetUserByID(userID int64, db *sql.DB) (models.User, error) {
	return QueryUser(`SELECT id, first_name, last_name, phone, email,national_id, password_hash, phone_verified_at,is_active, created_at, updated_at FROM users WHERE id = $1`, []any{userID}, db)
}

func GetUserByPhone(phone string, db *sql.DB) (models.User, error) {
	return QueryUser(`SELECT id, first_name, last_name, phone, email,national_id, password_hash, phone_verified_at,is_active, created_at, updated_at FROM users WHERE phone = $1`, []any{phone}, db)
}

func GetUserRoleByUserID(userID int64, db *sql.DB) ([]string, error) {
	roles, err := QueryRoles("SELECT r.name FROM roles r INNER JOIN user_role ur ON ur.role_id = r.id WHERE ur.user_id = $1", []any{userID}, db)
	if err != nil {
		return nil, err
	}

	return roles, nil
}
