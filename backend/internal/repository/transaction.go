package repository

import "context"

// Transaction は処理中だけ有効なリポジトリを渡し、エラー時はロールバックする。
type Transaction[T any] func(context.Context, func(T) error) error
