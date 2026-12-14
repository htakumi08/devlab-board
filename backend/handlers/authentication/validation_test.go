package authentication

import "testing"

// TestValidateEmailAndPassword は、メールアドレスとパスワードの入力ルールを組み合わせて確認する。
// API処理とは独立して、許可する入力と拒否する入力の境界を明確に保つためにテストする。
func TestValidateEmailAndPassword(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		password string
		ok       bool
	}{
		// 両方の要件を満たす入力だけが成功する基準ケース。
		{name: "valid", email: "user@example.com", password: "Password1", ok: true},
		// メール形式が不正なら、パスワードが正常でも拒否するケース。
		{name: "invalid email", email: "not-email", password: "Password1", ok: false},
		// 8文字未満のパスワードを拒否する境界ケース。
		{name: "short password", email: "user@example.com", password: "Pass1", ok: false},
		// 数字を含まないパスワードを拒否するケース。
		{name: "no number", email: "user@example.com", password: "Password", ok: false},
		// 大文字英字を含まないパスワードを拒否するケース。
		{name: "no upper", email: "user@example.com", password: "password1", ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := credentials{Email: tt.email, Password: tt.password}
			fields, err := input.registrationErrors(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			got := len(fields) == 0
			if got != tt.ok {
				t.Fatalf("expected %v, got %v", tt.ok, got)
			}
		})
	}
}
