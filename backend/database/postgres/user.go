package postgres

import (
	"context"
	"database/sql"
	"errors"
	"thriftify/modules/users"

	"github.com/jackc/pgx/v5/pgxpool"
)

type pgUserRepo struct {
	pool *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) *pgUserRepo {
	return &pgUserRepo{pool}
}

func (s *pgUserRepo) Save(ctx context.Context, user *users.Users) (string, error) {
	const query = `INSERT INTO users (id, firstname, lastname, email, password_hash, created_at) 
	               VALUES ($1, $2, $3, $4, $5, $6) 
	               RETURNING id`

	var userID string
	err := s.pool.QueryRow(ctx, query, user.ID, user.Firstname, user.Lastname, user.Email, user.PasswordHash, user.CreatedAt).Scan(&userID)
	if err != nil {
		return "", err
	}

	return userID, nil
}

func (s *pgUserRepo) GetUserByEmail(ctx context.Context, email string) (*users.Users, error) {
	const query = `SELECT id, firstname, lastname, email, password_hash, created_at FROM users WHERE email = $1`

	user := &users.Users{}
	err := s.pool.QueryRow(ctx, query, email).Scan(&user.ID, &user.Firstname, &user.Lastname, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return user, nil
}

func (s *pgUserRepo) GetUserByID(ctx context.Context, userId string) (*users.Users, error) {
	const query = `SELECT id, firstname, lastname, email, password_hash, created_at FROM users WHERE id = $1`

	user := &users.Users{}
	err := s.pool.QueryRow(ctx, query, userId).Scan(&user.ID, &user.Firstname, &user.Lastname, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		return nil, err
	}

	return user, nil
}
