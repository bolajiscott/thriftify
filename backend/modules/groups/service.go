package groups

import (
	"context"
	"log"
	"strings"
	"thriftify/utils"
	"time"

	"github.com/google/uuid"
)

type Options struct {
	GroupRepo       GroupRepo
	GroupMemberRepo GroupMemberRepo
}
type GroupModule struct {
	groupRepo       GroupRepo
	groupMemberRepo GroupMemberRepo
}

func New(opt *Options) (*GroupModule, error) {
	return &GroupModule{
		groupRepo:       opt.GroupRepo,
		groupMemberRepo: opt.GroupMemberRepo,
	}, nil
}

func (g *GroupModule) CreateGroup(ctx context.Context, userID string, payload ReqCreateGroup) (*GetGroupResponse, *utils.AppError) {
	ok, err := g.groupRepo.CheckGroupUnique(ctx, userID, payload.Title)
	if err != nil {
		log.Println("error checking group uniqueness:", err.Error())
		return nil, utils.NewAppError(500, "something went wrong. try again later", nil)
	}
	if !ok {
		return nil, utils.NewAppError(400, "group with that title already exists", nil)
	}

	group := &Groups{
		ID:                   uuid.NewString(),
		CreatedAt:            time.Now(),
		CreatedBy:            userID,
		Title:                strings.ToLower(payload.Title),
		Description:          payload.Description,
		ContributionAmount:   payload.ContributionAmount,
		ContributionInterval: Interval(payload.ContributionInterval),
		ContributionCurrency: "ngn",
		ContributionGoal:     payload.ContributionGoal,
		MaxMembers:           payload.MaxMembers,
	}

	id, err := g.groupRepo.Save(ctx, group)
	if err != nil {
		log.Println("error saving group:", err.Error())
		return nil, utils.NewAppError(500, "something went wrong. try again later", nil)
	}

	_, err = g.groupMemberRepo.Save(ctx, &GroupMembers{
		ID:           uuid.NewString(),
		CreatedAt:    time.Now(),
		GroupID:      id,
		MemberUserID: group.CreatedBy,
		IsGroupAdmin: true,
		Status:       MemberStatus(ACTIVE),
	})
	if err != nil {
		log.Println("error adding admin as group member", err.Error())
	}

	return &GetGroupResponse{
		ID:                   id,
		CreatedAt:            group.CreatedAt,
		Title:                group.Title,
		Description:          group.Description,
		ContributionAmount:   group.ContributionAmount,
		ContributionGoal:     group.ContributionGoal,
		ContributionInterval: string(group.ContributionInterval),
	}, nil
}
func (g *GroupModule) JoinGroup(ctx context.Context, payload ReqJoinGroup) *utils.AppError {
	isMember, err := g.groupMemberRepo.CheckIsGroupMember(ctx, payload.UserID, payload.GroupID)
	if err != nil {
		log.Println("error checking group membership:", err.Error())
		return utils.NewAppError(500, "something went wrong. try again later", nil)
	}

	if isMember {
		return utils.NewAppError(400, "user is already a member of the group", nil)
	}
	// Check if group is still active to accept new memeber

	_, err = g.groupMemberRepo.Save(ctx, &GroupMembers{
		GroupID:      payload.GroupID,
		MemberUserID: payload.UserID,
	})
	if err != nil {
		log.Println("error saving group member:", err.Error())
		return utils.NewAppError(500, "something went wrong. try again later", nil)
	}
	return nil
}
func (g *GroupModule) GetGroupMembers(ctx context.Context) {}
func (g *GroupModule) GetMyGroups(ctx context.Context, userId string) ([]GetGroupResponse, *utils.AppError) {

	groups, err := g.groupMemberRepo.GetMyGroups(ctx, userId)
	if err != nil {
		log.Println("error getting my groups:", err.Error())
		return nil, utils.NewAppError(500, "failed to get my groups", nil)
	}

	var responses []GetGroupResponse
	for _, group := range groups {
		responses = append(responses, GetGroupResponse{
			ID:        group.ID,
			CreatedAt: group.CreatedAt,
			Title:     group.Title,
		})
	}

	return responses, nil
}

func (g *GroupModule) GetGroupByID(ctx context.Context, groupId string) (*GetGroupResponse, *utils.AppError) {

	return nil, nil
}
