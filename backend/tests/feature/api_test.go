package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestRoutesAndProfile(t *testing.T) {
	client := tests.New(t)
	client.Command("route:list --json").AssertSuccessful().
		AssertOutputMissing("/storage/").AssertOutputContains("/api/auth/me").AssertOutputContains("/api/finance/spending-summary")
	client.GetJSON("/").AssertOK().AssertJSONPath("service", "devlab-board-backend")
	client.GetJSON("/up").AssertOK()

	user, err := factories.User.Create(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).GetJSON("/api/auth/me").AssertOK().
		AssertJSONPath("user.id", user.PublicID).AssertJSONPath("user.role", "user").
		AssertJSONMissingPath("user.password_hash").AssertJSONMissingPath("user.PasswordHash")
}
