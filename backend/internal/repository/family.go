package repository

import (
	"database/sql"
	"fmt"

	"easyhomework/internal/database"
	"easyhomework/internal/model"

	"github.com/google/uuid"
)

type FamilyRepository struct {
	db *sql.DB
}

func NewFamilyRepository(client *database.MySQLClient) *FamilyRepository {
	return &FamilyRepository{
		db: client.GetDB(),
	}
}

func (r *FamilyRepository) GetByID(id uuid.UUID) (*model.Family, error) {
	query := `
		SELECT id, name, created_at, updated_at
		FROM families
		WHERE id = ?
	`

	var family model.Family
	err := r.db.QueryRow(query, id).Scan(
		&family.ID,
		&family.Name,
		&family.CreatedAt,
		&family.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("family not found")
		}
		return nil, fmt.Errorf("failed to get family: %w", err)
	}

	return &family, nil
}

func (r *FamilyRepository) Create(family *model.Family) error {
	query := `
		INSERT INTO families (id, name, created_at, updated_at)
		VALUES (?, ?, NOW(), NOW())
	`

	family.ID = uuid.New()
	_, err := r.db.Exec(query,
		family.ID,
		family.Name,
	)

	if err != nil {
		return fmt.Errorf("failed to create family: %w", err)
	}

	return nil
}

func (r *FamilyRepository) Update(family *model.Family) error {
	query := `
		UPDATE families
		SET name = ?, updated_at = NOW()
		WHERE id = ?
	`

	_, err := r.db.Exec(query,
		family.Name,
		family.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update family: %w", err)
	}

	return nil
}
