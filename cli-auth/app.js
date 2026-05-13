// cli-auth.getclue.com — the page where a user authorizes a `clue` CLI device.
//
// Flow:
//   1. On load, look at URL for ?code=<auth_code>&state=...
//      - present → exchange the code for tokens at Cognito /oauth2/token
//      - absent  → check sessionStorage for tokens; if missing, redirect to
//                  Cognito Hosted UI (PKCE) and come back
//   2. With tokens in hand, render the authorize-code prompt.
//   3. User pastes the CLI's user_code → POST to user-api /cli/device/verify
//      with the user_code AND the user's tokens. Server marks the device
//      authorized; CLI polls and receives the tokens.
//
// IMPORTANT: tokens live in sessionStorage (cleared when the tab closes), not
// localStorage. The whole window of token exposure is the lifetime of this
// single tab.

(function () {
  "use strict";

  // ---------- config ----------
  // These match the Cognito App Client `clue-cli` (1m59c4kk9jvo16tj6pq87h5oeo)
  // and the user-api's /cli/device/verify route. Production values; override
  // at build time if standing up a staging instance.
  var CFG = {
    clientId:     "1m59c4kk9jvo16tj6pq87h5oeo",
    authDomain:   "auth.getclue.com",
    apiBase:      "https://api.getclue.com/v3/user",
    redirectUri:  window.location.origin + "/callback",
    scopes:       "openid email profile",
  };

  // ---------- DOM ----------
  var el = {
    loading:   document.getElementById("loading"),
    prompt:    document.getElementById("prompt"),
    email:     document.getElementById("email"),
    signout:   document.getElementById("signout"),
    userCode:  document.getElementById("userCode"),
    authorize: document.getElementById("authorize"),
    msg:       document.getElementById("msg"),
  };

  // ---------- helpers ----------
  function show(node) { node.classList.remove("hidden"); }
  function hide(node) { node.classList.add("hidden"); }
  function setMsg(text, kind) {
    el.msg.textContent = text;
    el.msg.className = "msg " + (kind || "");
    show(el.msg);
  }
  function clearMsg() { el.msg.className = "msg hidden"; el.msg.textContent = ""; }

  function randB64Url(byteLen) {
    var a = new Uint8Array(byteLen);
    crypto.getRandomValues(a);
    return base64UrlEncode(a);
  }
  function base64UrlEncode(bytes) {
    var s = btoa(String.fromCharCode.apply(null, bytes));
    return s.replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
  }
  async function sha256Url(input) {
    var enc = new TextEncoder().encode(input);
    var hash = await crypto.subtle.digest("SHA-256", enc);
    return base64UrlEncode(new Uint8Array(hash));
  }
  function decodeJwtClaims(jwt) {
    try {
      var parts = jwt.split(".");
      if (parts.length !== 3) return null;
      var pad = parts[1].replace(/-/g, "+").replace(/_/g, "/");
      while (pad.length % 4) pad += "=";
      return JSON.parse(atob(pad));
    } catch (e) { return null; }
  }

  // ---------- token storage (sessionStorage; cleared on tab close) ----------
  var TOKENS_KEY = "clue-cli-auth.tokens";
  function loadTokens() {
    try { return JSON.parse(sessionStorage.getItem(TOKENS_KEY) || "null"); }
    catch (e) { return null; }
  }
  function saveTokens(t) { sessionStorage.setItem(TOKENS_KEY, JSON.stringify(t)); }
  function clearTokens() { sessionStorage.removeItem(TOKENS_KEY); }

  // ---------- step 1: bootstrap ----------
  async function bootstrap() {
    var url = new URL(window.location.href);
    var code = url.searchParams.get("code");
    var prefilledCode = url.searchParams.get("user_code");

    if (code) {
      // We came back from Cognito with an auth code; exchange it.
      var savedState = sessionStorage.getItem("clue-cli-auth.state");
      var savedVerifier = sessionStorage.getItem("clue-cli-auth.verifier");
      var returnedState = url.searchParams.get("state");
      if (!savedState || savedState !== returnedState) {
        showError("Login response could not be verified (state mismatch). Please refresh and try again.");
        return;
      }
      try {
        var tokens = await exchangeAuthCode(code, savedVerifier);
        saveTokens(tokens);
        sessionStorage.removeItem("clue-cli-auth.state");
        sessionStorage.removeItem("clue-cli-auth.verifier");
        // Strip URL params so a refresh doesn't re-trigger.
        history.replaceState({}, document.title, "/");
        showPrompt(prefilledCode);
      } catch (e) {
        showError("Could not complete login: " + e.message);
      }
      return;
    }

    var existing = loadTokens();
    if (existing && existing.id_token) {
      var claims = decodeJwtClaims(existing.id_token) || {};
      if (claims.exp && claims.exp * 1000 > Date.now()) {
        showPrompt(prefilledCode);
        return;
      }
    }

    // No tokens, no code. Start the Cognito Hosted UI dance.
    startLogin();
  }

  // ---------- step 2: Cognito login (PKCE) ----------
  async function startLogin() {
    var verifier = randB64Url(64);
    var challenge = await sha256Url(verifier);
    var state = randB64Url(24);
    sessionStorage.setItem("clue-cli-auth.verifier", verifier);
    sessionStorage.setItem("clue-cli-auth.state", state);

    var p = new URLSearchParams({
      response_type: "code",
      client_id: CFG.clientId,
      redirect_uri: CFG.redirectUri,
      scope: CFG.scopes,
      state: state,
      code_challenge: challenge,
      code_challenge_method: "S256",
    });
    window.location.href = "https://" + CFG.authDomain + "/oauth2/authorize?" + p.toString();
  }

  async function exchangeAuthCode(code, verifier) {
    var body = new URLSearchParams({
      grant_type:    "authorization_code",
      client_id:     CFG.clientId,
      code:          code,
      redirect_uri:  CFG.redirectUri,
      code_verifier: verifier,
    });
    var resp = await fetch("https://" + CFG.authDomain + "/oauth2/token", {
      method: "POST",
      headers: { "Content-Type": "application/x-www-form-urlencoded" },
      body: body.toString(),
    });
    var raw = await resp.text();
    if (!resp.ok) {
      throw new Error("Cognito returned " + resp.status + ": " + raw);
    }
    var t = JSON.parse(raw);
    if (!t.id_token) throw new Error("token response missing id_token");
    return t;
  }

  // ---------- step 3: the device-code prompt ----------
  function showPrompt(prefilledCode) {
    var tokens = loadTokens();
    var claims = decodeJwtClaims(tokens.id_token) || {};
    el.email.textContent = claims.email || claims["cognito:username"] || claims.phone_number || "(unknown)";
    if (prefilledCode) el.userCode.value = prefilledCode.toUpperCase();

    hide(el.loading);
    show(el.prompt);
    el.userCode.focus();
  }

  function showError(msg) {
    hide(el.loading);
    show(el.prompt);
    setMsg(msg, "error");
  }

  // ---------- step 4: authorize the CLI device ----------
  async function authorizeDevice() {
    clearMsg();
    var raw = el.userCode.value.trim().toUpperCase().replace(/\s+/g, "");
    if (raw.length < 8) {
      setMsg("Code must be at least 8 characters.", "error");
      return;
    }
    var tokens = loadTokens();
    if (!tokens || !tokens.id_token) {
      setMsg("Session expired. Refresh the page to sign in again.", "error");
      return;
    }
    el.authorize.disabled = true;
    el.authorize.innerHTML = '<span class="spinner"></span>Authorizing…';
    try {
      var resp = await fetch(CFG.apiBase + "/cli/device/verify", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "Authorization": "Bearer " + tokens.id_token,
        },
        body: JSON.stringify({
          user_code:     raw,
          id_token:      tokens.id_token,
          access_token:  tokens.access_token,
          refresh_token: tokens.refresh_token,
          token_type:    tokens.token_type || "Bearer",
          expires_in:    tokens.expires_in,
        }),
      });
      var body = {};
      try { body = await resp.json(); } catch (_) {}
      if (!resp.ok) {
        var msg = (body.error && body.error.message) || ("HTTP " + resp.status);
        setMsg(msg, "error");
        return;
      }
      setMsg("All set! You can close this tab and return to your terminal.", "success");
      el.userCode.disabled = true;
      clearTokens();
      el.authorize.textContent = "Authorized ✓";
      // leave the button disabled
    } catch (e) {
      setMsg("Could not contact server: " + e.message, "error");
    } finally {
      el.authorize.innerHTML = "Authorize this device";
      // re-enable only if there was an error (success disabled above)
      if (!el.userCode.disabled) el.authorize.disabled = false;
    }
  }

  // ---------- wiring ----------
  el.authorize.addEventListener("click", authorizeDevice);
  el.userCode.addEventListener("keydown", function (e) {
    if (e.key === "Enter") authorizeDevice();
  });
  el.signout.addEventListener("click", function (e) {
    e.preventDefault();
    clearTokens();
    sessionStorage.removeItem("clue-cli-auth.state");
    sessionStorage.removeItem("clue-cli-auth.verifier");
    var p = new URLSearchParams({
      client_id: CFG.clientId,
      logout_uri: window.location.origin + "/",
    });
    window.location.href = "https://" + CFG.authDomain + "/logout?" + p.toString();
  });

  bootstrap();
})();
