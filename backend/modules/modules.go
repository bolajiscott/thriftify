package modules

import (
	"thriftify/config"
	"thriftify/modules/users"
)

type Modules struct {
	Users *users.UserModule
}

func New(cfg *config.Config) (*Modules, error) {
	return nil, nil
}
