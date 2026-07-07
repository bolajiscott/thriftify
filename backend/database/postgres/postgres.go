package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStore struct {
	connPool *pgxpool.Pool
	dsn      string
	cfg      *Config

	UserStore         *pgUserRepo
	GroupsStore       *pgGroupRepo
	GroupMembersStore *pgGroupMemberRepo
}

type Config struct {
	User, Password, Host, Database string
	Port, MaxOpenConn              int64
}

func NewPostgresStore(ctx context.Context, cfg Config) (*PostgresStore, error) {
	dsn := fmt.Sprintf("postgresql://%s:%s@%s:%d/%s", cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Database)

	pg := &PostgresStore{}
	pg.cfg = &cfg
	pg.dsn = dsn

	err := pg.setupConnection(ctx)
	if err != nil {
		return nil, err
	}

	pg.UserStore = NewUserRepo(pg.connPool)
	pg.GroupsStore = NewGroupRepo(pg.connPool)
	pg.GroupMembersStore = NewGroupMemberRepo(pg.connPool)

	return pg, nil
}

func (pg *PostgresStore) setupConnection(ctx context.Context) error {
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s",
		pg.cfg.User,
		pg.cfg.Password,
		pg.cfg.Host,
		pg.cfg.Port,
		pg.cfg.Database)

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return err
	}

	config.MaxConns = int32(pg.cfg.MaxOpenConn) // Maximum connections in the pool
	config.MinConns = 5                         // Minimum connections to keep alive
	config.MaxConnLifetime = 30 * time.Minute   // Max time a connection can exist
	config.MaxConnIdleTime = 15 * time.Minute   // Max time an idle connection stays in pool
	config.HealthCheckPeriod = 1 * time.Minute  // Interval to check connection health

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return err
	}

	// 4. Verify connectivity
	if err := pool.Ping(ctx); err != nil {
		return err
	}
	pg.connPool = pool
	return nil
}
