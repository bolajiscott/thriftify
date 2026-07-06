package groups

import (
	"context"
	"time"
)

type MemberStatus string
type Interval string
type Currency string

var (
	SUSPENDED MemberStatus = "suspended"
	ACTIVE    MemberStatus = "active"

	MONTHLY Interval = "monthly"
	WEEKLY  Interval = "weekly"

	NAIRA Currency = "naira"
)

type Groups struct {
	ID                   string
	CreatedAt            time.Time
	CreatedBy            string
	Title                string
	Description          string
	ContributionInterval Interval
	ContributionAmount   int64
	ContributionCurrency Currency
	ContributionGoal     int64
	MaxMembers           int
}

type GroupMembers struct {
	ID           string
	Status       MemberStatus
	CreatedAt    time.Time
	GroupID      string
	MemberUserID string
	IsGroupAdmin bool
}

type GroupRepo interface {
	Save(ctx context.Context, group *Groups) (string, error)
	CheckGroupUnique(ctx context.Context, createdByID, groupTitle string) (bool, error)
}

type GroupMemberRepo interface {
	Save(ctx context.Context, group *GroupMembers) (string, error)
	CheckIsGroupMember(ctx context.Context, userId, groupId string) (bool, error)
	GetMyGroups(ctx context.Context, userId string) ([]Groups, error)
}
