package repository

import (
	"errors"
	"sync"

	"github.com/judasangel/user-api/internal/models"
)

var ErrNotFound = errors.New("user not found")

type UserRepository struct {
	mu     sync.RWMutex
	users  map[int]models.User
	nextID int
}

func NewUserRepository() *UserRepository {
	return &UserRepository{
		users:  make(map[int]models.User),
		nextID: 1,
	}
}

func (r *UserRepository) FindAll() []models.User {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]models.User, 0, len(r.users))
	for _, u := range r.users {
		result = append(result, u)
	}
	return result
}

func (r *UserRepository) FindByID(id int) (models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	u, ok := r.users[id]
	if !ok {
		return models.User{}, ErrNotFound
	}
	return u, nil
}

func (r *UserRepository) Create(u models.User) models.User {
	r.mu.Lock()
	defer r.mu.Unlock()

	u.ID = r.nextID
	r.nextID++
	r.users[u.ID] = u
	return u
}

func (r *UserRepository) Update(id int, u models.User) (models.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.users[id]; !ok {
		return models.User{}, ErrNotFound
	}
	u.ID = id
	r.users[id] = u
	return u, nil
}

func (r *UserRepository) Delete(id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.users[id]; !ok {
		return ErrNotFound
	}
	delete(r.users, id)
	return nil
}
