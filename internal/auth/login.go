package auth

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"golang.org/x/term"
)

const DefaultBaseURL = "https://public.getclue.com/v1"

// Prompt reads username (echoed) and password (hidden) from stdin.
func Prompt(out io.Writer) (username, password string, err error) {
	fmt.Fprint(out, "CLUE username: ")
	br := bufio.NewReader(os.Stdin)
	line, err := br.ReadString('\n')
	if err != nil {
		return "", "", err
	}
	username = strings.TrimSpace(line)
	if username == "" {
		return "", "", errors.New("username required")
	}
	fmt.Fprint(out, "CLUE password: ")
	pw, err := term.ReadPassword(int(os.Stdin.Fd()))
	if err != nil {
		return "", "", err
	}
	fmt.Fprintln(out)
	password = strings.TrimSpace(string(pw))
	if password == "" {
		return "", "", errors.New("password required")
	}
	return username, password, nil
}

// Verify performs a low-impact GET against the API to confirm the creds work.
// Uses /users?limit=1.
func Verify(ctx context.Context, baseURL, username, password string) error {
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	client := &http.Client{
		Timeout: 15 * time.Second,
		Transport: &Transport{
			Username: username,
			Password: password,
		},
	}
	req, err := http.NewRequestWithContext(ctx, "GET", baseURL+"/users?limit=1", nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("could not reach CLUE API: %w", err)
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == 401:
		return errors.New("authentication failed: check username and password")
	case resp.StatusCode == 403:
		return errors.New("authenticated, but this account lacks API access — contact your CLUE account team")
	case resp.StatusCode >= 400:
		return fmt.Errorf("unexpected response from CLUE API: %s", resp.Status)
	}
	return nil
}
