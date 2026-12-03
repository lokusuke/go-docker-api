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

	// マイグレーション実行
	if err := runMigrate(sourceUrl, dsn); err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
}

func runMigrate(sourceUrl string, dsn string) error {

	// マイグレーター初期化
	m, err := migrate.New(sourceUrl, dsn)
	if err != nil {
		return fmt.Errorf("%v:マイグレーターの初期化に失敗しました(m.Steps(-1))\n", err)
	}

	// マイグレーションのモードをflagパッケージで実装
	const helpMessage = ` --modeの使い方
	xxxxx
	xxxxx
	`

	flag.Usage()
	mode := flag.String("mode", "status", helpMessage)
	
	flag.Parse()

	switch *mode {
	
	// up: マイグレーションファイルをすべて適用
	case "up":
		
		fmt.Println("マイグレーションを実行します")
		if err := m.Up(); err != nil {
			// 適用するものがない場合は正常終了扱い
			if err != migrate.ErrNoChange {
				return fmt.Errorf("%v:マイグレーションファイルの適用に失敗しました(m.Steps(-1))\n", err)
			}
		}
		fmt.Println("マイグレーションを正常に完了しました")
		return nil

	// down: 適用したマイグレーションファイルを1つ手前にロールバック
	case "down":
		fmt.Println("ロールバックを実行します")
		if err := m.Steps(-1); err != nil {
			return fmt.Errorf("%v:１回のロールバックに失敗しました(m.Steps(-1))\n", err)
		}
		fmt.Println("ロールバックを正常に完了しました")
		return nil

	// status: 現在適用しているマイグレーションのバージョンを確認
	case "status":
		version, isDirty, err := m.Version()
		if err != nil {
			if err == migrate.ErrNilVersion {
				return fmt.Errorf("%v: マイグレーションファイルは1つも適用されていません\n", err)
			} else {
				return fmt.Errorf("%v: 適用済みバージョンの取得に失敗しました\n", err)
			}
		}
		fmt.Printf("適用済みのバージョン: %d\n dirty: %v\n", version, isDirty)
		return nil
	
	// default: Usage()で使い方表示
	default:
		flag.Usage()
    	return fmt.Errorf("不明なmodeが指定されました: %s", *mode)
	}	
}