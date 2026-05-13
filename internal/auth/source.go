package auth

import "os"

type Source string

const (
	SourceEnv      Source = "env"
	SourceKeychain Source = "keychain"
)

type Resolved struct {
	Credentials
	Source  Source
	Profile string
}

// Resolve returns the credentials to use, preferring env vars over the keychain.
// Profile is only consulted when reading from the keychain.
func Resolve(profile string) (Resolved, error) {
	if u, p := os.Getenv("CLUE_API_USER"), os.Getenv("CLUE_API_PASS"); u != "" && p != "" {
		return Resolved{
			Credentials: Credentials{
				Username: u,
				Password: p,
				BaseURL:  os.Getenv("CLUE_API_BASE_URL"),
			},
			Source: SourceEnv,
		}, nil
	}
	c, err := Load(profile)
	if err != nil {
		return Resolved{}, err
	}
	return Resolved{Credentials: c, Source: SourceKeychain, Profile: profile}, nil
}
