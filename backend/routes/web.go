package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
}

// Probes bypass the session store, including during a database outage.
func Probes(environment string) func(*routing.Router, *config.Config) {
	return func(route *routing.Router, _ *config.Config) {
		route.Get("/healthz", welcome.Health(environment))
	}
}
