package bootstrap

import (
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/handlers"
	"app/models"
)

func (c Config) middleware(m *laravel.Middleware, _ *config.Config) {
	m.Remove(middleware.SpoofMethods{})
	if !c.Local() {
		// Container probes use the loopback host rather than the public API name.
		m.Replace(middleware.TrustHosts{Hosts: []string{apiHost(c.AppURL), "127.0.0.1"}})
	}
	m.Replace(middleware.HandleCORS{
		AllowedOrigins: []string{c.FrontendOrigin}, AllowCredentials: true,
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type", "X-CSRF-TOKEN"},
	})
	m.Global.Append(apiPolicy(c.FrontendOrigin))
	// API routes normally have no session. Run the complete web stack
	// (encrypted cookies, session, CSRF) before loading the user.
	m.Web.Append(auth.Session[models.User]{})
	m.API = m.Web
}

func apiPolicy(origin string) web.MiddlewareFunc {
	return func(r *web.Request, next web.Next) *web.Response {
		if r.Method == http.MethodPost {
			if origins := r.Header.Values("Origin"); len(origins) > 1 || len(origins) == 1 && origins[0] != origin {
				return handlers.Error(403, "origin_denied", "許可されていない送信元です")
			}
			if !r.IsJSON() {
				return handlers.Error(415, "unsupported_media_type", "JSONで送信してください")
			}
		}
		return next(r).WithHeader("Cache-Control", "no-store")
	}
}
