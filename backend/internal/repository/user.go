package repository

import (
	"database/sql"
	"fmt"

	"easyhomework/internal/database"
	"easyhomework/internal/model"

	"github.com/google/uuid"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(client *database.MySQLClient) *UserRepository {
	return &UserRepository{
		db: client.GetDB(),
	}
}

func (r *UserRepository) GetByPhone(phone string) (*model.User, error) {
	query := `
		SELECT id, phone, name, role, family_id, created_at, updated_at
		FROM users
		WHERE phone = ?
	`

	var user model.User
	err := r.db.QueryRow(query, phone).Scan(
		&user.ID,
		&user.Phone,
		&user.Name,
		&user.Role,
		&user.FamilyID,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &user, nil
}

func (r *UserRepository) GetByID(id uuid.UUID) (*model.User, error) {
	query := `
		SELECT id, phone, name, role, family_id, created_at, updated_at
		FROM users
		WHERE id = ?
	`

	var user model.User
	err := r.db.QueryRow(query, id).Scan(
		&user.ID,
		&user.Phone,
		&user.Name,
		&user.Role,
		&user.FamilyID,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &user, nil
}

func (r *UserRepository) GetFamilyMembers(familyID uuid.UUID) ([]model.User, error) {
	query := `
		SELECT id, phone, name, role, family_id, created_at, updated_at
		FROM users
		WHERE family_id = ?
		ORDER BY created_at ASC
	`

	rows, err := r.db.Query(query, familyID)
	if err != nil {
		return nil, fmt.Errorf("failed to get family members: %w", err)
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var user model.User
		err := rows.Scan(
			&user.ID,
			&user.Phone,
			&user.Name,
			&user.Role,
			&user.FamilyID,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate users: %w", err)
	}

	return users, nil
}

func (r *UserRepository) Create(user *model.User) error {
	query := `
		INSERT INTO users (id, phone, name, role, family_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, NOW(), NOW())
	`

	user.ID = uuid.New()
	_, err := r.db.Exec(query,
		user.ID,
		user.Phone,
		user.Name,
		user.Role,
		user.FamilyID,
	)

	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

func (r *UserRepository) Update(user *model.User) error {
	query := `
		UPDATE users
		SET name = ?, role = ?, updated_at = NOW()
		WHERE id = ?
	`

	_, err := r.db.Exec(query,
		user.Name,
		user.Role,
		user.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}
