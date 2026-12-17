package repository

import (
	"errors"

	"github.com/judasangel/user-api/internal/models"
)

var ErrNotFound = errors.New("user not found")

// UserRepository defines what operations the business layer needs.
// Any implementation (memory, PostgreSQL, etc.) must comply with this contract.
type UserRepository interface {
	FindAll() ([]models.User, error)
	FindByID(id int) (models.User, error)
	Create(u models.User) (models.User, error)
	Update(id int, u models.User) (models.User, error)
	Delete(id int) error
}
