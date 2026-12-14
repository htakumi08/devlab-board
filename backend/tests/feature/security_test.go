package feature_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"app/services"
)

const spaOrigin = "http://localhost:30101"

// spaRequest simulates the cross-origin browser path without bypassing CSRF.
func spaRequest(h http.Handler, method, path, body string, cookie *http.Cookie, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Origin", spaOrigin)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "same-site")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	if token != "" {
		req.Header.Set("X-CSRF-TOKEN", token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func csrf(t *testing.T, h http.Handler, cookie *http.Cookie) (*http.Cookie, string) {
	t.Helper()
	w := spaRequest(h, "GET", "/api/auth/csrf", "", cookie, "")
	var payload struct {
		Token string `json:"token"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &payload) != nil || payload.Token == "" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("csrf bootstrap failed, status=%d", w.Code)
	}
	return sessionCookie(t, w), payload.Token
}

// A session must rotate at sign-in and stop authenticating immediately at logout.
func TestBrowserSession(t *testing.T) {
	h := newTestHandler(t, services.Finance{})
	const body = `{"email":"Test@example.invalid","password":"Password1"}`
	guest, token := csrf(t, h, nil)
	if guest.SameSite != http.SameSiteLaxMode || !guest.HttpOnly || guest.Domain != "" {
		t.Fatal("unsafe cookie attributes")
	}
	// Missing or incorrect tokens must not create a user even for a sibling origin.
	for _, invalid := range []string{"", "mismatch"} {
		w := spaRequest(h, "POST", "/api/auth/register", body, guest, invalid)
		if w.Code != 403 || w.Header().Get("X-CSRF-Error") != "token-mismatch" {
			t.Fatalf("csrf failure: %d %s", w.Code, w.Body)
		}
	}
	w := spaRequest(h, "POST", "/api/auth/register", body, guest, token)
	if w.Code != 201 || w.Header().Get("Access-Control-Allow-Origin") != spaOrigin || w.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatalf("registration: %d %s", w.Code, w.Body)
	}
	var data struct {
		User map[string]any `json:"user"`
	}
	if json.Unmarshal(w.Body.Bytes(), &data) != nil || len(data.User) != 4 || data.User["role"] != "user" || data.User["email"] != "test@example.invalid" || data.User["name"] != "test" {
		t.Fatal("unexpected public user shape")
	}
	if id, ok := data.User["id"].(string); !ok || len(id) != 36 {
		t.Fatal("missing public UUID")
	}
	signed := sessionCookie(t, w)
	if got := spaRequest(h, "GET", "/api/auth/me", "", guest, ""); got.Code != 401 {
		t.Fatal("guest session acquired privileges")
	}
	active, rotated := csrf(t, h, signed)
	if rotated == token {
		t.Fatal("CSRF token not rotated")
	}
	if got := spaRequest(h, "POST", "/api/auth/logout", "", active, rotated); got.Code != 200 {
		t.Fatalf("logout: %d %s", got.Code, got.Body)
	}
	if got := spaRequest(h, "GET", "/api/auth/me", "", signed, ""); got.Code != 401 {
		t.Fatal("logged-out cookie still authenticates")
	}

	// An unknown identity and a wrong secret must have the same public response.
	for _, rejected := range []string{strings.Replace(body, "Password1", "WrongPass1", 1), strings.Replace(body, "Test", "Other", 1)} {
		w := performRequest(h, "POST", "/api/auth/login", rejected)
		if w.Code != 401 || !strings.Contains(w.Body.String(), "invalid_credentials") {
			t.Fatalf("invalid credentials: %d %s", w.Code, w.Body)
		}
	}
	if w := performRequest(h, "POST", "/api/auth/login", body); w.Code != 200 {
		t.Fatalf("login: %d %s", w.Code, w.Body)
	}
}

// Enforce the CORS allowlist, including preflight, and reject foreign writes before routing.
func TestOriginPolicy(t *testing.T) {
	h := newTestHandler(t, services.Finance{})
	for _, origin := range []string{spaOrigin, "https://other.invalid", "null"} {
		request := httptest.NewRequest("OPTIONS", "/api/auth/login", nil)
		request.Header.Set("Origin", origin)
		request.Header.Set("Access-Control-Request-Method", "POST")
		request.Header.Set("Access-Control-Request-Headers", "content-type,x-csrf-token")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, request)
		if origin == spaOrigin {
			if w.Code != 204 || !strings.Contains(strings.ToLower(w.Header().Get("Access-Control-Allow-Headers")), "x-csrf-token") {
				t.Fatalf("preflight rejected: %d", w.Code)
			}
		} else if w.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Fatal("foreign origin allowed")
		}
	}
	req := httptest.NewRequest("POST", "/api/auth/login", nil)
	req.Header.Set("Origin", "https://other.invalid")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 403 || !strings.Contains(w.Body.String(), "origin_denied") {
		t.Fatal("foreign write permitted")
	}
}

// Input errors must stay client errors, and repeated login attempts share a bounded budget.
func TestAuthLimits(t *testing.T) {
	h := newTestHandler(t, services.Finance{})
	for _, tc := range []struct {
		body   string
		status int
	}{
		// Multiple top-level values and duplicate keys cannot be interpreted ambiguously.
		{`{}{}`, 400}, {`{"email":"a","email":"b"}`, 400},
		// Bound request and bcrypt input separately, including multibyte values.
		{strings.Repeat(" ", 17<<10), 413}, {`{"email":"a@example.com","password":"Password1` + strings.Repeat("あ", 22) + `"}`, 422},
	} {
		cookie, token := csrf(t, h, nil)
		got := spaRequest(h, "POST", "/api/auth/register", tc.body, cookie, token)
		if got.Code != tc.status {
			t.Errorf("status=%d want=%d", got.Code, tc.status)
		}
	}
	h = newTestHandler(t, services.Finance{})
	for i := 0; i < 11; i++ {
		w := performRequest(h, "POST", "/api/auth/login", "{}")
		if i < 10 && w.Code != 401 || i == 10 && (w.Code != 429 || w.Header().Get("Retry-After") == "") {
			t.Fatalf("login attempt %d got %d", i+1, w.Code)
		}
	}
}
