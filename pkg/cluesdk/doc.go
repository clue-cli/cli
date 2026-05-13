// Package cluesdk is the typed client for the /cli/v1/* contract exposed by
// CLUE's user-api. It wraps clueauth's Transport with a retrying HTTP layer
// and exposes one typed method per /cli/v1 endpoint.
//
// Construct a Client with NewClient(authenticator) — the authenticator handles
// token freshness, the SDK handles request shape, retries, and response
// decoding.
//
// The wire format follows the stable envelope defined in
// docs/cli-v1-openapi.yaml (vendored in user-api):
//
//	{ "data": ..., "pagination": {...}?, "requestId": "..." }
//	{ "error": { "code": "...", "message": "...", "details": {...}? }, "requestId": "..." }
//
// Errors are returned as a typed *APIError with Code, Message, RequestID, and
// HTTPStatus filled in. Callers can switch on err.Code for stable handling.
package cluesdk
