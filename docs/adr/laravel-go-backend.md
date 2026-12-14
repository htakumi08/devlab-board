# Laravel Goへのバックエンド移行

2026-12-15 採用。対象はローカルの開発環境。HTTPは [Laravel Go v0.3.0](https://github.com/laravel/go-framework/tree/v0.3.0)、ビルドはGo 1.27.5に固定する。1.0未満のため、更新時はタグ付属のドキュメントと実装を基準にし、Cookie、エラー形式、認証、SQLの回帰テストを実行する。

## 公式テンプレートの採用範囲

[laravel/go v0.3.0](https://github.com/laravel/go/tree/v0.3.0)（`f04156e0`）を基に、モジュール名 `app` と [main.go](../../backend/main.go) の `laravel.Run(bootstrap.Options())` を採用した。標準のCLI、テストクライアント、マイグレーション、サービス登録を利用する。新しい機能を追加する人は[公式のディレクトリ構成](https://laravel.com/go/docs/main/structure)に従える。

既存のReact SPAは独立して配信するため、デモ用Inertia画面、二つ目のNode環境、サンプルデータやサンプルイベントは含めない。ファイル配信とブロードキャストのルートも公開しない。ユーザー向けJSONとgRPCの通信仕様を保つ。

## 責務とデータの流れ

```mermaid
flowchart LR
  UI[React SPA] -->|Cookie と JSON| API[Laravel Go]
  API -->|Bare| Health[起動状態]
  API -->|API + Web middleware| Session[暗号化Cookie・session・CSRF]
  Session --> Auth[handlers/authentication・models]
  Auth -->|認証済みの内部ID| Handler[handlers/finance]
  Handler --> Services[services.From]
  Services --> Finance[finance / 読み取り処理]
  Auth --> DB[(PostgreSQL)]
  Finance --> DB
  Session -->|既定| DB
  Session -. 選択時 .-> Redis[(Redis)]
  Client[gRPC client] --> Lab[grpclab]
```

- [bootstrap](../../backend/bootstrap/app.go) で安全な設定とミドルウェア、認証プロバイダー、依存を登録する。ルート一覧の取得やコード生成ではDB接続を要求しない。サーバー起動時は鍵、DB、許可するorigin、Cookieの設定を検証する。
- [routes](../../backend/routes) はルートと認証範囲を定義する。ブラウザからCookieを送るため、`/api` にも暗号化Cookie、セッション、CSRFのWebミドルウェアを適用する。既存の `/healthz` と標準の `/up` はセッションを開かない。
- [handlers](../../backend/handlers) はHTTPリクエストの検証とJSONへの変換を担う。[models](../../backend/models) で既存の `users.password_hash` と公開UUIDに対応する。永続ログインは提供しない。
- [services](../../backend/services/services.go) はLaravelが管理するDB接続プールからFinanceの読み取りサービスを組み立てる。[finance](../../backend/finance) はHTTPに依存せず、所有者制約、通貨別の正確な集計、カーソル順を担う。金額は通貨別の最小単位で、JSONでは10進文字列にする。
- [database/migrations](../../backend/database/migrations) はLaravelのMigratorと従来のSQLを接続する。旧履歴を検証してからLaravelの履歴に取り込み、同じDDLを繰り返さない。Financeの検証データは [db:seed finance](../../backend/database/seeders/finance.go) から明示したユーザーだけに投入する。
- [board:serve](../../backend/commands/serve.go) はCompose用のLaravelコマンド。Laravelがシグナルを処理し、HTTPと[gRPC](../../backend/grpclab)を並行して10秒以内に停止した後、DB・Redisを閉じる。Composeは15秒待機する。開発環境以外では平文gRPCをループバックに限定し、reflectionを無効にする。標準の `serve` はHTTPだけを起動する。
- [tests/feature](../../backend/tests/feature) はアプリと同じ設定関数を通す。SQLiteでHTTPの契約を、専用PostgreSQLで旧データからの移行と認証・所有者分離を検証する。

## 運用と移行

1. DBをバックアップし、既存の `schema_migrations` とSQLのチェックサムを照合する。APIとReactを同時更新できるようにする。旧版では更新前のCSRFトークン取得ができない。
2. 環境固有の `APP_KEY` を生成し、同じ環境の全APIインスタンスに同じ値を渡す。鍵と接続URLは実行時に注入する。鍵の入れ替えで以前のCookieと暗号化セッションが読めなくなる。
3. `board:serve` の起動時に未適用のSQLだけを実行する。標準の `serve` を使う場合は先に `migrate` を実行する。0001〜0004は従来の認証とFinance用。0005でLaravelセッションとレート制限用の3テーブルを追加する。既存ユーザーのID・口座・取引の書き換えは行わない。SCS形式のセッションは読み込まず、再認証を求める。
4. 起動後はヘルスチェック、既存ユーザーのログイン、別ユーザーの口座取得拒否、ログアウト、gRPCを確認する。
5. 切り戻し時はフロントとAPIの両方を対応する旧イメージに戻す。追加テーブルは残してよい。旧SCSストアに有効なセッションが残っていると旧版で再利用され得るため、切り戻し前に旧セッションの期限と失効方針を確認する。旧版に支出集計等がない場合、その機能は利用できなくなる。

## 配信時の前提

ローカル以外では `APP_URL` と `FRONTEND_ORIGIN` にHTTPSのoriginを設定し、`SESSION_COOKIE_SECURE=true` を必須とする。Cookieはhost-only、SameSite=Lax。SPAとAPIを同一サイトに配置し、リバースプロキシからAPIへ正しいHostを渡す。本番配信前にDBのDDL権限と実行権限の分離、実クライアントIPを扱う信頼済みプロキシ、セッションメタデータの保持期限を決める。現実装は転送ヘッダーを信頼しないため、プロキシ経由では複数利用者が同じレート制限枠を共有し得る。

## 参照先

[インストール](https://laravel.com/go/docs/main/installation)・[認証](https://laravel.com/go/docs/main/authentication)・[セッション](https://laravel.com/go/docs/main/session)・[CSRFの固定版仕様](https://github.com/laravel/go-framework/blob/v0.3.0/docs/csrf.md)・[データベース](https://laravel.com/go/docs/main/database)・[認証API契約](../implements/login-auth-foundation.md)
