package services

import (
	"context"
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"

	"app/finance"
)

type SummaryReader interface {
	Summary(ctx context.Context, userID int64) (finance.Summary, error)
}

type AccountReader interface {
	Accounts(ctx context.Context, userID int64) ([]finance.Account, error)
	Account(ctx context.Context, userID int64, publicAccountID string) (finance.AccountDetail, error)
}

type TransactionReader interface {
	Transactions(ctx context.Context, userID int64, request finance.TransactionListRequest) (finance.TransactionPage, error)
	Categories(ctx context.Context) ([]finance.Category, error)
}

type SpendingReader interface {
	SpendingSummary(ctx context.Context, userID int64, request finance.SpendingSummaryRequest) (finance.SpendingSummary, error)
}

// Finance groups the read use cases. Each reader can be replaced independently in tests.
type Finance struct {
	SummaryReader
	AccountReader
	TransactionReader
	SpendingReader
}

type Services struct {
	Finance  Finance
	HTTP     http.Handler
	GRPCPort string
}

func New(env *config.Env, app *laravel.App) Services {
	result := Services{HTTP: app, GRPCPort: env.String("GRPC_PORT", "50051")}
	if app.Config().Database.URL == "" {
		return result
	}

	pool := db.From(app.Context(context.Background())).Pool()
	repository := finance.NewPostgresRepository(pool)
	result.Finance = Finance{
		SummaryReader:     finance.NewService(repository),
		AccountReader:     finance.NewAccountService(repository),
		TransactionReader: finance.NewTransactionService(repository),
		SpendingReader:    finance.NewSpendingService(repository),
	}
	return result
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
