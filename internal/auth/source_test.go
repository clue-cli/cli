package auth

import (
	"errors"
	"testing"
)

func TestResolveUsesEnvWhenSet(t *testing.T) {
	t.Setenv("CLUE_API_USER", "alice")
	t.Setenv("CLUE_API_PASS", "s3cret")
	t.Setenv("CLUE_API_BASE_URL", "https://example.test/v1")

	got, err := Resolve("ignored-profile-because-env-wins")
	if err != nil {
		t.Fatalf("Resolve returned error with env set: %v", err)
	}
	if got.Source != SourceEnv {
		t.Errorf("Source = %q, want %q", got.Source, SourceEnv)
	}
	if got.Username != "alice" || got.Password != "s3cret" {
		t.Errorf("creds = %s/%s, want alice/s3cret", got.Username, got.Password)
	}
	if got.BaseURL != "https://example.test/v1" {
		t.Errorf("BaseURL = %q, want %q", got.BaseURL, "https://example.test/v1")
	}
	if got.Profile != "" {
		t.Errorf("Profile = %q, want empty (env source carries no profile)", got.Profile)
	}
}

func TestResolveRequiresBothUserAndPass(t *testing.T) {
	t.Setenv("CLUE_API_USER", "alice")
	// CLUE_API_PASS deliberately not set — partial env is no env.
	t.Setenv("CLUE_API_PASS", "")
	t.Setenv("CLUE_API_BASE_URL", "")

	// With no keychain entry under this synthetic profile, Resolve should fall
	// through to Load() and return ErrNotLoggedIn.
	_, err := Resolve("clue-cli-test-no-such-profile")
	if !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("Resolve err = %v, want ErrNotLoggedIn (partial env should not satisfy)", err)
	}
}
