package postgres

import (
	"context"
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
	return "", nil
}
func (s *pgUserRepo) GetUserByEmail(ctx context.Context, email string) (*users.Users, error) {
	return nil, nil
}

func (s *pgUserRepo) GetUserByID(ctx context.Context, userId string) (*users.Users, error) {
	return nil, nil
}
