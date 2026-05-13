package auth

import (
	"errors"
	"fmt"
	"strings"

	"github.com/zalando/go-keyring"
)

const Service = "com.getclue.cli"

type Credentials struct {
	Username string
	Password string
	BaseURL  string
}

var ErrNotLoggedIn = errors.New("no credentials in keychain; run `clue auth login` or set CLUE_API_USER / CLUE_API_PASS")

func Save(profile string, c Credentials) error {
	payload := strings.Join([]string{c.Username, c.Password, c.BaseURL}, "\n")
	return keyring.Set(Service, profile, payload)
}

func Load(profile string) (Credentials, error) {
	v, err := keyring.Get(Service, profile)
	if err != nil {
		if errors.Is(err, keyring.ErrNotFound) {
			return Credentials{}, ErrNotLoggedIn
		}
		return Credentials{}, fmt.Errorf("keychain read failed: %w", err)
	}
	parts := strings.SplitN(v, "\n", 3)
	if len(parts) < 2 {
		return Credentials{}, fmt.Errorf("malformed keychain entry for profile %q", profile)
	}
	c := Credentials{Username: parts[0], Password: parts[1]}
	if len(parts) == 3 {
		c.BaseURL = parts[2]
	}
	return c, nil
}

func Delete(profile string) error {
	err := keyring.Delete(Service, profile)
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return err
	}
	return nil
}
