package httpRouter

import (
	"log"
	httpmiddleware "thriftify/api/httpMiddleware"
	"thriftify/config"
	"thriftify/modules/users"
	"thriftify/utils"

	"github.com/gin-gonic/gin"
)

type userHandler struct {
	cfg  *config.Config
	user *users.UserModule
}

func newUserHandler(cfg *config.Config, user *users.UserModule) *userHandler {
	return &userHandler{
		cfg:  cfg,
		user: user,
	}
}

func (u *userHandler) Setup(router *gin.RouterGroup) {
	api := router.Group("/users")

	api.POST("/signup", u.handleUserSignup)
	api.POST("/login", u.handleUserLogin)
	api.GET("/my", httpmiddleware.AuthorizeRequest(u.cfg.JWTConfig.JWTSecret), u.handleGetMyUser)
}

func (u *userHandler) handleUserSignup(ctx *gin.Context) {
	var payload users.ReqUserSignUp
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		log.Println("error binding request body:", err.Error())
		ctx.JSON(400, utils.HttpResponse{
			Message: err.Error(),
		})
		return
	}

	if payload.Email == "" || payload.Password == "" {
		log.Println("invalid email and password")
		ctx.JSON(400, utils.HttpResponse{
			Message: "invalid email and password",
		})
		return
	}

	err := u.user.SignUp(ctx, &payload)
	if err != nil {
		log.Println("error signing up user:", err.Message)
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
		log.Println("error binding request body:", err.Error())
		ctx.JSON(400, utils.HttpResponse{
			Message: err.Error(),
		})
		return
	}

	if payload.Email == "" || payload.Password == "" {
		log.Println("invalid email and password")
		ctx.JSON(400, utils.HttpResponse{
			Message: "invalid email and password",
		})
		return
	}

	access_token, err := u.user.Login(ctx, &payload)
	if err != nil {
		log.Println("error logging in user:", err.Message)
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

func (u *userHandler) handleGetMyUser(ctx *gin.Context) {
	userClaim := ctx.MustGet("user").(map[string]interface{})
	userId, ok := userClaim["userId"].(string)
	if !ok {
		ctx.JSON(400, utils.HttpResponse{
			Message: "invalid user id",
		})
		return
	}

	user, err := u.user.GetUser(ctx, userId)
	if err != nil {
		ctx.JSON(err.Code, utils.HttpResponse{
			Message: err.Message,
		})
		return
	}

	ctx.JSON(200, utils.HttpResponse{
		Message: "user fetched successfully",
		Data:    user,
	})
}
