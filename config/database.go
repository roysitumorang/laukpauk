package config

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateDbConnection(ctx context.Context, dataSourceName string, maxConns int32) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(dataSourceName)
	if err != nil {
		return nil, err
	}
	config.MaxConns = int32(maxConns)
	config.MaxConnIdleTime = 5 * time.Minute
	if _, ok := config.ConnConfig.RuntimeParams["application_name"]; !ok {
		config.ConnConfig.RuntimeParams["application_name"] = "laukpauk"
		if AppName != "" {
			config.ConnConfig.RuntimeParams["application_name"] = AppName
		}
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
