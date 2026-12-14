package feature_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"app/services"
	"app/tests"
)

// Use the real HTTP handler for raw cookie, CSRF, and cross-origin requests.
func newTestHandler(t *testing.T, readers services.Finance) http.Handler {
	t.Helper()
	client := tests.New(t)
	svc := services.From(client.Context())
	svc.Finance = readers
	return svc.HTTP
}

func sessionCookie(t *testing.T, response *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == "devlab_session" {
			return cookie
		}
	}
	t.Fatal("missing session cookie")
	return nil
}
