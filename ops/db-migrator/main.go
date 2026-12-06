package main

import (
	"db-migrator/config"
	"flag"
	"fmt"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)
	


func main() {

	// flagパッケージの初期化・オプション引数の解析
	mode := parseMode()

	// マイグレーション用ファイル
	sourceUrl := "file://migrations/"

	// Postgres接続情報
	cfg, err := config.NewConfig()
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	// DB接続用の文字列生成・接続確認
	dsn := fmt.Sprintf(`postgres://%s:%s@%s:%s/%s?sslmode=%s`, cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName, cfg.SSLMode)

	// マイグレーター初期化
	m, err := migrate.New(sourceUrl, dsn)
	if err != nil {
		fmt.Printf("%v:マイグレーターの初期化に失敗しました\n", err)
		return
	}

	// マイグレーション実行
	if err := runMigrateByFlag(m, mode); err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
}

// マイグレーション関数
func runMigrateByFlag(m *migrate.Migrate, mode *string) error {
	
	switch *mode {
	
	// up: マイグレーションファイルをすべて適用
	case "up":
		
		fmt.Println("マイグレーションを実行します")
		if err := m.Up(); err != nil {
			// 適用するものがない場合は正常終了扱い
			if err != migrate.ErrNoChange {
				return fmt.Errorf("%v:マイグレーションファイルの適用に失敗しました(m.Up)", err)
			}
		}
		fmt.Println("マイグレーションを正常に完了しました")
		return nil

	// down: 適用したマイグレーションファイルを1つ手前にロールバック
	case "down":
		fmt.Println("ロールバックを実行します")
		if err := m.Steps(-1); err != nil {
			return fmt.Errorf("%v:ロールバックに失敗しました(m.Steps(-1))", err)
		}
		fmt.Println("ロールバックを正常に完了しました")
		return nil

	// status: 現在適用しているマイグレーションのバージョンを確認
	case "status":
		version, isDirty, err := m.Version()
		if err != nil {
			if err == migrate.ErrNilVersion {
				return fmt.Errorf("%v: マイグレーションファイルは1つも適用されていません", err)
			} else {
				return fmt.Errorf("%v: 適用済みバージョンの取得に失敗しました", err)
			}
		}
		fmt.Printf("適用済みのバージョン: %d\ndirty: %v\n", version, isDirty)
		return nil
	
	// default: Usage()で使い方表示
	default:
		flag.Usage()
    	return fmt.Errorf("不明なmodeが指定されました: %s", *mode)
	}	
}

// オプション引数解析関数（flagパッケージを利用）
func parseMode() *string {
	// マイグレーションのモードをflagパッケージで実装
	const helpMessage = ` --modeの使い方
	up: マイグレーションファイルを最新まで適用する
	down: 適用済みのマイグレーションを1つロールバックする
	status: 適用済みバージョン・Dirtyでないかを確認する
	`
	mode := flag.String("mode", "status", helpMessage)
	
	flag.Parse()

	return mode
}