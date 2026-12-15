package database

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"github.com/traP-jp/h26_07/backend/internal/dbmodel"
)

func OpenAndMigrate(ctx context.Context, dsn string) (*gorm.DB, func() error, error) {
	if dsn == "" {
		return nil, nil, errors.New("database connection is required: set DATABASE_URL or DB_HOST/DB_PORT/DB_USER/DB_PASSWORD/DB_NAME")
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, nil, fmt.Errorf("open database: %w", err)
	}
	pool, err := db.DB()
	if err != nil {
		return nil, nil, fmt.Errorf("get database connection pool: %w", err)
	}
	if err := dbmodel.AutoMigrate(ctx, db); err != nil {
		_ = pool.Close()
		return nil, nil, fmt.Errorf("migrate database: %w", err)
	}
	return db, pool.Close, nil
}
