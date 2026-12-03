# go-docker-api

Go (Gin) + PostgreSQL + Docker で構築する、ユーザー情報管理APIサーバー。

> **前提**: このアプリケーションはコンテナ環境(Docker Compose)での起動を前提としています。ローカルのOS上で直接 `go run` することも可能ですが、以下の手順は Docker Compose を使った起動方法を説明します。

## アーキテクチャ

```mermaid
flowchart LR
    Client["PC / Browser"]

    subgraph Docker["Docker Compose ネットワーク"]
        App["app コンテナ<br/>(Gin API Server)<br/>:8080"]
        DB["db コンテナ<br/>(PostgreSQL)<br/>:5432"]
        App -- "TCP (db:5432)" --> DB
    end

    Client -- "HTTP (localhost:8080)" --> App
```

- ホスト側に公開するポート: `app` は `8080`、`db` は `5433`(ホスト側のみ。ローカルの5432利用状況を避けるため意図的に変更)。
- コンテナ間の通信は、Docker Composeが作成する内部ネットワーク経由で行われ、`app` から `db` へは `db:5432` で到達する。

## 起動手順

1. リポジトリの `services/` ディレクトリに移動する。

   ```sh
   cd services
   ```

2. `.env.local` が存在することを確認する(DB接続情報などを保持)。

3. Docker Composeでビルド・起動する。

   ```sh
   docker compose --env-file .env.local up --build
   ```

   - `--env-file .env.local` は必須です(`db` サービスの `POSTGRES_USER` などの変数展開に必要なため)。`services/` ディレクトリ直下で実行してください。
   - 2回目以降、Dockerfile やソースコードに変更が無ければ `--build` は省略可能です。

4. 起動が完了したら、別のターミナルから動作確認する。

   ```sh
   curl http://localhost:8080/users
   ```

5. 停止する場合。

   ```sh
   docker compose --env-file .env.local down
   ```
