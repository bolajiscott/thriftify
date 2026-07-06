package groups

import "time"

type ReqCreateGroup struct {
	Title                string `json:"title"`
	Description          string `json:"description"`
	ContributionAmount   int64  `json:"contributionAmount"`
	ContributionGoal     int64  `json:"contributionGoal"`
	ContributionInterval string `json:"contributionInterval"`
	MaxMembers           int    `json:"maxMembers"`
}

type ReqJoinGroup struct {
	GroupID string `json:"group_id"`
	UserID  string `json:"user_id"`
}

type GetGroupResponse struct {
	ID                   string    `json:"id"`
	Title                string    `json:"title"`
	Description          string    `json:"description"`
	CreatedAt            time.Time `json:"createdAt"`
	ContributionAmount   int64     `json:"contributionAmount"`
	ContributionGoal     int64     `json:"contributionGoal"`
	ContributionInterval string    `json:"contributionInterval"`
	MaxMembers           int       `json:"maxMembers"`
}
