package users

import (
	"context"
	"errors"
	"log"
	"strings"
	"thriftify/config"
	"thriftify/utils"
	"time"

	"github.com/google/uuid"
)

type Options struct {
	Cfg      *config.Config
	UserRepo UserRepository
}

func (opts Options) valid() error {
	// CAUTION: Interface checks do not work
	if opts.UserRepo == nil {
		return errors.New("missing user repository")
	}

	return nil
}

type UserModule struct {
	cfg  *config.Config
	repo UserRepository
}

func New(opt Options) (*UserModule, error) {
	if err := opt.valid(); err != nil {
		return nil, err
	}
	return &UserModule{
		cfg:  opt.Cfg,
		repo: opt.UserRepo,
	}, nil
}

func (u *UserModule) SignUp(ctx context.Context, payload *ReqUserSignUp) *utils.AppError {
	userExist, err := u.repo.GetUserByEmail(ctx, strings.ToLower(payload.Email))
	if err != nil {
		log.Println("error checking user existence:", err.Error())
		return utils.NewAppError(500, "something went wrong. try again later", nil)
	}

	if userExist != nil {
		return utils.NewAppError(400, "user with email already exist", nil)
	}

	passwordHash, err := utils.HashString(payload.Password, 10)
	if err != nil {
		return utils.NewAppError(500, "something went wrong. try again later", nil)
	}
	user := &Users{
		ID:           uuid.NewString(),
		Firstname:    strings.ToLower(payload.Firstname),
		Lastname:     strings.ToLower(payload.Lastname),
		Email:        strings.ToLower(payload.Email),
		PasswordHash: passwordHash,
		CreatedAt:    time.Now(),
	}

	_, err = u.repo.Save(ctx, user)
	if err != nil {
		return utils.NewAppError(500, "something went wrong. try again later", nil)
	}
	return nil
}

func (u *UserModule) Login(ctx context.Context, payload *ReqUserLogin) (string, *utils.AppError) {
	user, err := u.repo.GetUserByEmail(ctx, strings.ToLower(payload.Email))
	if err != nil {
		log.Println("error getting user by email:", err.Error())
		return "", utils.NewAppError(500, "something went wrong. try again later", nil)
	}

	if user == nil {
		return "", utils.NewAppError(400, "invalid login credentials", nil)
	}

	ok := utils.CompareHashMatchString(user.PasswordHash, payload.Password)
	if !ok {
		return "", utils.NewAppError(400, "invalid login credentials", nil)
	}
	access_token, err := utils.GenerateJWTToken(map[string]interface{}{
		"userId": user.ID,
		"email":  user.Email,
	}, u.cfg.JWTConfig.JWTSecret, time.Hour*24)
	if err != nil {
		return "", utils.NewAppError(500, "something went wrong. try again later", nil)
	}
	return access_token, nil
}

func (u *UserModule) GetUser(ctx context.Context, userId string) (*RespGetUser, *utils.AppError) {
	user, err := u.repo.GetUserByID(ctx, userId)
	if err != nil {
		return nil, utils.NewAppError(500, "something went wrong. try again later", nil)
	}

	if user == nil {
		return nil, utils.NewAppError(400, "user not found", nil)
	}
	return &RespGetUser{
		ID:        user.ID,
		Firstname: user.Firstname,
		Lastname:  user.Lastname,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}, nil
}
