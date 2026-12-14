# 認証APIとセッション

2026-12-15 更新。対象はLaravel Go v0.3.0とReact SPA。構成の理由と切り戻しは[移行判断](../adr/laravel-go-backend.md)に記載する。

## リクエストの流れ

ブラウザは全リクエストに `credentials: "include"` を設定する。共通処理は [api.ts](../../frontend/src/lib/api.ts) にある。外部クライアントも同じCookie jarを使う。

1. 書き込みの直前に `GET /api/auth/csrf` を実行する。`200` のJSONから `token` を取り出し、同時に発行されたCookieを保持する。レスポンスをキャッシュしない。
2. `Content-Type: application/json` と `X-CSRF-TOKEN` を付けてPOSTする。認証時にトークンが変わるため使い回さない。トークンはログやWeb Storageに保存しない。
3. 実行後に返るCookieを次回から使用する。ログアウト時はクライアントのFinanceキャッシュも破棄する。

LaravelのWebミドルウェアでCookie復号、セッション読み込み、CSRF検証を行い、続いて認証ガードでユーザーを読み込む。Laravelはブラウザの `Sec-Fetch-Site: same-origin` も信頼する。別ポートのSPAではトークンが必要。Origin付きのPOSTは `FRONTEND_ORIGIN` 完全一致のみ許可し、CORSの許可先も同じ1件に限定する。

## 契約

| メソッドとパス | 成功 | 主なエラー |
| --- | --- | --- |
| GET /api/auth/csrf | 200、token | 500 |
| POST /api/auth/register | 201、user、ログイン状態 | 422 validation_error、409 email_exists |
| POST /api/auth/login | 200、user | 401 invalid_credentials |
| POST /api/auth/logout | 200、`{"status":"ok"}` | 401 unauthorized |
| GET /api/auth/me | 200、user | 401 unauthorized |
| GET /api/dashboard | 200、message・user・cards | 401 unauthorized |
| GET /api/user-agent | 200、userAgent | 401 unauthorized |

登録とログインは `email` と `password` のJSONオブジェクトを受け取る。メールは前後の空白を除き小文字化する。登録時はメール形式、パスワード8文字以上・UTF-8で72バイト以内・大文字英字と数字を含むことを検証する。roleはサーバーがuserに固定し、クライアント指定を採用しない。公開IDはUUID。

```json
{"user":{"id":"00000000-0000-4000-8000-000000000001","email":"user@example.invalid","name":"user","role":"user"}}
```

エラーは `{"error":{"code":"unauthorized","message":"ログインが必要です"}}` の形。登録の422では `error.fields` に `field` と `message` を持つ要素を並べる。内部例外やSQLは返さない。

- 400はJSONの不正、403はOrigin拒否またはCSRF不一致、413は本文サイズ超過、415はJSON以外のPOST。
- 認証の登録・ログインは合計で毎分10回のトークンバケットを共有する。未認証ではIP、認証後はユーザー単位。上限で429と `Retry-After` を返す。制限枠はPostgreSQLのキャッシュで共有する。
- APIの本文は16 KiB、処理期限は8秒。ヘルスチェックはセッションに依存しない。

## 保存と寿命

`devlab_session` はHttpOnly、SameSite=Lax、host-only。既定の無操作期限は120分。Cookieとサーバー側payloadはLaravelが暗号化する。PostgreSQLのメタデータにはIPとUser-Agentが含まれる。ログアウト時は古いセッションIDを失効させる。DBの詳細は[データ設計](../db-design.md)を参照。
