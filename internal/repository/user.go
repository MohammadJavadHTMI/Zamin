package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"zamin/internal/models"

	"github.com/lib/pq"
)

const userQuery = "SELECT u.id, u.first_name, u.last_name, u.phone, u.email, u.national_id, u.password_hash, u.phone_verified_at, u.is_active, u.created_at, u.updated_at, COALESCE(ARRAY_AGG(r.name) FILTER (WHERE r.name IS NOT NULL), ARRAY[]::text[]) FROM users u LEFT JOIN user_role ur ON ur.user_id = u.id LEFT JOIN roles r ON r.id = ur.role_id"

type userScanner interface {
	Scan(dest ...any) error
}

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

	err = tx.Commit()
	if err != nil {
		return models.User{}, err
	}

	return user, nil
}

func InsertUser(user models.User, tx *sql.Tx) (models.User, error) {
	query := "INSERT INTO users (first_name, last_name, phone, email, national_id, password_hash, phone_verified_at, is_active, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id"

	err := tx.QueryRow(query, user.FirstName, user.LastName, user.Phone, user.Email, user.NationalID, user.PasswordHash, user.PhoneVerifiedAt, user.IsActive, user.CreatedAt, user.UpdatedAt).Scan(&user.ID)
	if err != nil {
		return models.User{}, err
	}

	return user, nil
}

// ---------------- roles

func InsertUserRole(userID int64, roleNames []string, tx *sql.Tx) error {
	if len(roleNames) == 0 {
		return errors.New("user must have at least one role")
	}
	if roleNames[0] == "" {
		return errors.New("user must have at least one role")
	}
	for _, roleName := range roleNames {
		roleID, err := GetRoleID(roleName, tx)
		if err != nil {
			return err
		}

		query := "INSERT INTO user_role (user_id, role_id) VALUES ($1, $2)"
		_, err = tx.Exec(query, userID, roleID)
		if err != nil {
			return err
		}
	}

	return nil
}

// ---------------- query

func scanUser(scanner userScanner) (models.User, error) {
	var user models.User

	err := scanner.Scan(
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
		pq.Array(&user.Roles),
	)
	if err != nil {
		return models.User{}, fmt.Errorf("failed to scan user: %w", err)
	}

	return user, nil
}

func QueryUser(query string, args []any, db DBTX) (models.User, error) {
	user, err := scanUser(db.QueryRow(query, args...))
	if err != nil {
		return models.User{}, fmt.Errorf("failed to query user: %w", err)
	}

	return user, nil
}

func QueryUsers(query string, args []any, db DBTX) ([]models.User, error) {
	var users []models.User

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query users: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user row: %w", err)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed while iterating user rows: %w", err)
	}

	return users, nil
}

// ---------------- getters

func GetUserByID(id int64, db *sql.DB) (models.User, error) {
	query := userQuery + " WHERE u.id = $1 GROUP BY u.id"
	return QueryUser(query, []any{id}, db)
}

func GetUserByPhone(phone string, db *sql.DB) (models.User, error) {
	query := userQuery + " WHERE u.phone = $1 GROUP BY u.id"
	return QueryUser(query, []any{phone}, db)
}

func GetUserByEmail(email string, db *sql.DB) (models.User, error) {
	query := userQuery + " WHERE u.email = $1 GROUP BY u.id"
	return QueryUser(query, []any{email}, db)
}

func GetUserByNationalID(nationalID string, db *sql.DB) (models.User, error) {
	query := userQuery + " WHERE u.national_id = $1 GROUP BY u.id"
	return QueryUser(query, []any{nationalID}, db)
}

func GetAllUsers(db *sql.DB) ([]models.User, error) {
	query := userQuery + " GROUP BY u.id ORDER BY u.id"
	return QueryUsers(query, nil, db)
}

// ---------------- updater
func UpdateUser(newUser models.UpdateUser, db *sql.DB) (models.User, error) {
	query := "UPDATE users SET "
	var args []any
	var updates []string
	i := 1

	if newUser.FirstName != nil {
		updates = append(updates, fmt.Sprint("first_name = $", i))
		args = append(args, *newUser.FirstName)
		i++
	}

	if newUser.LastName != nil {
		updates = append(updates, fmt.Sprint("last_name = $", i))
		args = append(args, *newUser.LastName)
		i++
	}

	if newUser.Phone != nil {
		updates = append(updates, fmt.Sprint("phone = $", i))
		args = append(args, *newUser.Phone)
		i++
	}

	if newUser.Email != nil {
		updates = append(updates, fmt.Sprint("email = $", i))
		args = append(args, *newUser.Email)
		i++
	}

	if newUser.NationalID != nil {
		updates = append(updates, fmt.Sprint("national_id = $", i))
		args = append(args, *newUser.NationalID)
		i++
	}

	if len(updates) == 0 {
		return models.User{}, errors.New("no fields to update")
	}

	updates = append(updates, "updated_at = NOW()")
	query = query + strings.Join(updates, ", ")
	query = query + fmt.Sprint(" WHERE id = $", i, " RETURNING id")
	args = append(args, newUser.ID)

	var userID int64
	err := db.QueryRow(query, args...).Scan(&userID)
	if err != nil {
		return models.User{}, err
	}

	return GetUserByID(userID, db)
}

func DeleteUser(userID int64, db *sql.DB) error {
	result, err := db.Exec("UPDATE users SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL", userID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err // ---------------- updater

	}

	if rows == 0 {
		return errors.New("user not found or already deleted")
	}

	return nil
}
