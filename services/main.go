package main

import (
	"context"
	"fmt"
	"go-docker-api/application"
	"go-docker-api/config"
	"go-docker-api/infrastructure/postgres"
	"go-docker-api/interface/handler"
	"log"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	fmt.Println("Gin API Server is starting...")

	// コンフィグ生成
	cfg, err := config.NewConfig()
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	// SQL接続用コンテキスト生成
	ctx := context.Background()

	// DB接続用の文字列生成・接続確認
	dsn := fmt.Sprintf(`postgres://%s:%s@%s:%s/%s?sslmode=%s`, cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName, cfg.SSLMode)
	db, err := postgres.Connect(ctx, dsn)
	if err != nil {
		log.Fatal("DB接続エラー発生したため、APIサービスを停止します。")
	}

	// インフラ層の初期化
	userRepo := postgres.NewUserRepository(db)

	// リポジトリ注入
	userUsecase := application.NewUserUsecase(userRepo)

	// ユースケース注入
	userHandler := handler.NewUserHandler(userUsecase)

	// Gin Engine作成
	r := gin.Default()

	// ミドルウェア登録

	// ルーターグループ

	// ハンドラー登録
	r.GET("/users", userHandler.GetUsers)

	// Ginアプリケーションポート
	port := ":8080"

	// Gin起動
	if err := r.Run(port); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}

}
