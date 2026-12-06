package config

import (
	"fmt"
	"os"

	"github.com/go-playground/validator/v10"
)

// 環境を示す型（local, development, staging, production）
type Environment string

// ローカル環境を示す定数
const EnvironmentLocal Environment = "local"

func (e Environment) IsLocal() bool {
	return e == EnvironmentLocal
}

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

