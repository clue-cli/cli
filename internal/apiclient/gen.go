// Package apiclient contains the typed CLUE API client generated from the
// public OpenAPI spec at api/openapi.json. Do not edit client.gen.go by hand —
// regenerate with `go generate ./internal/apiclient/...` (or `make gen`).
package apiclient

//go:generate go tool oapi-codegen -config cfg.yaml ../../api/openapi.json
