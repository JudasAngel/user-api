package repository

import (
	"errors"

	"github.com/judasangel/user-api/internal/models"
)

var ErrNotFound = errors.New("user not found")

// UserRepository define qué operaciones necesita la capa de negocio.
// Cualquier implementación (memoria, PostgreSQL, etc.) debe cumplir este contrato.
type UserRepository interface {
	FindAll() ([]models.User, error)
	FindByID(id int) (models.User, error)
	Create(u models.User) (models.User, error)
	Update(id int, u models.User) (models.User, error)
	Delete(id int) error
}
