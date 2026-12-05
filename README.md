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
        Migrator["db-migrator コンテナ<br/>(golang-migrate)<br/>必要な時だけ手動実行"]
        App -- "TCP (db:5432)" --> DB
        Migrator -. "TCP (db:5432)<br/>migrate up/down/status" .-> DB
    end

    Client -- "HTTP (localhost:8080)" --> App
```

- ホスト側に公開するポート: `app` は `8080`、`db` は `5433`(ホスト側のみ。ローカルの5432利用状況を避けるため意図的に変更)。
- コンテナ間の通信は、Docker Composeが作成する内部ネットワーク経由で行われ、`app`/`db-migrator` から `db` へは `db:5432` で到達する。
- `db-migrator` は常駐サービスではなく、**必要な時だけ手動で実行する1回限りのジョブ**。`profiles` 機能により、通常の `docker compose up` では起動しない。

## 起動手順

`docker-compose.yml`、`.env.local`、`Makefile` は**リポジトリ直下**にある。以下のコマンドはすべてリポジトリ直下から実行する(長い `docker compose` コマンドは `Makefile` でラップしている)。

`up`/`migrate` には、それぞれ `--build` 付きのバリエーション(`build-up`/`build-migrate`)が用意されている。対象は以下の通り:

- `services/`(Goソースコード)、`services/Dockerfile`
- `ops/db-migrator/`(Goソースコード)、`ops/db-migrator/Dockerfile`
- `ops/db-migrator/migrations/` 配下のマイグレーションSQLファイル

### ソースコードなどに変更がある時

上記のいずれかに変更があった場合は、`build-up`/`build-migrate` を使う。Dockerイメージを再ビルドしてから実行する。

### ソースコードなどに変更がない時

上記に変更が無い場合は、`up`/`migrate` で十分。既存のビルド済みイメージをそのまま使って実行できる。

1. `.env.local` が存在することを確認する(DB接続情報などを保持)。

2. `db` と `app` を起動する(初回は `build-up`。2回目以降、変更が無ければ `up` でも良い)。

   ```sh
   make build-up
   ```

   - この時点ではまだ `users` テーブルが存在しないため、`/users` へのアクセスはエラーになる。次のマイグレーション手順を実行する必要がある。

3. マイグレーションファイルを新規作成する場合。

   ```sh
   make new FILE_NAME=create_users_table
   ```

   - バージョン番号は**日付(タイムスタンプ)方式**を採用している。
   - 実行すると `ops/db-migrator/migrations/` 配下に、`<タイムスタンプ>_create_users_table.up.sql` と `.down.sql` が空の状態で生成される。
   - `.up.sql` に適用したい変更(`CREATE TABLE` など)、`.down.sql` にその逆操作(`DROP TABLE` など)を書き込む。

4. マイグレーションを実行する(`db` が起動済みであること。SQLファイルを新規作成・編集した時は `build-migrate`、変更が無ければ `migrate` で良い)。

   ```sh
   make build-migrate MIGRATE_MODE=up
   ```

   - `MIGRATE_MODE` は必須。用途に応じて以下を指定する。
     - `up`: 未適用のマイグレーションをすべて適用する。
     - `down`: 直近1件のマイグレーションをロールバックする。
     - `status`: 現在適用済みのバージョンと、dirty状態かどうかを確認する(何も変更しない)。
   - `db-migrator` は `profiles` 設定により、手順2の `up`/`build-up` では起動しない。`migrate`/`build-migrate` で明示的に実行した時だけ動く。

5. デモデータ(Seed)を投入する(任意、`ops/db-migrator/seeds/users.sql` の内容を `db` コンテナに流し込む)。

   ```sh
   make seeds
   ```

   - 既に投入済みのデータ(`email` が重複するもの)はスキップされる(`ON CONFLICT (email) DO NOTHING`)ため、何度実行しても安全。

6. Postgresにログインして、テーブルの中身を直接確認する(任意)。

   ```sh
   make db-login
   ```

   接続後、`psql` のプロンプトで以下のようなコマンドが使える。

   ```
   \dt              -- テーブル一覧を表示
   \d users         -- users テーブルの定義(カラム一覧)を表示
   SELECT * FROM users;  -- 中身を確認
   \q               -- 終了
   ```

7. APIの動作確認する。

   ```sh
   curl -s http://localhost:8080/users | jq .
   ```

   レスポンス例:

   ```json
   {
     "users": [
       { "id": 1, "name": "Gopher One", "email": "gopher1@example.com", "createdAt": "...", "updatedAt": "..." }
     ]
   }
   ```

8. コンテナの状態を確認する。

   ```sh
   make ps
   ```

9. 停止する場合。

   ```sh
   make down
   ```
