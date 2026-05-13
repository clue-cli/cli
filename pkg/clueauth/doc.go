// Package clueauth handles end-user authentication to the CLUE platform for the
// clue CLI and any other agent built on top of the /cli/v1/* API surface.
//
// Two flows are supported, both terminating in a Cognito-issued idToken + refresh
// token stored locally:
//
//   - Browser PKCE   (LoginBrowser): opens the system browser to Cognito's Hosted UI,
//                    catches the authorization code on a localhost loopback listener,
//                    exchanges it via PKCE. Default desktop UX. Works with all Cognito
//                    auth methods (password, MFA, federated SSO).
//
//   - Device-code    (LoginDevice):  prints a short user_code, polls the CLUE
//                    user-api until the user completes auth at cli-auth.getclue.com.
//                    Right flow for SSH sessions, containers, CI/CD.
//
// Tokens are stored in the OS keychain when available (macOS Keychain, Linux
// Secret Service, Windows Credential Manager); when unavailable (containers,
// minimal Linux, headless CI), they fall back to a 0600 file under
// $XDG_CONFIG_HOME/clue/.
//
// The package exposes a Transport (an http.RoundTripper) that callers wrap their
// http.Client with — it injects the current idToken, transparently refreshes
// when the token is about to expire, and re-runs the request once on refresh.
//
// This package has no dependency on the cobra CLI; it can be imported as a
// library by third-party Go agents.
package clueauth
