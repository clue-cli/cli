package cluesdk

import "time"

// --- envelopes ---

// Pagination is the page metadata returned with every list endpoint.
type Pagination struct {
	Page     int  `json:"page"`
	PageSize int  `json:"pageSize"`
	Total    int  `json:"total"`
	HasNext  bool `json:"hasNext"`
}

// listEnvelope is the on-wire shape for /cli/v1/* list responses.
type listEnvelope[T any] struct {
	Data       []T        `json:"data"`
	Pagination Pagination `json:"pagination"`
	RequestID  string     `json:"requestId"`
}

// itemEnvelope is the on-wire shape for /cli/v1/* single-resource responses.
type itemEnvelope[T any] struct {
	Data      T      `json:"data"`
	RequestID string `json:"requestId"`
}

// errorEnvelope is the on-wire shape for /cli/v1/* errors.
type errorEnvelope struct {
	Error struct {
		Code    string         `json:"code"`
		Message string         `json:"message"`
		Details map[string]any `json:"details,omitempty"`
	} `json:"error"`
	RequestID string `json:"requestId"`
}

// --- domain types ---

// Me is the payload of GET /cli/v1/me.
type Me struct {
	User struct {
		ID          int    `json:"id"`
		PhoneNumber string `json:"phoneNumber"`
		Email       string `json:"email"`
		FirstName   string `json:"firstName"`
		LastName    string `json:"lastName"`
		Role        string `json:"role"`
		JobTitle    string `json:"jobTitle"`
		Language    string `json:"language"`
		Status      string `json:"status"`
	} `json:"user"`
	Organization struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"organization"`
	Session struct {
		Source string `json:"source"`
	} `json:"session"`
}

// Asset is the payload row for GET /cli/v1/assets.
type Asset struct {
	ID                int        `json:"id"`
	Name              string     `json:"name"`
	SerialNumber      string     `json:"serialNumber"`
	Make              string     `json:"make"`
	Model             string     `json:"model"`
	Year              int        `json:"year"`
	AssetType         string     `json:"assetType"`
	Ownership         string     `json:"ownership"`
	OperationalStatus string     `json:"operationalStatus"`
	HourMeter         float64    `json:"hourMeter"`
	Odometer          float64    `json:"odometer"`
	CurrentProjectID  int        `json:"currentProjectId"`
	SubOrganizationID int        `json:"subOrganizationId"`
	LastSeenLat       float64    `json:"lastSeenLat"`
	LastSeenLong      float64    `json:"lastSeenLong"`
	LastSeenUTC       *time.Time `json:"lastSeenUtc,omitempty"`
}

// AssetsListParams is the query-param block for ListAssets.
type AssetsListParams struct {
	Page     int // 1-based; 0 means default (1)
	PageSize int // 1..1000; 0 means default (100)
}

// --- errors ---

// APIError is what every cluesdk call returns when the server responded with
// a non-2xx in the stable error envelope. Callers can type-assert to switch
// on Code for stable handling.
type APIError struct {
	HTTPStatus int
	Code       string
	Message    string
	Details    map[string]any
	RequestID  string
}

func (e *APIError) Error() string {
	if e.RequestID != "" {
		return e.Code + ": " + e.Message + " [request " + e.RequestID + "]"
	}
	return e.Code + ": " + e.Message
}

// Stable error codes mirrored from the OpenAPI spec.
const (
	ErrUnauthenticated = "UNAUTHENTICATED"
	ErrForbidden       = "FORBIDDEN"
	ErrNotFound        = "NOT_FOUND"
	ErrInvalidParam    = "INVALID_PARAM"
	ErrRateLimited     = "RATE_LIMITED"
	ErrConflict        = "CONFLICT"
	ErrInternal        = "INTERNAL"
)
