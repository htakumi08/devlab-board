# devlab-board

React、Laravel Go、PostgreSQLで実験機能を育て、AWS構成の違いを検証するダッシュボード。認証、User-Agent Lab、Financeの残高・口座・取引履歴、支出集計API、gRPCのGreeting Labを利用できる。

バックエンドは [Laravel Go公式テンプレート](https://github.com/laravel/go/tree/v0.3.0) を基に構成し、[起動設定](backend/bootstrap/app.go) と [APIルート](backend/routes/api.go) を分けている。

## ローカル開発

Docker ComposeとOpenSSLを使う。以下は既存の `.env` と設定済みの鍵を維持する。鍵は環境ごとに生成し、Gitに含めない。

```bash
test -f .env || cp .env.example .env
chmod 600 .env
if ! grep -Eq '^APP_KEY=.+' .env; then
  key=$(openssl rand -base64 32) && printf '\nAPP_KEY=base64:%s\n' "$key" >> .env
  unset key
fi
docker compose up -d --build --wait
docker compose ps
```

[ダッシュボード](http://localhost:30101)を開き、初回は Register でアカウントを作成する。移植前からのユーザーは同じパスワードで再ログインする。データのない口座にサンプルを投入する手順は [Finance検証手順](docs/runbooks/finance-mvp-local-verification.md) にある。

| サービス | 既定の接続先 |
| --- | --- |
| React / Vite | <http://localhost:30101> |
| Laravel Go API | <http://localhost:30102/healthz> |
| PostgreSQL 18 | `127.0.0.1:30103` |
| gRPC | `127.0.0.1:30104` |

開発ポートはホストのループバックだけに公開する。ブラウザでは `FRONTEND_ORIGIN` と同じホスト名を使用する。停止は `docker compose down`。DBの名前付きボリュームを維持する場合、`down -v` やDB削除を含む `build.sh --yes` は使用しない。

## 開発資料

- [バックエンドの起動・テスト・API一覧](backend/README.md)
- [アーキテクチャと移行判断](docs/adr/laravel-go-backend.md)
- [認証APIとセッション](docs/implements/login-auth-foundation.md)
- [フロントエンド](frontend/README.md)
- [DB設計](docs/db-design.md)
- [Gitブランチ戦略](docs/git-branch-strategy.md)
