# cli-auth.getclue.com

Static SPA that authorizes a `clue` CLI device.

When a user runs `clue login --headless`, the CLI prints a short code and asks the user to visit `cli-auth.getclue.com`. This page:

1. Authenticates the user via Cognito Hosted UI (`auth.getclue.com`) using OAuth 2.1 Authorization Code + PKCE.
2. Prompts them to enter the code shown in their terminal.
3. POSTs the code + their Cognito tokens to user-api `POST /cli/device/verify`. The CLI's poll loop on `/cli/device/poll` receives the tokens and completes login.

Two files, ~280 lines total, no third-party JS at runtime.

## Deploy

This is a fully static site — `index.html` + `app.js`. Deploy to S3 + CloudFront + Route53. The Cognito App Client `clue-cli` already lists `https://cli-auth.getclue.com/callback` in its allowed callback URLs.

Suggested infra:
- S3 bucket: `cli-auth.getclue.com` (static website hosting)
- CloudFront distribution with default root object `index.html`
- ACM certificate in `us-east-1` covering `cli-auth.getclue.com`
- Route53 A/AAAA alias to the CloudFront distribution

Deploy command sketch:

```sh
aws s3 sync ./cli-auth/ s3://cli-auth.getclue.com/ --delete \
    --cache-control "public, max-age=300" \
    --exclude "README.md"
aws cloudfront create-invalidation --distribution-id <ID> --paths "/*"
```

## Local development

Serve the directory with anything that does HTTP/HTTPS. For HTTP-only testing:

```sh
python3 -m http.server --directory cli-auth 8443
```

Cognito requires HTTPS for the redirect — for local end-to-end testing, use mkcert or point `CFG.redirectUri` at a publicly reachable test domain.

## Configuration

Defaults in `app.js`:

```js
{
  clientId:    "1m59c4kk9jvo16tj6pq87h5oeo",
  authDomain:  "auth.getclue.com",
  apiBase:     "https://api.getclue.com/v3/user",
  redirectUri: window.location.origin + "/callback",
  scopes:      "openid email profile",
}
```

For a staging build, edit the constants and deploy to a separate subdomain.
