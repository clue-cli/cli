package clueauth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// LoginDeviceState is what the CLI passes to LoginDevicePoll to drive the
// polling loop. The caller uses Code/UserCode to print the prompt to the user.
type LoginDeviceState struct {
	DeviceCode              string
	UserCode                string
	VerificationURI         string
	VerificationURIComplete string
	ExpiresAt               time.Time
	Interval                time.Duration
}

// LoginDeviceStart issues a fresh device code by calling POST /cli/device/code
// on the configured user-api. The CLI then displays UserCode and polls.
func LoginDeviceStart(ctx context.Context, cfg Config) (*LoginDeviceState, error) {
	body := map[string]any{}
	if cfg.DeviceName != "" {
		body["device_name"] = cfg.DeviceName
	}
	buf, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, "POST", cfg.apiURL("/cli/device/code"),
		bytes.NewReader(buf))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if cfg.UserAgent != "" {
		req.Header.Set("User-Agent", cfg.UserAgent)
	}

	resp, err := tokenHTTPClient(cfg).Do(req)
	if err != nil {
		return nil, fmt.Errorf("/cli/device/code unreachable: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("/cli/device/code %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	var envelope struct {
		Data struct {
			DeviceCode              string `json:"deviceCode"`
			UserCode                string `json:"userCode"`
			VerificationURI         string `json:"verificationUri"`
			VerificationURIComplete string `json:"verificationUriComplete"`
			ExpiresIn               int    `json:"expiresIn"`
			Interval                int    `json:"interval"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, fmt.Errorf("could not parse device-code response: %w", err)
	}
	if envelope.Data.DeviceCode == "" || envelope.Data.UserCode == "" {
		return nil, errors.New("device-code response missing fields")
	}
	interval := time.Duration(envelope.Data.Interval) * time.Second
	if interval <= 0 {
		interval = 5 * time.Second
	}
	expiresIn := envelope.Data.ExpiresIn
	if expiresIn <= 0 {
		expiresIn = 600
	}
	return &LoginDeviceState{
		DeviceCode:              envelope.Data.DeviceCode,
		UserCode:                envelope.Data.UserCode,
		VerificationURI:         envelope.Data.VerificationURI,
		VerificationURIComplete: envelope.Data.VerificationURIComplete,
		ExpiresAt:               time.Now().Add(time.Duration(expiresIn) * time.Second),
		Interval:                interval,
	}, nil
}

// LoginDevicePoll blocks until the device code transitions out of "pending",
// or the code expires, or ctx is cancelled. On success returns a Session.
func LoginDevicePoll(ctx context.Context, cfg Config, st *LoginDeviceState) (*Session, error) {
	for {
		if time.Now().After(st.ExpiresAt) {
			return nil, errors.New("device code expired; run `clue login --headless` again")
		}
		tok, state, err := pollOnce(ctx, cfg, st.DeviceCode)
		if err != nil {
			return nil, err
		}
		switch state {
		case "authorized":
			s := tok.toSession(cfg, SourceDevice)
			return s, nil
		case "pending":
			// keep waiting
		case "denied":
			return nil, errors.New("authorization denied by user")
		case "expired":
			return nil, errors.New("device code expired; run `clue login --headless` again")
		default:
			return nil, fmt.Errorf("unexpected device-poll state: %q", state)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(st.Interval):
		}
	}
}

// pollOnce hits GET /cli/device/poll and returns either tokens (state="authorized")
// or just a state ("pending"/"denied"/"expired").
func pollOnce(ctx context.Context, cfg Config, deviceCode string) (*tokenResponse, string, error) {
	u, err := url.Parse(cfg.apiURL("/cli/device/poll"))
	if err != nil {
		return nil, "", err
	}
	q := u.Query()
	q.Set("device_code", deviceCode)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		return nil, "", err
	}
	if cfg.UserAgent != "" {
		req.Header.Set("User-Agent", cfg.UserAgent)
	}

	resp, err := tokenHTTPClient(cfg).Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("/cli/device/poll unreachable: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)

	switch resp.StatusCode {
	case http.StatusOK:
		// authorized — body has tokens
		var env struct {
			Data struct {
				TokenType    string `json:"tokenType"`
				IDToken      string `json:"idToken"`
				AccessToken  string `json:"accessToken"`
				RefreshToken string `json:"refreshToken"`
				ExpiresIn    int    `json:"expiresIn"`
			} `json:"data"`
		}
		if err := json.Unmarshal(raw, &env); err != nil {
			return nil, "", fmt.Errorf("could not parse poll response: %w", err)
		}
		return &tokenResponse{
			IDToken:      env.Data.IDToken,
			AccessToken:  env.Data.AccessToken,
			RefreshToken: env.Data.RefreshToken,
			TokenType:    env.Data.TokenType,
			ExpiresIn:    env.Data.ExpiresIn,
		}, "authorized", nil

	case 428: // RFC 6585 Precondition Required — chosen for "authorization pending"
		return nil, "pending", nil
	case http.StatusGone: // 410 — expired
		return nil, "expired", nil
	case http.StatusForbidden:
		return nil, "denied", nil
	case http.StatusNotFound:
		return nil, "", errors.New("device code not recognized by server")
	default:
		return nil, "", fmt.Errorf("/cli/device/poll %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
}
