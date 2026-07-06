package modules

import (
	"context"
	"errors"
	"log"
	"thriftify/config"
	"thriftify/database/postgres"
	"thriftify/modules/groups"
	"thriftify/modules/users"
)

type Modules struct {
	cfg     *config.Config
	pgStore *postgres.PostgresStore
	Users   *users.UserModule
	Group   *groups.GroupModule
}

func New(ctx context.Context, cfg *config.Config) (*Modules, error) {
	module := Modules{cfg: cfg}

	err := module.initStore(ctx)
	if err != nil {
		log.Printf("error initialising stores:%s\n", err.Error())
		return nil, errors.New("error initialising module")
	}

	err = module.initModules()
	if err != nil {
		log.Printf("error initialising module: %s \n", err.Error())
		return nil, errors.New("error initialising module")
	}

	return &module, nil
}

func (m *Modules) initStore(ctx context.Context) error {
	pgStore, err := postgres.NewPostgresStore(ctx, postgres.Config{
		User:        m.cfg.PostgresConfig.User,
		Password:    m.cfg.PostgresConfig.Password,
		Host:        m.cfg.PostgresConfig.Host,
		Port:        m.cfg.PostgresConfig.Port,
		Database:    m.cfg.PostgresConfig.Database,
		MaxOpenConn: m.cfg.PostgresConfig.MaxConn,
	})
	if err != nil {
		return err
	}
	m.pgStore = pgStore
	log.Println("postgres store setup complete")
	return nil
}

func (m *Modules) initModules() error {
	userModule, err := users.New(users.Options{
		Cfg:      m.cfg,
		UserRepo: m.pgStore.UserStore,
	})
	if err != nil {
		return err
	}
	m.Users = userModule

	groupModule, err := groups.New(&groups.Options{
		GroupMemberRepo: m.pgStore.GroupMembersStore,
		GroupRepo:       m.pgStore.GroupsStore,
	})
	if err != nil {
		return err
	}
	m.Group = groupModule
	return nil
}
