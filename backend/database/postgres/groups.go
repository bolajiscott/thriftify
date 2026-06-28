package postgres

import (
	"context"
	"thriftify/modules/groups"

	"github.com/jackc/pgx/v5/pgxpool"
)

type pgGroupRepo struct {
	pool *pgxpool.Pool
}

func NewGroupRepo(pool *pgxpool.Pool) *pgGroupRepo {
	return &pgGroupRepo{pool}
}

func (s *pgGroupRepo) Save(ctx context.Context, user *groups.Groups) (string, error) {
	return "", nil
}
func (s *pgGroupRepo) CheckGroupUnique(ctx context.Context, createdByID, groupTitle string) (bool, error) {
	return false, nil
}

func (s *pgGroupRepo) GetUserByID(ctx context.Context, userId string) (*groups.Groups, error) {
	return nil, nil
}
