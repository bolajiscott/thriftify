package postgres

import (
	"context"
	"database/sql"
	"errors"
	"thriftify/modules/groups"

	"github.com/jackc/pgx/v5/pgxpool"
)

type pgGroupRepo struct {
	pool *pgxpool.Pool
}

func NewGroupRepo(pool *pgxpool.Pool) *pgGroupRepo {
	return &pgGroupRepo{pool}
}

func (s *pgGroupRepo) Save(ctx context.Context, group *groups.Groups) (string, error) {
	const query = `INSERT INTO groups (
		id,
		created_at,
		created_by,
		title,
		description,
		contribution_interval,
		contribution_amount,
		contribution_currency,
		contribution_goal,
		max_members
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id`

	currency := string(group.ContributionCurrency)
	if currency == "" {
		currency = string(groups.NAIRA)
	}

	var groupID string
	err := s.pool.QueryRow(
		ctx,
		query,
		group.ID,
		group.CreatedAt,
		group.CreatedBy,
		group.Title,
		group.Description,
		string(group.ContributionInterval),
		group.ContributionAmount,
		currency,
		group.ContributionGoal,
		group.MaxMembers,
	).Scan(&groupID)
	if err != nil {
		return "", err
	}

	return groupID, nil
}

func (s *pgGroupRepo) CheckGroupUnique(ctx context.Context, createdByID, groupTitle string) (bool, error) {
	const query = `SELECT EXISTS (
		SELECT 1
		FROM groups
		WHERE created_by = $1 AND lower(title) = lower($2)
	)`

	var exists bool
	err := s.pool.QueryRow(ctx, query, createdByID, groupTitle).Scan(&exists)
	if err != nil {
		return false, err
	}

	return !exists, nil
}

func (s *pgGroupRepo) GetUserByID(ctx context.Context, userId string) (*groups.Groups, error) {
	const query = `SELECT id, created_at, created_by, title, description, contribution_interval, contribution_amount, contribution_currency, contribution_goal, max_members
	FROM groups
	WHERE id = $1`

	group := &groups.Groups{}
	err := s.pool.QueryRow(ctx, query, userId).Scan(
		&group.ID,
		&group.CreatedAt,
		&group.CreatedBy,
		&group.Title,
		&group.Description,
		&group.ContributionInterval,
		&group.ContributionAmount,
		&group.ContributionCurrency,
		&group.ContributionGoal,
		&group.MaxMembers,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return group, nil
}
