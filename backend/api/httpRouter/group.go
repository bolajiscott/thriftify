package httpRouter

import (
	"log"
	httpmiddleware "thriftify/api/httpMiddleware"
	"thriftify/config"
	"thriftify/modules/groups"
	"thriftify/utils"

	"github.com/gin-gonic/gin"
)

type groupHandler struct {
	cfg    *config.Config
	groups *groups.GroupModule
}

func newGroupHandler(cfg *config.Config, groups *groups.GroupModule) *groupHandler {
	return &groupHandler{
		cfg:    cfg,
		groups: groups,
	}
}

func (g *groupHandler) Setup(grp *gin.RouterGroup) {
	route := grp.Group("/groups")

	route.Use(httpmiddleware.AuthorizeRequest(g.cfg.JWTConfig.JWTSecret))

	route.POST("", g.handleCreateGroup)
	route.POST("/:groupid/join", g.handleJoinGroup)
	route.GET("/:groupid/members", g.handleGetGroupMembers)
	route.GET("/my", g.handleGetMyGroups)
}

func (g *groupHandler) handleCreateGroup(ctx *gin.Context) {
	userClaims := ctx.MustGet("user").(map[string]interface{})
	userID := userClaims["userId"].(string)

	var payload groups.ReqCreateGroup
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		log.Println("error binding request body: ", err.Error())
		ctx.JSON(400, utils.HttpResponse{
			Message: "invalid request payload",
		})
		return
	}

	if payload.Title == "" || payload.ContributionAmount <= 0 || payload.ContributionInterval == "" {
		ctx.JSON(400, utils.HttpResponse{
			Message: "missing required fields: title, contribution_amount, contribution_interval",
		})
		return
	}

	group, err := g.groups.CreateGroup(ctx, userID, payload)
	if err != nil {
		log.Println("error creating group: ", err.Error())
		ctx.JSON(err.Code, utils.HttpResponse{
			Message: err.Message,
		})
		return
	}

	ctx.JSON(200, utils.HttpResponse{
		Message: "group created",
		Data:    group,
	})
}

func (g *groupHandler) handleJoinGroup(ctx *gin.Context) {
	groupID := ctx.Param("groupid")
	userId := ctx.MustGet("user").(map[string]interface{})["user_id"].(string)

	err := g.groups.JoinGroup(ctx, groups.ReqJoinGroup{
		GroupID: groupID,
		UserID:  userId,
	})
	if err != nil {
		ctx.JSON(err.Code, utils.HttpResponse{
			Message: err.Message,
		})
		return
	}
	ctx.JSON(200, utils.HttpResponse{
		Message: "join group successfully",
	})
}

func (g *groupHandler) handleGetGroupMembers(ctx *gin.Context) {
	groupID := ctx.Param("groupid")
	ctx.JSON(200, utils.HttpResponse{
		Message: "success",
		Data:    groupID,
	})
}

func (g *groupHandler) handleGetMyGroups(ctx *gin.Context) {
	userClaims := ctx.MustGet("user").(map[string]interface{})
	userID := userClaims["user_id"].(string)

	groups, err := g.groups.GetMyGroups(ctx, userID)
	if err != nil {
		ctx.JSON(err.Code, utils.HttpResponse{
			Message: err.Message,
		})
		return
	}
	ctx.JSON(200, utils.HttpResponse{
		Message: "success",
		Data:    groups,
	})
}
