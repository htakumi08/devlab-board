package bootstrap

import (
	"log/slog"
	"os"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/handlers"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	c, err := LoadConfig()
	opts := OptionsFor(c)
	if err != nil {
		opts.Register = func(*laravel.Registrar) error { return err }
	} else if offlineCommand(os.Args[1:]) {
		opts.Register = nil
		opts.Env = opts.Env.With(map[string]string{
			"DATABASE_URL": "", "SESSION_DRIVER": "memory", "CACHE_STORE": "memory",
		})
	}
	return opts
}

// OptionsFor also lets tests boot the same application with isolated settings.
func OptionsFor(c Config) laravel.Options {
	return laravel.Options{
		Env: c.environment(),
		Configure: func(cfg *config.Config, _ *config.Env) {
			cfg.Database.MaxLifetime = 30 * time.Minute
			// No local file delivery endpoints are part of this JSON API.
			for name, disk := range cfg.Filesystems.Disks {
				if local, ok := disk.(config.LocalDisk); ok {
					local.Mount = ""
					cfg.Filesystems.Disks[name] = local
				}
			}
		},
		Register: func(*laravel.Registrar) error {
			return c.validate()
		},
		Routes: laravel.Routes{
			Web:    routes.Web,
			API:    routes.API,
			Bare:   routes.Probes(c.AppEnv),
			Health: "/up",
		},
		Middleware: c.middleware,
		Users:      []laravel.UserProvider{laravel.Users[models.User](models.Users{})},
		Errors:     web.Errors{Respond: handlers.Respond},
		Logger: slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
			Level: slog.LevelWarn, ReplaceAttr: safeLogAttribute,
		})),

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}
