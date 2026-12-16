package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/judasangel/user-api/internal/models"
)

var ErrEmailTaken = errors.New("email already in use")

type PostgresUserRepository struct {
	db *pgxpool.Pool
}

// Comprobación en tiempo de compilación: falla si no cumple la interfaz.
var _ UserRepository = (*PostgresUserRepository)(nil)

func NewPostgresUserRepository(db *pgxpool.Pool) *PostgresUserRepository {
	return &PostgresUserRepository{db: db}
}

func (r *PostgresUserRepository) FindAll() ([]models.User, error) {
	rows, err := r.db.Query(context.Background(),
		"SELECT id, name, surname, email FROM users ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]models.User, 0)
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Surname, &u.Email); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *PostgresUserRepository) FindByID(id int) (models.User, error) {
	var u models.User
	err := r.db.QueryRow(context.Background(),
		"SELECT id, name, surname, email FROM users WHERE id = $1", id,
	).Scan(&u.ID, &u.Name, &u.Surname, &u.Email)

	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, ErrNotFound
	}
	if err != nil {
		return models.User{}, err
	}
	return u, nil
}

func (r *PostgresUserRepository) Create(u models.User) (models.User, error) {
	err := r.db.QueryRow(context.Background(),
		"INSERT INTO users (name, surname, email) VALUES ($1, $2, $3) RETURNING id",
		u.Name, u.Surname, u.Email,
	).Scan(&u.ID)

	if isUniqueViolation(err) {
		return models.User{}, ErrEmailTaken
	}
	if err != nil {
		return models.User{}, err
	}
	return u, nil
}

func (r *PostgresUserRepository) Update(id int, u models.User) (models.User, error) {
	tag, err := r.db.Exec(context.Background(),
		"UPDATE users SET name = $1, surname = $2, email = $3 WHERE id = $4",
		u.Name, u.Surname, u.Email, id,
	)

	if isUniqueViolation(err) {
		return models.User{}, ErrEmailTaken
	}
	if err != nil {
		return models.User{}, err
	}
	if tag.RowsAffected() == 0 {
		return models.User{}, ErrNotFound
	}
	u.ID = id
	return u, nil
}

func (r *PostgresUserRepository) Delete(id int) error {
	tag, err := r.db.Exec(context.Background(),
		"DELETE FROM users WHERE id = $1", id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// isUniqueViolation detecta el error 23505 de PostgreSQL (violación de UNIQUE).
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
