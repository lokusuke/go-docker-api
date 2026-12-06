package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)


func Connect(ctx context.Context, dsn string) (*sql.DB, error) {
	// DB構造体の初期化
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		fmt.Println(err.Error())
		return nil, err
	}

	// DB接続確認の試行回数
	retryCount := 3

	// DB接続確認（タイムアウト付きで3回施行）
	for i := range retryCount {

		ctx, cancel := context.WithTimeout(ctx, 3 * time.Second)

		err = db.PingContext(ctx)
		cancel()

		if err != nil {
			fmt.Println(err.Error())

			if i == retryCount - 1 {
				return nil, err
			}

			time.Sleep(1 * time.Second)
			continue
		}
		break
	}
	return db, nil
}