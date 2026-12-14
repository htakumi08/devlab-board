package authentication

import (
	"context"
	"strings"

	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type fieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func normalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

// Keep the SPA's ordered field errors while Laravel enforces character and
// byte limits separately. Do not impose new registration rules on old accounts.
func (input *credentials) registrationErrors(ctx context.Context) ([]fieldError, error) {
	failures, err := validation.Validate(ctx, input,
		rule.Field(&input.Email, rule.Required, rule.Email),
		rule.Field(&input.Password, rule.Required, rule.Min(8), rule.Regex("[A-Z]"), rule.Regex("[0-9]"), hash.Password),
	)
	if err != nil {
		return nil, err
	}
	fields := make([]fieldError, 0, len(failures))
	for _, failure := range failures {
		message := "メールアドレスの形式で入力してください"
		if failure.Field == "password" {
			message = "パスワードは8文字以上かつ72バイト以内で、英字、数字、大文字英字を含めてください"
		}
		fields = append(fields, fieldError{Field: failure.Field, Message: message})
	}
	return fields, nil
}
