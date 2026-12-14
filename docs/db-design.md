# DB Design

## 1. 目的

この文書は、`devlab-board` で PostgreSQL を使う機能を追加するときの DB 設計メモである。

既存のユーザーとFinanceデータを維持し、Laravel Goのマイグレーションでスキーマを更新する。

対応する DBML は [db-design.dbml](./db-design.dbml) に置く。

## 2. 初期方針

- DB は PostgreSQL を前提にする
- 実環境では RDS for PostgreSQL を候補にする
- 最初から広いスキーマを作らない
- 1 実験機能 / 1 use case 単位でテーブルを追加する
- ユーザー・口座・取引のAPI公開IDには `public_id` を使う
- Finance Dashboard専用テーブルは `finance_` プレフィックスへ統一する
- DBMLを論理・物理テーブル設計の正とし、migrationと同じ変更単位で更新する

## 3. 設計対象テーブル

DB 方針は PostgreSQL に統一する。ローカル開発では Docker Compose の PostgreSQL 18 系 service を使い、実環境では RDS for PostgreSQL を候補にする。

実装済み共有テーブル:

- `users`
- `laravel_sessions`、`laravel_cache`、`laravel_cache_locks`
- `sessions`（旧SCS互換用）
- `migrations`、`schema_migrations`

実装済みFinance Dashboard専用テーブル:

- `finance_accounts`
- `finance_transactions`
- `finance_transaction_categories`

DBML上の将来候補（migration未実装）:

- `experiments`
- `experiment_notes`

### 3.1 認証とセッション

- `users` の内部IDで本人のデータを取得する。bcryptハッシュは従来の `password_hash` に保存し、Laravelがログイン成功時に必要に応じて再ハッシュする。
- `laravel_sessions` はLaravelのdatabaseドライバーが使う。payloadは暗号化し、メタデータとして内部ユーザーID、IP、User-Agent、最終アクセス時刻を保存する。Redisを選ぶ場合もユーザーとFinanceはPostgreSQLに残る。
- `laravel_cache` と `laravel_cache_locks` は認証レート制限を共有するDBキャッシュ用。
- `sessions` は旧SCS版の切り戻し用に保持する。Laravelからの参照、更新、期限切れ削除は行わない。移行後の初回アクセスで再ログインが必要になる。

### 3.2 Finance残高概要

- `finance_accounts` は共有 `users` を所有者として参照し、Finance専用の口座表示情報と残高snapshotを保持する
- `finance_transactions` は `user_id` と `account_id` の複合外部キーにより、取引所有者と口座所有者の不一致をDBでも拒否する
- `finance_transaction_categories` はFinance内の表示用カテゴリーmasterとする
- 金額はすべてminor unitの `bigint` とし、浮動小数点型を使わない
- Finance APIでは `bigint` と `SUM(bigint)` の精度をJavaScript境界まで維持するため、minor unitを10進文字列として返す
- 通貨はISO 4217の大文字3文字を保存する
- 口座番号は完全値を保持せず、画面表示用の末尾最大4文字だけを `mask` に保存する
- API公開IDにはUUIDの `public_id` を使い、内部bigint IDを公開しない
- summary集計は有効口座を通貨別に集計し、異なる通貨を単純加算しない

### 3.3 Migration

- [database/migrations/migrations.go](../backend/database/migrations/migrations.go) の `All` をLaravelのCLIと `board:serve` で共有する。適用済みの名前とバッチ番号は `migrations` に保存する。
- [旧SQL](../backend/database/migrations/sql) の0001〜0005は変更しない。初回は旧 `schema_migrations` のファイル名とSHA-256を照合し、既存DDLを再実行せずLaravelの履歴に登録する。新規DBでは同じSQLを適用し、両方の履歴を記録する。
- `board:serve` は移行前後に旧履歴を検証し、チェックサム変更や取り込み済み履歴の欠落を検出した場合は起動を中止する。新規変更は `go run . make:migration` で生成するGoマイグレーションに追加する。
- 現段階ではローカル学習環境との互換性のため `board:serve` 起動時に適用するが、AWS環境ではapplication起動とmigration jobを分離する
- 適用済みmigrationの内容は変更せず、schema変更は新しいversionを追加する

## 4. Index方針

- `finance_accounts(user_id, status)` は所有者別の有効口座集計に使う
- `finance_transactions(user_id, COALESCE(posted_at, authorized_at) DESC, id DESC)` は、確定日時を優先するSummaryと取引履歴のfilter・cursor paginationに使う。`oldest` は同じB-treeを逆向きに走査する
- `finance_transactions(account_id, COALESCE(posted_at, authorized_at) DESC, id DESC)` は、口座詳細の直近取引取得に使う
- Slice 3Bの口座・UTC期間filterとnewest / oldestは、代表queryの `EXPLAIN` で既存indexを利用でき、追加Sortが不要なことを確認済みである
- index追加は実queryと `EXPLAIN` を確認し、未使用の先回りを避ける

## 5. 保留事項

- ファイルアップロード
- 非同期ジョブ
- 検索
- account / transactionの保持・削除
- provider connectionと同期
- 複数通貨の換算
- ユーザー別セッション管理
- ログイン履歴と監査ログ
- remember me
- 旧セッション表の廃止時期とメタデータの保持期間

これらは必要になった時点で、アプリ設計と AWS 構成への影響を見ながら追加する。

## 6. 更新履歴

| 日付 | 内容 |
| --- | --- |
| 2026-08-11 | 認証・sessionの初期設計を記載 |
| 2026-08-11 | Finance残高概要の3テーブル、命名規則、versioned migration方針を追加 |
| 2026-08-11 | Finance金額API契約とSummary query用expression indexを更新 |
| 2026-08-11 | Finance口座詳細の取引順とaccount別expression indexを追加 |
| 2026-08-11 | user別取引indexをSlice 3Aのcursor paginationで再利用する方針を追記 |
| 2026-08-11 | Slice 3B filter・両sortのquery plan確認とsynthetic fixture運用を反映 |
| 2026-12-15 | Laravel Goのセッション・DBキャッシュを0005で追加し、標準Migratorに既存履歴を統合 |
