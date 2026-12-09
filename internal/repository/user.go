package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"zamin/internal/models"

	"github.com/lib/pq"
)

const userQuery = `
	SELECT
		u.id,
		u.first_name,
		u.last_name,
		u.phone,
		u.email,
		u.national_id,
		u.password_hash,
		u.phone_verified_at,
		u.is_active,
		u.created_at,
		u.updated_at,
		COALESCE(
			ARRAY_AGG(r.name) FILTER (WHERE r.name IS NOT NULL),
			ARRAY[]::text[]
		)
	FROM users u
	LEFT JOIN user_role ur ON ur.user_id = u.id
	LEFT JOIN roles r ON r.id = ur.role_id
`

// ---------------- create

func CreateUser(
	ctx context.Context,
	user models.User,
	db *sql.DB,
) (models.User, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return models.User{}, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	user, err = InsertUser(ctx, user, tx)
	if err != nil {
		return models.User{}, err
	}

	err = InsertUserRole(ctx, user.ID, user.Roles, tx)
	if err != nil {
		return models.User{}, err
	}

	if err := tx.Commit(); err != nil {
		return models.User{}, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return user, nil
}

func InsertUser(
	ctx context.Context,
	user models.User,
	tx DBTX,
) (models.User, error) {
	query := `
		INSERT INTO users (
			first_name,
			last_name,
			phone,
			email,
			national_id,
			password_hash,
			phone_verified_at,
			is_active,
			created_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id
	`

	err := tx.QueryRowContext(
		ctx,
		query,
		user.FirstName,
		user.LastName,
		user.Phone,
		user.Email,
		user.NationalID,
		user.PasswordHash,
		user.PhoneVerifiedAt,
		user.IsActive,
		user.CreatedAt,
		user.UpdatedAt,
	).Scan(&user.ID)

	if err != nil {
		return models.User{}, fmt.Errorf("failed to insert user: %w", err)
	}

	return user, nil
}

// ---------------- roles

func InsertUserRole(
	ctx context.Context,
	userID int64,
	roleNames []string,
	tx DBTX,
) error {
	if userID <= 0 {
		return fmt.Errorf("invalid user ID")
	}

	if len(roleNames) == 0 {
		return errors.New("user must have at least one role")
	}

	for _, roleName := range roleNames {
		if strings.TrimSpace(roleName) == "" {
			return errors.New("invalid role name")
		}

		roleID, err := GetRoleID(ctx, roleName, tx)
		if err != nil {
			return fmt.Errorf("failed to get role ID: %w", err)
		}

		query := `
			INSERT INTO user_role (user_id, role_id)
			VALUES ($1, $2)
		`

		_, err = tx.ExecContext(ctx, query, userID, roleID)
		if err != nil {
			return fmt.Errorf("failed to insert user role: %w", err)
		}
	}

	return nil
}

// ---------------- scanner

func scanUser(scanner Scanner) (models.User, error) {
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

// ---------------- query

func QueryUser(
	ctx context.Context,
	query string,
	args []any,
	db DBTX,
) (models.User, error) {
	user, err := scanUser(db.QueryRowContext(ctx, query, args...))
	if err != nil {
		return models.User{}, fmt.Errorf("failed to query user: %w", err)
	}

	return user, nil
}

func QueryUsers(
	ctx context.Context,
	query string,
	args []any,
	db DBTX,
) ([]models.User, error) {
	return queryRows(ctx, query, args, db, scanUser)
}

// ---------------- getters

func GetUserByID(
	ctx context.Context,
	id int64,
	db DBTX,
) (models.User, error) {
	if id <= 0 {
		return models.User{}, fmt.Errorf("invalid user ID")
	}

	query := userQuery + " WHERE u.id = $1 GROUP BY u.id"

	return QueryUser(ctx, query, []any{id}, db)
}

func GetUserByPhone(
	ctx context.Context,
	phone string,
	db DBTX,
) (models.User, error) {
	if phone == "" {
		return models.User{}, fmt.Errorf("invalid phone")
	}

	query := userQuery + " WHERE u.phone = $1 GROUP BY u.id"

	return QueryUser(ctx, query, []any{phone}, db)
}

func GetUserByEmail(
	ctx context.Context,
	email string,
	db DBTX,
) (models.User, error) {
	if email == "" {
		return models.User{}, fmt.Errorf("invalid email")
	}

	query := userQuery + " WHERE u.email = $1 GROUP BY u.id"

	return QueryUser(ctx, query, []any{email}, db)
}

func GetUserByNationalID(
	ctx context.Context,
	nationalID string,
	db DBTX,
) (models.User, error) {
	if nationalID == "" {
		return models.User{}, fmt.Errorf("invalid national ID")
	}

	query := userQuery + " WHERE u.national_id = $1 GROUP BY u.id"

	return QueryUser(ctx, query, []any{nationalID}, db)
}

func GetAllUsers(
	ctx context.Context,
	db DBTX,
) ([]models.User, error) {
	query := userQuery + " GROUP BY u.id ORDER BY u.id"

	return QueryUsers(ctx, query, nil, db)
}

// ---------------- updater

func UpdateUser(
	ctx context.Context,
	newUser models.UpdateUser,
	db DBTX,
) (models.User, error) {
	if newUser.ID <= 0 {
		return models.User{}, fmt.Errorf("invalid user ID")
	}

	query := "UPDATE users SET "

	var args []any
	var updates []string

	i := 1

	if newUser.FirstName != nil {
		updates = append(updates, fmt.Sprintf("first_name = $%d", i))
		args = append(args, *newUser.FirstName)
		i++
	}

	if newUser.LastName != nil {
		updates = append(updates, fmt.Sprintf("last_name = $%d", i))
		args = append(args, *newUser.LastName)
		i++
	}

	if newUser.Phone != nil {
		updates = append(updates, fmt.Sprintf("phone = $%d", i))
		args = append(args, *newUser.Phone)
		i++
	}

	if newUser.Email != nil {
		updates = append(updates, fmt.Sprintf("email = $%d", i))
		args = append(args, *newUser.Email)
		i++
	}

	if newUser.NationalID != nil {
		updates = append(updates, fmt.Sprintf("national_id = $%d", i))
		args = append(args, *newUser.NationalID)
		i++
	}

	if len(updates) == 0 {
		return models.User{}, errors.New("no fields to update")
	}

	updates = append(updates, "updated_at = NOW()")

	query += strings.Join(updates, ", ")
	query += fmt.Sprintf(" WHERE id = $%d", i)

	args = append(args, newUser.ID)

	result, err := db.ExecContext(ctx, query, args...)
	if err != nil {
		return models.User{}, fmt.Errorf("failed to update user: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return models.User{}, err
	}

	if rowsAffected == 0 {
		return models.User{}, sql.ErrNoRows
	}

	return GetUserByID(ctx, newUser.ID, db)
}

// ---------------- delete

func DeleteUser(
	ctx context.Context,
	userID int64,
	db DBTX,
) error {
	if userID <= 0 {
		return fmt.Errorf("invalid user ID")
	}

	query := `
		UPDATE users
		SET deleted_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`

	result, err := db.ExecContext(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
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
