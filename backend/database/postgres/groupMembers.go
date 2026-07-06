package postgres

import (
	"context"
	"thriftify/modules/groups"

	"github.com/jackc/pgx/v5/pgxpool"
)

type pgGroupMemberRepo struct {
	pool *pgxpool.Pool
}

func NewGroupMemberRepo(pool *pgxpool.Pool) *pgGroupMemberRepo {
	return &pgGroupMemberRepo{pool}
}

func (s *pgGroupMemberRepo) Save(ctx context.Context, group *groups.GroupMembers) (string, error) {
	const query = `INSERT INTO group_members (id, status, created_at, group_id, member_user_id, is_group_admin) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`

	var memberID string
	err := s.pool.QueryRow(ctx, query, group.ID, string(group.Status), group.CreatedAt, group.GroupID, group.MemberUserID, group.IsGroupAdmin).Scan(&memberID)
	if err != nil {
		return "", err
	}

	return memberID, nil
}

func (s *pgGroupMemberRepo) CheckIsGroupMember(ctx context.Context, userId, groupId string) (bool, error) {
	const query = `SELECT EXISTS (SELECT 1 FROM group_members WHERE member_user_id = $1 AND group_id = $2)`

	var exists bool
	err := s.pool.QueryRow(ctx, query, userId, groupId).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func (s *pgGroupMemberRepo) GetMyGroups(ctx context.Context, userId string) ([]groups.Groups, error) {
	const query = `SELECT g.id, g.created_at, g.created_by, g.title, g.description, g.contribution_interval, g.contribution_amount, g.contribution_currency, g.contribution_goal, g.max_members
	FROM groups g
	JOIN group_members gm ON gm.group_id = g.id
	WHERE gm.member_user_id = $1`

	rows, err := s.pool.Query(ctx, query, userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groupsList []groups.Groups
	for rows.Next() {
		group := groups.Groups{}
		err := rows.Scan(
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
			return nil, err
		}
		groupsList = append(groupsList, group)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return groupsList, nil
}
