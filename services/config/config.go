package config

import (
	"fmt"
	"log"
	"os"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
)

// 環境を示す型（local, development, staging, production）
type Environment string

// ローカル環境を示す定数
const EnvironmentLocal Environment = "local"

func (e Environment) IsLocal() bool {
	return e == EnvironmentLocal
}

// Package config は、環境変数(および .env.{APP_ENV} ファイル)から、
// DB接続設定を読み込むためのパッケージです。
//
// 使い方:
//
//	cfg, err := config.NewConfig()
//	if err != nil {
//	    log.Fatal(err) // 必須の環境変数が未設定の場合、エラーが返る
//	}
//
// APP_ENV で読み込む .env ファイルを切り替えられます(未設定時は "development")。
// DB_HOST・DB_USER・DB_PASSWORD・DB_NAME・DB_SSL_MODE・DB_PORT  は必須です。
type Config struct {
	DBHost     string `validate:"required"`
	DBPort     string `validate:"required"`
	DBUser     string `validate:"required"`
	DBPassword string `validate:"required"`
	DBName     string `validate:"required"`
	SSLMode    string `validate:"required"`
}

// 設定情報を保管
func NewConfig() (Config, error) {
	if err := DotEnvLoad(); err != nil {
		if os.IsNotExist(err) {
			fmt.Println(".envファイルが見つかりません。既存の環境変数を参照します。")
		} else {
			log.Fatal(".envファイルの読み込みに失敗しました。")
		}
	}

	cfg := Config{
		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
		SSLMode:    os.Getenv("DB_SSL_MODE"),
	}

	// ゼロ値が含まれていないか確認
	v := validator.New()
	if err := v.Struct(cfg); err != nil {
		return Config{}, fmt.Errorf("設定が不正です: %w", err)
	}

	return cfg, nil
}

// .envを環境変数に読み出す
func DotEnvLoad() error {
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = string(EnvironmentLocal)
	}

	return godotenv.Load(fmt.Sprintf(`../.env.%s`, env))
}
