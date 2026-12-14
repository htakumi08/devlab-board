// Package tests boots the Laravel application with isolated, fast HTTP fixtures.
package tests

import (
	"testing"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

// New uses the same routes and middleware as production. PostgreSQL-specific
// migrations, queries and session persistence run in the opt-in database suite.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	opts := bootstrap.OptionsFor(bootstrap.Config{
		AppEnv: "test", AppKey: crypt.GenerateKey(crypt.AES256CBC),
		FrontendOrigin: "http://localhost:30101", SessionStore: "postgres",
		DatabaseURL: "sqlite::memory:",
	})
	opts.Drivers = []db.Driver{sqlite.Driver}
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV": "testing", "BCRYPT_ROUNDS": "4", "CACHE_STORE": "memory",
			"QUEUE_CONNECTION": "sync", "SESSION_DRIVER": "memory",
			"OTEL_SDK_DISABLED": "true", "WORKFLOW_STORE": "memory",
		}),
	}, with...)
	client := laraveltest.New(t, opts, with...)
	pool := db.From(client.Context()).Pool()
	pool.SetMaxOpenConns(1)
	_, err := pool.Exec("CREATE TABLE users (id INTEGER PRIMARY KEY, public_id TEXT UNIQUE NOT NULL,email TEXT UNIQUE NOT NULL, password_hash TEXT NOT NULL, name TEXT NOT NULL, role TEXT NOT NULL, created_at TIMESTAMP, updated_at TIMESTAMP)")
	if err != nil {
		t.Fatal(err)
	}
	return client
}
