package feature_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/str"
	"golang.org/x/crypto/bcrypt"

	"app/bootstrap"
	"app/commands/financesmoke"
	"app/database/migrations"
)

// Verify the real pgx model mapping, bcrypt upgrade, shared throttle and session
// store together. A private schema keeps test identities out of the local app.
func TestPostgresJourney(t *testing.T) {
	if os.Getenv("RUN_DB_TESTS") != "1" {
		t.Skip("set RUN_DB_TESTS=1 for PostgreSQL")
	}
	ctx := t.Context()
	dsn := os.Getenv("DATABASE_URL")
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal("invalid test database URL")
	}
	base, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal("open test database")
	}
	defer base.Close()
	schema := "journey_" + strings.ReplaceAll(str.UUID(), "-", "")
	if _, err := base.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer base.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
	query := u.Query()
	query.Set("search_path", schema)
	u.RawQuery = query.Encode()
	c := bootstrap.Config{AppEnv: "test", AppKey: crypt.GenerateKey(crypt.AES256CBC), DatabaseURL: u.String(), FrontendOrigin: spaOrigin, SessionStore: "postgres"}
	if redis := os.Getenv("TEST_REDIS_URL"); redis != "" {
		c.SessionStore = "redis"
		c.RedisURL = redis
	}
	app, err := newPostgresApp(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	pool := db.From(app.Context(ctx)).Pool()
	const password = "Password1"
	const owner = "owner@example.invalid"
	const other = "other@example.invalid"
	// A previous installation might have only the old bcrypt cost and column names.
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	id := str.UUID()
	if _, err := pool.ExecContext(ctx, `INSERT INTO users(public_id,name,email,password_hash) VALUES($1,'owner',$2,$3)`, id, owner, string(hashed)); err != nil {
		t.Fatal(err)
	}
	guest, token := csrf(t, app, nil)
	w := spaRequest(app, "POST", "/api/auth/login", `{"email":"owner@example.invalid","password":"Password1"}`, guest, token)
	if w.Code != 200 || !strings.Contains(w.Body.String(), id) {
		t.Fatalf("login for legacy account, status=%d", w.Code)
	}
	signed := sessionCookie(t, w)
	var newHash string
	if err := pool.QueryRowContext(ctx, "SELECT password_hash FROM users WHERE public_id=$1", id).Scan(&newHash); err != nil || newHash == string(hashed) {
		t.Fatal("expected password hash upgrade")
	}
	// A second identity is registered through the real route, without an accepted role override.
	body := `{"email":"other@example.invalid","password":"Password1","role":"admin"}`
	guest, token = csrf(t, app, nil)
	w = spaRequest(app, "POST", "/api/auth/register", body, guest, token)
	if w.Code != 201 || !strings.Contains(w.Body.String(), `"role":"user"`) {
		t.Fatalf("registration status=%d", w.Code)
	}
	if got := performRequest(app, "POST", "/api/auth/register", body); got.Code != 409 {
		t.Fatalf("duplicate registration status=%d", got.Code)
	}
	t.Setenv("APP_ENV", "test")
	t.Setenv("FINANCE_SEED_ACTION", "apply")
	for _, email := range []string{owner, other} {
		t.Setenv("FINANCE_SEED_USER_EMAIL", email)
		if err := app.Seed(app.Context(ctx), "finance"); err != nil {
			t.Fatal(err)
		}
	}
	// A different API instance must recognize the encrypted session and revoke it everywhere.
	replica, err := newPostgresApp(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	defer replica.Close()
	w = spaRequest(replica, "GET", "/api/finance/spending-summary?date_from=2026-08-01&date_to=2026-08-31", "", signed, "")
	var result struct {
		Summary struct {
			Currencies []any `json:"currencies"`
		} `json:"spendingSummary"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &result) != nil || len(result.Summary.Currencies) == 0 {
		t.Fatalf("spending summary status=%d", w.Code)
	}
	active, token := csrf(t, replica, signed)
	if w := spaRequest(replica, "POST", "/api/auth/logout", "", active, token); w.Code != 200 {
		t.Fatalf("logout: %d", w.Code)
	}
	if w := spaRequest(app, "GET", "/api/auth/me", "", signed, ""); w.Code != 401 {
		t.Fatal("old cookie still valid on first instance")
	}
	// Reuse the CLI's two-user ownership, pagination, filters and logout journey.
	api := httptest.NewServer(app)
	defer api.Close()
	ui := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte("<!doctype html><title>devlab-board</title>"))
	}))
	defer ui.Close()
	err = financesmoke.Run(ctx, financesmoke.Config{FrontendURL: ui.URL, APIURL: api.URL, Email: owner, Password: password, SecondaryEmail: other, SecondaryPassword: password, Timeout: 30 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
}

func newPostgresApp(ctx context.Context, cfg bootstrap.Config) (*laravel.App, error) {
	app, err := laravel.New(bootstrap.OptionsFor(cfg))
	if err != nil {
		return nil, err
	}
	if err := migrations.Migrate(app.Context(ctx)); err != nil {
		app.Close()
		return nil, err
	}
	return app, nil
}
