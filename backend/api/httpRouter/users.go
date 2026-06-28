package httpRouter

import (
	"thriftify/modules/users"
	"thriftify/utils"

	"github.com/gin-gonic/gin"
)

type userHandler struct {
	user *users.UserModule
}

func newUserHandler(user *users.UserModule) *userHandler {
	return &userHandler{
		user: user,
	}
}

func (u *userHandler) Setup(router *gin.RouterGroup) {
	api := router.Group("/users")

	api.POST("/signup", u.handleUserSignup)
	api.POST("/login", u.handleUserLogin)
}

func (u *userHandler) handleUserSignup(ctx *gin.Context) {
	var payload users.ReqUserSignUp
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(400, utils.HttpResponse{
			Message: err.Error(),
		})
		return
	}

	if payload.Email == "" || payload.Password == "" {
		ctx.JSON(400, utils.HttpResponse{
			Message: "invalid email and password",
		})
		return
	}

	err := u.user.SignUp(ctx, &payload)
	if err != nil {
		ctx.JSON(err.Code, utils.HttpResponse{
			Message: err.Message,
		})
		return
	}

	ctx.JSON(200, utils.HttpResponse{
		Message: "signup successful",
	})
}

func (u *userHandler) handleUserLogin(ctx *gin.Context) {
	var payload users.ReqUserLogin
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(400, utils.HttpResponse{
			Message: err.Error(),
		})
		return
	}

	if payload.Email == "" || payload.Password == "" {
		ctx.JSON(400, utils.HttpResponse{
			Message: "invalid email and password",
		})
		return
	}

	access_token, err := u.user.Login(ctx, &payload)
	if err != nil {
		ctx.JSON(err.Code, utils.HttpResponse{
			Message: err.Message,
		})
		return
	}

	ctx.JSON(200, utils.HttpResponse{
		Message: "login success",
		Data:    map[string]string{"accessToken": access_token},
	})
}
