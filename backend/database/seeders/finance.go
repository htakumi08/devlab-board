package seeders

import (
	"context"
	"errors"
	"os"
	"time"

	"go.laravel.com/config"

	"app/database/seeders/financeseed"
)

// Require explicit environment, owner and action even when run via migrate --seed.
func finance(ctx context.Context) error {
	env := config.From(ctx).App.Env
	if env != config.Local && env != config.Testing {
		return financeseed.ErrUnsafeEnvironment
	}
	settings := financeseed.Config{
		AppEnv:    os.Getenv("APP_ENV"),
		UserEmail: os.Getenv("FINANCE_SEED_USER_EMAIL"),
		Action:    financeseed.Action(os.Getenv("FINANCE_SEED_ACTION")),
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	_, err := financeseed.Run(ctx, settings)
	if errors.Is(err, financeseed.ErrInvalidConfig) || errors.Is(err, financeseed.ErrUnsafeEnvironment) || errors.Is(err, financeseed.ErrUserNotFound) {
		return err
	}
	if err != nil {
		return errors.New("finance seed transaction failed")
	}
	return nil
}
