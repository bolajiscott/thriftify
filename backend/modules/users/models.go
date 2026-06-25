package users

import "time"

type ReqUserSignUp struct {
	Firstname string `json:"firstName"`
	Lastname  string `json:"lastName"`
	Email     string `json:"email"`
	Password  string `json:"password"`
}

type ReqUserLogin struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RespGetUser struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	Firstname string    `json:"firstName"`
	Lastname  string    `json:"lastName"`
	Email     string    `json:"email"`
}
