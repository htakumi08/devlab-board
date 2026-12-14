package models

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Users provides Laravel authentication queries for the existing users table.
type Users struct{ auth.ModelUsers[User] }

// UpdatePassword persists a rehashed credential in password_hash.
func (Users) UpdatePassword(ctx context.Context, user *User, hash string) error {
	return model.Update(ctx, user, db.Values{"password_hash": hash})
}

// UpdateRememberToken is a no-op because users has no remember_token column.
func (Users) UpdateRememberToken(context.Context, *User, string) error { return nil }
