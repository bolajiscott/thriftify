package httpRouter

import (
	"thriftify/modules/groups"
	"thriftify/utils"

	"github.com/gin-gonic/gin"
)

type groupHandler struct {
	groups *groups.GroupModule
}

func newGroupHandler(groups *groups.GroupModule) *groupHandler {
	return &groupHandler{groups}
}

func (g *groupHandler) Setup(grp *gin.RouterGroup) {
	route := grp.Group("/groups")

	route.POST("/", g.handleCreateGroup)
	route.POST("/:groupid/join", g.handleJoinGroup)
	route.GET("/:groupid/members", g.handleGetGroupMembers)
	route.GET("/my", g.handleGetMyGroups)
}

func (g *groupHandler) handleCreateGroup(ctx *gin.Context) {
	ctx.JSON(200, utils.HttpResponse{
		Message: "group created",
	})
}

func (g *groupHandler) handleJoinGroup(ctx *gin.Context) {
	ctx.JSON(200, utils.HttpResponse{
		Message: "join group successfully",
	})
}

func (g *groupHandler) handleGetGroupMembers(ctx *gin.Context) {
	ctx.JSON(200, utils.HttpResponse{
		Message: "success",
	})
}

func (g *groupHandler) handleGetMyGroups(ctx *gin.Context) {
	ctx.JSON(200, utils.HttpResponse{
		Message: "success",
	})
}
