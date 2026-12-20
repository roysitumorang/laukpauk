package config

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// CreateDbConnection opens a pool of at most maxConns connections, shown as applicationName in pg_stat_activity
// unless the URL names one
func CreateDbConnection(ctx context.Context, dataSourceName string, maxConns int32, applicationName string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(dataSourceName)
	if err != nil {
		return nil, err
	}
	config.MaxConns = maxConns
	config.MaxConnIdleTime = 5 * time.Minute
	if _, ok := config.ConnConfig.RuntimeParams["application_name"]; !ok {
		config.ConnConfig.RuntimeParams["application_name"] = applicationName
	}
	db, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}
	if err = db.Ping(ctx); err != nil {
		return nil, err
	}
	return db, nil
}
