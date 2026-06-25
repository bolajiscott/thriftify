package httpHandler

import (
	"thriftify/modules/users"
	"thriftify/utils"

	"github.com/gin-gonic/gin"
)

type userHandler struct {
	user *users.UserModule
}

func NewUserHandler() {}

func (u *userHandler) HandleUserSignup(ctx *gin.Context) {
	var payload users.ReqUserSignUp
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(400, utils.HttpResponse{
			Message: err.Error(),
		})
		return
	}
}

func (u *userHandler) HandleUserLogin(ctx *gin.Context) {
	var payload users.ReqUserLogin
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(400, utils.HttpResponse{
			Message: err.Error(),
		})
		return
	}
}
