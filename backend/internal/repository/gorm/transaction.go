package gormrepo

import (
	"context"

	"gorm.io/gorm"

	"github.com/traP-jp/h26_07/backend/internal/repository"
)

// トランザクション専用の接続を各ユースケースのインターフェースに絞って渡す。
func NewTransaction[T any](db *gorm.DB, bind func(*Repository) T) repository.Transaction[T] {
	return func(ctx context.Context, run func(T) error) error {
		return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			return run(bind(NewRepository(tx)))
		})
	}
}
