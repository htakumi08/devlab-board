package handlers

import (
	"errors"
	"net/http"

	"go.laravel.com/middleware"
	"go.laravel.com/web"
)

func Error(status int, code, message string) *web.Response {
	return web.JSON(map[string]any{"error": map[string]string{"code": code, "message": message}}).WithStatus(status)
}

// Preserve the SPA error contract even for middleware and routing failures.
// Only carry protocol headers across, never the original error body.
func Respond(_ *web.Request, res *web.Response, err error) *web.Response {
	status := res.Status
	if errors.Is(err, middleware.ErrCSRFTokenMismatch) {
		return Error(403, "csrf_mismatch", "セッションを更新して再試行してください").WithHeader("X-CSRF-Error", "token-mismatch")
	}
	switch status {
	case http.StatusUnauthorized:
		return Error(status, "unauthorized", "ログインが必要です")
	case http.StatusBadRequest:
		return Error(status, "invalid_json", "リクエスト形式が正しくありません")
	case http.StatusNotFound:
		return Error(status, "not_found", "見つかりません")
	case http.StatusMethodNotAllowed:
		return Error(status, "method_not_allowed", "許可されていない操作です").WithHeader("Allow", res.Header.Get("Allow"))
	case http.StatusRequestEntityTooLarge:
		return Error(status, "payload_too_large", "リクエストが大きすぎます")
	case http.StatusTooManyRequests:
		return Error(status, "too_many_requests", "時間をおいて再試行してください").WithHeader("Retry-After", res.Header.Get("Retry-After"))
	}
	if status >= 500 {
		return Error(status, "internal_error", "処理に失敗しました")
	}
	return Error(status, "request_error", "リクエストを処理できませんでした")
}
