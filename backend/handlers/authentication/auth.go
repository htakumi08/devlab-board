package authentication

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/web"

	"app/handlers"
	"app/models"
)

func Register(r *web.Request) *web.Response {
	input, err := r.JSON[credentials]()
	if err != nil {
		return web.Fail(err)
	}
	input.Email = normalizeEmail(input.Email)
	fields, err := input.registrationErrors(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(fields) > 0 {
		return web.JSON(map[string]any{"error": map[string]any{"code": "validation_error", "message": "入力内容を確認してください", "fields": fields}}).WithStatus(http.StatusUnprocessableEntity)
	}
	user, err := register(r, input.Email, input.Password)
	if errors.Is(err, errEmailExists) {
		return handlers.Error(409, "email_exists", "このメールアドレスは既に登録されています")
	}
	if err != nil {
		return web.Fail(err)
	}
	return userResponse(user).WithStatus(http.StatusCreated)
}

func Login(r *web.Request) *web.Response {
	input, err := r.JSON[credentials]()
	if err != nil {
		return web.Fail(err)
	}
	email := normalizeEmail(input.Email)
	if email == "" || strings.ContainsRune(email, 0) || input.Password == "" || len(input.Password) > hash.MaxBytes {
		return invalidCredentials()
	}
	user, err := login(r, email, input.Password)
	if errors.Is(err, errInvalidCredentials) {
		return invalidCredentials()
	}
	if err != nil {
		return web.Fail(err)
	}
	return userResponse(user)
}

func Logout(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]string{"status": "ok"})
}

func invalidCredentials() *web.Response {
	return handlers.Error(401, "invalid_credentials", "メールアドレスまたはパスワードが正しくありません")
}

func userResponse(user *models.User) *web.Response {
	return web.JSON(map[string]*models.User{"user": user})
}

func Me(r *web.Request) *web.Response {
	return userResponse(auth.User[models.User](r))
}

func CSRF(r *web.Request) *web.Response {
	return web.JSON(map[string]string{"token": r.Session().Token()})
}
