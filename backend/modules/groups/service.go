package groups

import "context"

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

func (g *GroupModule) CreateGroup(ctx context.Context, payload ReqCreateGroup) {}
func (g *GroupModule) JoinGroup(ctx context.Context, payload ReqJoinGroup)     {}
func (g *GroupModule) GetGroupMembers(ctx context.Context)                     {}
func (g *GroupModule) GetMyGroups(ctx context.Context)                         {}
