package authentication

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/models"
)

var (
	errEmailExists        = errors.New("email already exists")
	errInvalidCredentials = errors.New("invalid credentials")
)

// register creates a user in the existing schema and starts a Laravel session.
func register(r *web.Request, email, password string) (*models.User, error) {
	passwordHash, err := hash.Make(r, password)
	if err != nil {
		return nil, err
	}
	publicID := str.UUID()
	name, _, _ := strings.Cut(email, "@")
	user := models.User{PublicID: publicID, Name: name, Role: "user", Email: email, PasswordHash: passwordHash}
	if err := model.Create(r, &user); err != nil {
		if db.IsUniqueViolation(err) {
			return nil, errEmailExists
		}
		return nil, err
	}
	if err := auth.Login[models.User](r, &user, false); err != nil {
		return nil, err
	}
	return &user, nil
}

// login authenticates an email and password with Laravel's session guard.
func login(r *web.Request, email, password string) (*models.User, error) {
	user, err := auth.Validate[models.User](r, email, password)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errInvalidCredentials
	}
	return user, auth.Login(r, user, false)
}
