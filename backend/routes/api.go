package routes

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/authentication"
	"app/handlers/dashboard"
	"app/handlers/finance"
)

func API(route *routing.Router, cfg *config.Config) {
	api := route.Limits(web.Limits{Body: 16 << 10}).Timeout(8 * time.Second)
	api.Get("/auth/csrf", authentication.CSRF)
	credentials := api.Middleware(middleware.ThrottlePerMinute(10).WithBucket("credentials"))
	credentials.Post("/auth/register", authentication.Register)
	credentials.Post("/auth/login", authentication.Login)

	private := api.Middleware(auth.Authenticate{})
	private.Post("/auth/logout", authentication.Logout)
	private.Get("/auth/me", authentication.Me)
	private.Get("/dashboard", dashboard.Show)
	private.Get("/user-agent", dashboard.UserAgent)

	financeAPI := private.Prefix("/finance")
	financeAPI.Get("/summary", finance.Summary)
	financeAPI.Get("/accounts", finance.Accounts)
	financeAPI.Get("/accounts/{accountId}", finance.Account)
	financeAPI.Get("/transactions", finance.Transactions)
	financeAPI.Get("/categories", finance.Categories)
	financeAPI.Get("/spending-summary", finance.SpendingSummary)
}
