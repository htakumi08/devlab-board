package bootstrap

import (
	"errors"
	"net"
	"net/url"
	"strconv"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/crypt"
)

// Config keeps the existing Compose settings separate from Laravel's environment.
type Config struct {
	AppEnv, ServerHost, HTTPPort, GRPCPort      string
	AppKey, AppURL, DatabaseURL, FrontendOrigin string
	SessionStore, RedisURL                      string
	RedisDB                                     int
	SessionCookieSecure                         bool
}

func LoadConfig() (Config, error) {
	env := config.ReadEnv(config.Root())
	c := Config{
		AppEnv:              env.String("APP_ENV", "local"),
		ServerHost:          env.String("SERVER_HOST", "127.0.0.1"),
		HTTPPort:            env.String("SERVER_PORT", env.String("PORT", "8080")),
		GRPCPort:            env.String("GRPC_PORT", "50051"),
		AppKey:              env.String("APP_KEY", ""),
		AppURL:              env.String("APP_URL", ""),
		DatabaseURL:         env.String("DATABASE_URL", ""),
		FrontendOrigin:      env.String("FRONTEND_ORIGIN", "http://localhost:30101"),
		SessionStore:        env.String("SESSION_STORE", "postgres"),
		SessionCookieSecure: env.Bool("SESSION_COOKIE_SECURE", false),
		RedisDB:             env.Int("REDIS_DB", 0),
		RedisURL:            env.String("REDIS_URL", ""),
	}
	if c.SessionStore == "redis" && c.RedisURL == "" {
		addr := env.String("REDIS_ADDR", "localhost:6379")
		if _, _, err := net.SplitHostPort(addr); err != nil {
			return Config{}, errors.New("invalid REDIS_ADDR")
		}
		target := url.URL{Scheme: "redis", Host: addr}
		if password := env.String("REDIS_PASSWORD", ""); password != "" {
			target.User = url.UserPassword("", password)
		}
		c.RedisURL = target.String()
	}
	if env.Err() != nil || c.RedisDB < 0 {
		return Config{}, errors.New("invalid environment configuration")
	}
	return c, nil
}

func (c Config) validate() error {
	if _, err := crypt.New(c.AppKey, crypt.AES256CBC); err != nil {
		return errors.New("APP_KEY must be a 32-byte Laravel encryption key")
	}
	u, err := url.Parse(c.FrontendOrigin)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.Scheme+"://"+u.Host != c.FrontendOrigin || strings.Contains(c.FrontendOrigin, "*") {
		return errors.New("FRONTEND_ORIGIN must be a single HTTP(S) origin")
	}
	if !c.Local() {
		api, err := url.Parse(c.AppURL)
		if err != nil || api.Scheme != "https" || api.Hostname() == "" || "https://"+api.Host != c.AppURL || strings.Contains(c.AppURL, "*") {
			return errors.New("APP_URL must be the HTTPS API origin")
		}
	}
	if !c.Local() && (!c.SessionCookieSecure || u.Scheme != "https") {
		return errors.New("HTTPS origin and secure cookies required outside local development")
	}
	if c.SessionStore != "postgres" && c.SessionStore != "redis" {
		return errors.New("SESSION_STORE must be postgres or redis")
	}
	if c.DatabaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	return nil
}

// Local permits plaintext development endpoints and gRPC reflection.
func (c Config) Local() bool {
	return c.AppEnv == "local" || c.AppEnv == "development" || c.AppEnv == "test" || c.AppEnv == "testing"
}

// Only forward known settings. In particular, debug mode and cookie policy
// must not be overridden by unrelated environment variables on the host.
func (c Config) environment() *config.Env {
	driver := "database"
	if c.SessionStore == "redis" {
		driver = "redis"
	}
	appEnv := c.AppEnv
	switch appEnv {
	case "development":
		appEnv = "local"
	case "test":
		appEnv = "testing"
	}
	return config.NewEnv(map[string]string{
		"APP_URL":                 c.AppURL,
		"DATABASE_URL":            c.DatabaseURL,
		"SERVER_PORT":             c.HTTPPort,
		"SERVER_HOST":             c.ServerHost,
		"GRPC_PORT":               c.GRPCPort,
		"SERVER_SHUTDOWN_TIMEOUT": "10",
		"APP_NAME":                "devlab-board",
		"APP_ENV":                 appEnv,
		"APP_KEY":                 c.AppKey,
		"SESSION_COOKIE":          "devlab_session",
		"SESSION_TABLE":           "laravel_sessions",
		"SESSION_DRIVER":          driver,
		"SESSION_ENCRYPT":         "true",
		"SESSION_SECURE_COOKIE":   strconv.FormatBool(c.SessionCookieSecure),
		"REDIS_URL":               c.RedisURL,
		"REDIS_DB":                strconv.Itoa(c.RedisDB),
		"CACHE_STORE":             "database",
		"DB_CACHE_TABLE":          "laravel_cache",
		"DB_CACHE_LOCK_TABLE":     "laravel_cache_locks",
	})
}

// validate has already checked the origin before the kernel is constructed.
func apiHost(origin string) string {
	u, err := url.Parse(origin)
	if err != nil {
		return ""
	}
	return u.Hostname()
}

// Scaffolding and route inspection should work before the local .env exists.
// Only explicitly named offline commands may skip server validation.
func offlineCommand(args []string) bool {
	if len(args) == 0 {
		return false
	}
	switch args[0] {
	case "route:list", "grpc:hello", "finance:smoke", "key:generate", "help", "list", "--help", "-h":
		return true
	}
	return strings.HasPrefix(args[0], "make:")
}
