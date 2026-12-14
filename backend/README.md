# Laravel Go backend

[設計判断と移行手順](../docs/adr/laravel-go-backend.md)に、HTTP・認証・Finance・DBとgRPCの責務、セッション切り替え、ロールバックをまとめている。

## プロジェクト構成

[laravel/go v0.3.0](https://github.com/laravel/go/tree/v0.3.0) のアプリケーションテンプレートを使用する。モジュール名は `app`。公式の [Directory Structure](https://laravel.com/go/docs/main/structure) に沿って、[main.go](main.go) から [bootstrap/app.go](bootstrap/app.go) の登録内容を読み込む。React画面は [frontend/](../frontend) で開発し、APIはJSONを返す。

| 変更するもの | 主な場所 |
| --- | --- |
| URL・認証の適用範囲 | [routes/web.go](routes/web.go)、[routes/api.go](routes/api.go) |
| HTTP入出力と共通エラー | [handlers/](handlers)、[bootstrap/middleware.go](bootstrap/middleware.go) |
| ユーザー情報と認証プロバイダー | [models/](models) |
| 依存の初期化とリクエストからの取得 | [services/services.go](services/services.go) |
| Financeの所有者制約、集計、検索、SQL | [finance/](finance) |
| マイグレーション、ユーザーファクトリー、検証データ | [database/](database) |
| CLI、HTTPとgRPCの同時起動 | [commands/](commands)、[grpclab/](grpclab) |
| Laravelのアプリ全体を通すテスト | [tests/tests.go](tests/tests.go)、[tests/feature/](tests/feature) |

## 起動

リポジトリルートで[初回設定](../README.md)を行う。ローカルは開発用イメージを使い、Goソースを変更したら再ビルドする。依存を更新した場合は `go.mod` と `go.sum` を一緒に更新する。

```bash
docker compose up -d --build --wait
curl -fsS http://localhost:30102/healthz
```

起動中のコンテナでは、ビルド済みの実行ファイルをそのままLaravelのCLIとして使う。

```bash
docker compose exec backend devlab-board-api route:list
docker compose exec backend devlab-board-api migrate:status
docker compose exec backend devlab-board-api grpc:hello --name=Taro
```

ホストで直接実行する場合はGo 1.27.5を使う。`backend/` で `go run . route:list` を実行すると、DBの起動前でもルートを確認できる。ホストからサーバーを起動する場合は `.env.example` を `.env` にコピーし、`DATABASE_URL` にホストから到達できるPostgreSQLのURLを指定する。Compose用のルート `.env` とは別のファイルである。同じDBを使う場合は同じ `APP_KEY` を設定する。新規の独立した環境のみ `go run . key:generate` で鍵を作る。

| コマンド | 動作 |
| --- | --- |
| `go run . board:serve` | Composeの既定。移行とチェックサム検証を行い、HTTPとgRPCを同時起動する |
| `go run . migrate` | 未適用のマイグレーションを実行する |
| `go run .` または `go run . serve` | 標準のHTTPサーバーのみを起動する。先に `migrate` を実行する |
| `go run . list` | CLIコマンドを一覧表示する |

| 設定 | 用途 |
| --- | --- |
| `APP_KEY` | 32バイトのランダム鍵をbase64で符号化して `base64:` を付ける。必須 |
| `DATABASE_URL` | PostgreSQL接続URL。必須。ComposeではローカルDBの設定から組み立てる |
| `APP_ENV` | Composeではlocal。ローカル以外では環境名を必ず明示する |
| `APP_URL` / `FRONTEND_ORIGIN` | APIとSPAのorigin。パスや末尾スラッシュを含めない |
| `SESSION_COOKIE_SECURE` | 開発環境以外はtrueかつHTTPSが必要 |
| `SESSION_STORE` | 既定はpostgres。redisを選ぶ場合は別途Redisを用意する |
| `REDIS_URL` | Redis接続URL。未設定時は従来の `REDIS_ADDR`、`REDIS_PASSWORD`、`REDIS_DB` を利用 |
| `SERVER_HOST` | ホスト直接起動時は127.0.0.1。Docker内は0.0.0.0で待ち受け、Composeでホストのループバックに限定する |
| `SERVER_PORT` / `PORT` / `GRPC_PORT` | HTTPはSERVER_PORTを優先し、未設定ならPORT。コンテナ内の既定はHTTP 8080、gRPC 50051 |

## 検証

```bash
# backend/ で実行
go test ./...
go vet ./...
go test -race ./...
go mod verify
# テスト用PostgreSQLのDATABASE_URLを指定した環境
RUN_DB_TESTS=1 go test -count=1 ./...
```

通常のHTTPテストはインメモリSQLiteでLaravelのモデルとミドルウェアを通す。DBテストは専用のPostgreSQLを使う。マイグレーションと合成データの作成を伴うため、本番DBは指定しない。`TEST_REDIS_URL` も指定すると `TestPostgresJourney` のセッション保存先をテスト用Redisに変更できる。リリースイメージは `docker build --target runtime .` で作成し、Goや開発ツールを含めずUID 65532で起動する。

## gRPC

`board:serve` で起動したコンテナは、HTTPの8080番とgRPCの50051番を同時に待ち受ける。
ローカルのDocker Composeでは、gRPCを`127.0.0.1:30104`へ公開する。

Docker環境へ固定バージョンの`grpcurl`を導入しているため、次の順番で確認できる。

```bash
# Reflectionを使って、公開されているサービスを一覧表示する。
docker compose exec backend \
  grpcurl -plaintext 127.0.0.1:50051 list

# GreetingServiceのRPC定義を表示する。
docker compose exec backend \
  grpcurl -plaintext 127.0.0.1:50051 \
  describe grpclab.v1.GreetingService

# Hello RPCへJSON形式のリクエストを送る。
docker compose exec backend \
  grpcurl -plaintext \
  -d '{"name":"Taro"}' \
  127.0.0.1:50051 \
  grpclab.v1.GreetingService/Hello
```

`-plaintext`は、ローカル学習環境でTLSを使わず接続する指定である。本番環境では使用しない。

Goで実装した学習用クライアントからも、同じRPCを確認できる。`backend/`で次を実行する。

```bash
go run . grpc:hello \
  --target 127.0.0.1:30104 \
  --name Taro \
  --timeout 3s
```

このクライアントはローカルのplaintext接続専用であり、本番向けのTLS設定は含まない。

## エンドポイント

- `GET /`: バックエンドの起動確認
- `GET /healthz` はComposeと既存の監視用のJSON、`GET /up` はLaravel標準の生存確認
- `GET /api/auth/csrf`: 書き込み用のCSRFトークンを取得する
- `POST /api/auth/register`: email / password で登録し、session を作成する
- `POST /api/auth/login`: email / password でログインし、session を作成する
- `POST /api/auth/logout`: session を破棄する
- `GET /api/auth/me`: ログイン中ユーザを返す
- `GET /api/dashboard`: session 認証済み API の疎通確認
- `GET /api/user-agent`: request の User-Agent を返す
- `GET /api/finance/summary`: 現在ユーザーの通貨別残高と最近の取引を返す
- `GET /api/finance/accounts`: 現在ユーザーの口座一覧を返す
- `GET /api/finance/accounts/{accountId}`: 現在ユーザーの口座詳細と最近の取引5件を返す
- `GET /api/finance/transactions`: 現在ユーザーの取引をfilter・sort対応のcursor paginationで返す
- `GET /api/finance/categories`: 取引filter用のカテゴリーmasterを表示順で返す
- `GET /api/finance/spending-summary`: 必須のUTC期間について確定支出を通貨・カテゴリー別に集計する

取引一覧は、単一値の`account_id`、`date_from`、`date_to`、`category`、`direction`、`status`、`sort`、`cursor`、`limit`を受け付ける。日付はUTC暦日の`YYYY-MM-DD`、`sort`は`newest`または`oldest`とし、filter・sortを変更するときはcursorを破棄して先頭ページから取得する。

支出集計は単一値の`date_from`と`date_to`を必須とし、最大366日間の`posted`かつ`debit`の取引だけを集計する。日付境界は取引一覧と同じUTC暦日を使い、異なる通貨は合算しない。

`/api/auth/csrf`、`/api/auth/register`、`/api/auth/login` 以外の `/api/` endpoint は session 認証を必要とする。

## Database migration

既存の [SQL 0001〜0005](database/migrations/sql) は変更しない。Laravelの [migrations.All](database/migrations/migrations.go) に登録してあり、旧 `schema_migrations` のファイル名とSHA-256を照合して適用済み履歴を引き継ぐ。以降はLaravelの `migrations` テーブルで適用状況を管理する。

新規の変更は `go run . make:migration create_example_table` のように生成し、追加されたGoファイルと登録を合わせてレビューする。Financeテーブルは `finance_` から始める。開発中も既存DBへ `migrate:fresh` を実行すると全テーブルを失うため、再構築には破棄可能な専用DBを使う。

DB定義は [`../docs/db-design.dbml`](../docs/db-design.dbml)、Finance API契約は [`../docs/api/finance-summary.md`](../docs/api/finance-summary.md)、[`../docs/api/finance-accounts.md`](../docs/api/finance-accounts.md)、[`../docs/api/finance-transactions.md`](../docs/api/finance-transactions.md)、[`../docs/api/finance-spending-summary.md`](../docs/api/finance-spending-summary.md) を参照する。
決定的synthetic fixtureの投入・削除と2ユーザー共通smokeは [`../docs/runbooks/finance-mvp-local-verification.md`](../docs/runbooks/finance-mvp-local-verification.md) を参照する。

## 認証とセッション

SPAは各POSTの直前にCSRFトークンを取得し、同じCookieと `X-CSRF-TOKEN` を送る。セッション管理にはLaravel Goを使用する。詳細は[認証APIの契約](../docs/implements/login-auth-foundation.md)を参照する。
