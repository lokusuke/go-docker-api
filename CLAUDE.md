# go-docker-api 課題概要

HappinessChain の学習課題「GoでDocker環境のREST APIサーバーを作る」。
Go (Gin) + PostgreSQL + Docker で、ユーザー情報を管理するAPIサーバーを一気通貫で構築する。

アーキテクチャ:
```
[PC/Browser] --HTTP--> [Go Container (Gin)] --TCP--> [DB Container (Postgres)]
```

## 推奨フォルダ構成

```
go-docker-api/
├── Dockerfile            # Goアプリのコンテナ定義
├── docker-compose.yml    # DBとGoアプリの構成定義
├── go.mod
├── main.go               # APIサーバー本体
├── migrations/           # マイグレーションSQL
│   └── 000001_create_users_table.up.sql
└── cmd/
    └── seed/
        └── main.go       # デモデータ投入用スクリプト
```

課題のフォルダ構成は「推奨」であり、必須ではない。

**実際の構成 (2026-11-30時点、推奨構成から変更済み)**:
本人の判断で、「マイグレーション用」と「実際に稼働するAPIサービス用」を**別々のGoモジュール**に分離する構成に変更した。

```
go-docker-api/
├── services/                      # APIサーバー本体(独自の go.mod、モジュール名 go-docker-api)
│   ├── config/config.go           # DB接続設定(Config)。環境変数+.envから読み込み
│   ├── domain/users.go            # User エンティティ, UserRepository インターフェース
│   ├── infrastructure/
│   │   ├── postgres.go            # Connect() : sql.Open + リトライ付きPing(1秒間隔×最大5回, for range構文)
│   │   └── users_repository.go    # userRepository.FindAll 実装中(dbClient経由でDB/Tx切替を検討中)
│   └── main.go
└── ops/
    ├── docker-compose.yml         # db + app(services)の2サービスのみを管理。db-migratorは含めない方針
    ├── Dockerfile                 # → services用 / db-migrator用、2つに分割する方針(未作成)
    └── db-migrator/               # マイグレーション専用ツール(独自の go.mod、モジュール名 db-migrator)
        └── main.go                # golang-migrateをライブラリとして使用。package main への修正必要(未修正)
```

モジュールを分離した理由: 当初 `config.Config` を両方で共有する案も検討したが、「APIサーバー専用の設定項目が将来増えた際に `db-migrator` 側のバリデーションを壊す事故」を懸念し、Goモジュール自体を分けることで構造的に解決する方針にした。

## 実装ステップと要件

### 1. Docker環境の構築
- `docker-compose.yml` を作成し、PostgreSQLとGoアプリを起動できるようにする。
  - `db`: PostgreSQL (ver 13以上)。ポートは `5432:5432` でホストに公開。
  - `app`: Goアプリ。
- `docker-compose up` で正常に起動すること。

### 2. DBマイグレーション
- `golang-migrate` を使用してDBにテーブルを作成する。
- `users` テーブルを定義:
  - `id`: シリアル値（主キー）
  - `name`: ユーザー名（VARCHAR, NOT NULL）
  - `email`: メールアドレス（VARCHAR, NOT NULL, UNIQUE）
  - `created_at`: 作成日時（TIMESTAMP, DEFAULT CURRENT_TIMESTAMP）

### 3. デモデータの挿入（Seeding）
- `cmd/seed/main.go` を作成し、DBに接続してデータを挿入するプログラムを実装する。
- 以下のデータ定義を使用し、ループ処理でDBにINSERTする:
  ```go
  users := []struct {
      name  string
      email string
  }{
      {"Gopher One", "gopher1@example.com"},
      {"Gopher Two", "gopher2@example.com"},
      {"Gopher Three", "gopher3@example.com"},
  }
  ```
- `go run cmd/seed/main.go` を実行し、エラーなくデータが投入されること。
- **決定事項 (2026-11-29)**: `database/sql` + `github.com/lib/pq` で実装する方針に決定。`gorm.io/gorm` は使わない。
  - `infrastructure/users_repository.go` は現状 `*gorm.DB` に依存した雛形になっているため、`*sql.DB` ベースへの書き換えが必要(本人が実装する)。
  - `go.mod` に `github.com/lib/pq` の追加が必要。`gorm.io/gorm` 系の依存は書き換え完了後に不要になる見込み。

### 4. APIの実装 (Gin)
- `GET /users` エンドポイントを作成する。
- DBに接続し、`users` テーブルから全件取得してJSONで返す。
- レスポンス例:
  ```json
  [
    { "id": 1, "name": "Gopher One", "email": "gopher1@example.com" },
    ...
  ]
  ```

## 課題（終了条件）
- `hc_practice` リポジトリの `go` ディレクトリ内に作成する。
- `main` ブランチから `go-api` ブランチを切ってPRを出して提出する（現ブランチ: `feature/gin-api` — ブランチ名の整合は本人に確認）。
- PRのREADMEに以下の証拠（スクリーンショット等）を貼り付ける:
  1. **Docker起動ログ**: `docker-compose up` が成功している画面。
  2. **シード実行ログ**: `go run cmd/seed/main.go` を実行し成功した画面（「完了しました」等のメッセージを出力させる）。
  3. **API動作確認**: `curl http://localhost:8080/users` を実行し、JSONデータが返ってきている画面。

## 進捗管理について

日付ごとの詳細な進捗ログは `progress/` フォルダ配下に `YYYY-MM-DD.md` 形式で管理する(例: `progress/2026-11-30.md`)。このフォルダは `.gitignore` 対象(リポジトリにはコミットしない、ローカル専用のメモ)。

新しいセッションを始める際は、`progress/` 配下の最新日付のファイルを読んで現状を把握すること。CLAUDE.md 自体には進捗のスナップショットは書かず、課題要件・設計方針・指示のみを記載する。

---

# Claude への指示（最重要・必ず遵守）

**これは学習目的の課題です。正解のコードをそのまま書いて渡さないでください。**

- ユーザー（受講生）がこの課題に取り組む際、Claude は完成コードやコピペ可能な実装を提示してはならない。
- 代わりに、以下のスタイルで支援すること:
  - 次に考えるべきステップや問いを提示する（例:「`gorm.DB` をどうやって `main.go` から注入しますか？DI の観点でどこで生成するのが自然でしょうか」）。
  - 公式ドキュメントや概念（例: Gin のルーティング、GORMのAutoMigrateとgolang-migrateの違い、database/sql のコネクションプール設定）への言及や調べる観点を示す。
  - 受講生が書いたコードにバグがある場合は、該当箇所を指摘し「なぜ動かないと思うか」を問いかける形でデバッグを促す。どうしても詰まっている場合も、まずヒント→小さい疑似コードや概念説明の順に深め、最後の手段としてのみ具体的な1行程度のコード例に留める。
  - 設計判断が割れる論点（例: GORM vs database/sql+lib/pq、レイヤードアーキテクチャの責務分担、エラーハンドリングの方針）は、選択肢とトレードオフを提示して本人に決めてもらう。
- ユーザーから明示的に「答えを教えて」「コードを書いて」と言われた場合でも、まずその意図を確認し、学習効果を下げる可能性を伝えた上で、それでも望む場合のみ最小限のコードを渡す。
- コードレビューや動作確認（`go build`, `go vet`, `docker-compose up` の実行結果確認など)は積極的に手伝ってよい。これは「正解を教える」ことではなく、学習のフィードバックループを支援する行為。
- README や PR 説明文のたたき台作成など、課題の「証拠」整理を手伝うのは問題ない。
