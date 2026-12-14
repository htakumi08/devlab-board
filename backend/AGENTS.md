# devlab-board backend

このディレクトリは、`devlab-board` の Go バックエンド実装を扱う。

## 作業前の確認順

1. `../AGENTS.md`
2. `../codex-workflow/README.md`
3. `../codex-workflow/AGENTS.md`
4. `README.md`

必要に応じて次も参照する。

- `../docs/app-service.md`
- `../docs/db-design.md`
- `../docs/db-design.dbml`
- `../infra/README.md`
- `../infra/AGENTS.md`
- `../codex-workflow/rules/backend-go.md`
- `../codex-workflow/rules/testing.md`
- `../codex-workflow/playbooks/feature.md`
- `../codex-workflow/playbooks/verify.md`

## このディレクトリの既定方針

- Laravel Go の標準アプリ構成を基準にする。モジュール名は `app`。起動と登録の入口は `main.go` と `bootstrap/app.go`。
- URLと認証範囲は `routes/`、HTTP入出力は `handlers/`、認証モデルは `models/` に置く。
- `services.New` で依存を初期化し、リクエストから `services.From(r)` で取り出す。Financeの業務ロジックとSQLは `finance/` に置く。
- CLIは `commands/` に登録する。Docker用の `board:serve` と標準の `serve` の違いは README に従う。
- 履歴のあるSQLを編集しない。新しいDB変更は `go run . make:migration` で追加する。
- HTTP契約の回帰テストは `tests/feature/` に置く。ローカルPostgreSQLのテスト手順とシステム境界は `README.md` と `../docs/adr/laravel-go-backend.md` を参照する。

## 現在の学習対象

- Go による HTTP API の基本実装
- ダッシュボード機能ごとの小さな API 設計
- PostgreSQL を使った機能単位のデータ管理
- EC2 / Serverless / ECS Fargate へ載せ替えやすい境界設計
- ALB ヘルスチェックと readiness の扱い

## ガードレール

- ORM を先に増やすより、まずは DB 契約を理解できる実装を優先する
- 認証済みユーザーの内部IDで所有権を絞り込む。セッション、CSRF、レート制限を保つ
- 実験機能は小さく閉じ、共通基盤を過剰に先回りしない
- 運用やデプロイに影響する変更では `codex-workflow/rules/aws-delivery.md` と `infra` 側も確認する
- コミットする `AGENTS.md`、README、docs では、参照パスに絶対パスを使わず相対パスを使う
