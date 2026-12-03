
# build stage
FROM golang:1.27.4-alpine3.24 AS builder

# Goアプリケーションのワーキングディレクトリ作成
WORKDIR /app

# 依存パッケージのインストール
COPY go.mod go.sum ./
RUN go mod download

# ソースコードのコピー・ビルド
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# runner stage
FROM alpine:20261128 AS runner

# Goアプリケーションのワーキングディレクトリ作成
WORKDIR /app

# 必要なランタイム依存関係をインストール（ルート証明書一式）
RUN apk add --no-cache ca-certificates

# bashのインストール
RUN apk add --no-cache bash

# 実行ユーザー作成(パスワード設定しない・システムユーザー扱い)
RUN addgroup -S app && adduser -D -S app -G app

# ビルドステージでビルドしたバイナリをコピー
COPY --from=builder --chown=app:app /app/main .

# 実行ユーザーを切り替え
USER app

# 公開ポートの定義 
EXPOSE 8080

# バイナリを実行
CMD ["./main"]