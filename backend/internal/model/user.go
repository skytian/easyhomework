package model

import (
	"time"

	"github.com/google/uuid"
)

type UserRole string

const (
	RoleParent      UserRole = "parent"
	RoleChild       UserRole = "child"
	RoleGrandparent UserRole = "grandparent"
)

type User struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Phone     string    `json:"phone" db:"phone"`
	Name      string    `json:"name" db:"name"`
	Role      UserRole  `json:"role" db:"role"`
	FamilyID  uuid.UUID `json:"family_id" db:"family_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type Family struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type LoginRequest struct {
	Phone string `json:"phone" binding:"required"`
	Code  string `json:"code" binding:"required"`
}

type LoginResponse struct {
	Token  string `json:"token"`
	User   User   `json:"user"`
	Family Family `json:"family"`
}
