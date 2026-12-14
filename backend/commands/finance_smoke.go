package commands

import (
	"context"
	"fmt"
	"os"
	"time"

	"go.laravel.com/console"

	"app/commands/financesmoke"
)

const defaultSmokeTimeout = 30 * time.Second

type FinanceSmoke struct{}

func (*FinanceSmoke) Name() string        { return "finance:smoke" }
func (*FinanceSmoke) Description() string { return "Check Finance endpoints with two local accounts" }

func (*FinanceSmoke) Run(ctx context.Context, c *console.Console) error {
	timeout := defaultSmokeTimeout
	if value := os.Getenv("FINANCE_SMOKE_TIMEOUT"); value != "" {
		parsed, err := time.ParseDuration(value)
		if err != nil {
			return fmt.Errorf("FINANCE_SMOKE_TIMEOUT is invalid")
		}
		timeout = parsed
	}
	err := financesmoke.Run(ctx, financesmoke.Config{
		FrontendURL:       os.Getenv("FINANCE_SMOKE_FRONTEND_URL"),
		APIURL:            os.Getenv("FINANCE_SMOKE_API_URL"),
		Email:             os.Getenv("FINANCE_SMOKE_EMAIL"),
		Password:          os.Getenv("FINANCE_SMOKE_PASSWORD"),
		SecondaryEmail:    os.Getenv("FINANCE_SMOKE_SECONDARY_EMAIL"),
		SecondaryPassword: os.Getenv("FINANCE_SMOKE_SECONDARY_PASSWORD"),
		Timeout:           timeout,
	})
	if err == nil {
		c.Info("Finance MVP smoke succeeded")
	}
	return err
}
