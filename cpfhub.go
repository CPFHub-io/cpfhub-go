// Package cpfhub is the official Go client for the CPFHub.io Brazilian CPF API.
//
//   - Lookup: Consulta Simples, GET /cpf/{cpf}. Name, gender and birth date. 1 credit per CPF found.
//   - LookupRealtime: Consulta em Tempo Real at Receita Federal, POST /cpf/realtime.
//     Situação cadastral, death year and proof. 1.5 credits, only on HTTP 200.
//   - BulkSubmit / BulkStatus / BulkWait: POST /cpf/bulk (up to 10,000 CPFs) and GET /cpf/bulk/{jobId}.
//   - Quota: GET /quota. Free.
//
// Base URL https://api.cpfhub.io, header x-api-key. No external dependencies.
// Docs: https://www.cpfhub.io/documentacao
package cpfhub

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	// BaseURL is the CPFHub.io API base URL (no version prefix).
	BaseURL = "https://api.cpfhub.io"
	// DefaultTimeout applies to Lookup, Quota and bulk calls.
	DefaultTimeout = 30 * time.Second
	// DefaultRealtimeTimeout applies to LookupRealtime. It can take tens of seconds.
	DefaultRealtimeTimeout = 60 * time.Second
	// MaxBulkCPFs is the maximum number of CPFs per BulkSubmit call.
	MaxBulkCPFs = 10000
)

// Sentinel errors. API errors are *APIError values that match these with errors.Is.
var (
	ErrInvalidCPF       = errors.New("invalid CPF format")
	ErrInvalidBirthDate = errors.New("invalid birth date: use DD/MM/AAAA")
	ErrBadRequest       = errors.New("bad request")
	ErrUnauthorized     = errors.New("invalid or missing API key")
	ErrForbidden        = errors.New("forbidden: out of credits or account inactive")
	ErrNotFound         = errors.New("CPF not found")
	ErrUnprocessable    = errors.New("unprocessable: wrong check digit or rejected by Receita Federal")
	ErrRateLimited      = errors.New("rate limit exceeded")
	ErrInternalError    = errors.New("server error")
	ErrTimeout          = errors.New("request timed out")
)

// APIError is returned for any non-2xx response.
type APIError struct {
	StatusCode int
	// Message from the API (Portuguese). Branch on StatusCode, not on the text.
	Message string
	// RetryAfter is set on 429 from the Retry-After header.
	RetryAfter time.Duration
	Body       []byte
}

func (e *APIError) Error() string {
	return fmt.Sprintf("cpfhub: HTTP %d: %s", e.StatusCode, e.Message)
}

// Is lets errors.Is(err, cpfhub.ErrNotFound) and friends work.
func (e *APIError) Is(target error) bool {
	switch e.StatusCode {
	case http.StatusBadRequest:
		return target == ErrBadRequest || target == ErrInvalidCPF
	case http.StatusUnauthorized:
		return target == ErrUnauthorized
	case http.StatusForbidden:
		return target == ErrForbidden
	case http.StatusNotFound:
		return target == ErrNotFound
	case http.StatusUnprocessableEntity:
		return target == ErrUnprocessable
	case http.StatusTooManyRequests:
		return target == ErrRateLimited
	}
	return e.StatusCode >= 500 && target == ErrInternalError
}

// Response is the Consulta Simples result (GET /cpf/{cpf}).
type Response struct {
	CPF       string `json:"cpf"`
	Name      string `json:"name"`
	NameUpper string `json:"nameUpper"`
	Gender    string `json:"gender"` // "M", "F" or "" when not available
	// BirthDate, Day, Month and Year are "" and 0 when the birth date is not available.
	// BirthDateWarning is then "birth_date_unavailable".
	BirthDate        string `json:"birthDate"`
	Day              int    `json:"day"`
	Month            int    `json:"month"`
	Year             int    `json:"year"`
	BirthDateWarning string `json:"birthDateWarning,omitempty"`
}

// Person is an alias of Response.
type Person = Response

// RealtimeResult is the Consulta em Tempo Real result (POST /cpf/realtime).
type RealtimeResult struct {
	CPF       string `json:"cpf"`
	Name      string `json:"name"`
	BirthDate string `json:"birthDate"`
	// DeathYear is always present in the API response: a year or null (nil here).
	// nil is NOT proof of life.
	DeathYear *int `json:"deathYear"`
	// Situation: REGULAR, PENDENTE DE REGULARIZAÇÃO, SUSPENSA, CANCELADA, NULA or TITULAR FALECIDO.
	Situation    string `json:"situation"`
	EmissionDate string `json:"emissionDate,omitempty"`
	EmissionTime string `json:"emissionTime,omitempty"`
	ControlCode  string `json:"controlCode,omitempty"`
	// ValidationURL is the Receita Federal verification link.
	ValidationURL string `json:"validationUrl,omitempty"`
	// ValidationHTMLURL is the proof page stored by CPFHub.io. Public link to personal data: keep it server-side.
	ValidationHTMLURL string `json:"validationHtmlUrl,omitempty"`
}

// Quota is the GET /quota result.
type Quota struct {
	Plan             string  `json:"plan"`
	RemainingCredits int     `json:"remainingCredits"`
	UsedCredits      float64 `json:"usedCredits"`
	BillingStatus    string  `json:"billingStatus"`
	UserID           string  `json:"userId"`
	Email            string  `json:"email"`
}

// BulkOptions are optional fields for BulkSubmit.
type BulkOptions struct {
	FileName string
	Format   string
}

// BulkJob is the POST /cpf/bulk result (HTTP 202).
type BulkJob struct {
	JobID        string `json:"jobId"`
	Status       string `json:"status"`
	TotalRecords int    `json:"totalRecords"`
	Invalid      int    `json:"invalid"`
}

// BulkResultItem is one CPF in BulkStatus.CPFs.
type BulkResultItem struct {
	CPF       string  `json:"cpf"`
	Found     bool    `json:"found"`
	Name      *string `json:"name"`
	NameUpper *string `json:"nameUpper"`
	Gender    *string `json:"gender"`
	BirthDate *string `json:"birthDate"`
	Day       *int    `json:"day"`
	Month     *int    `json:"month"`
	Year      *int    `json:"year"`
}

// BulkStatus is the GET /cpf/bulk/{jobId} result.
type BulkStatus struct {
	ID           string           `json:"id"`
	Status       string           `json:"status"` // processing, done or failed
	FileName     *string          `json:"file_name"`
	Format       *string          `json:"format"`
	TotalRecords int              `json:"total_records"`
	Processed    int              `json:"processed"`
	Found        int              `json:"found"`
	NotFound     int              `json:"not_found"`
	Skipped      int              `json:"skipped"`
	Error        *string          `json:"error"`
	CreatedAt    string           `json:"created_at"`
	UpdatedAt    string           `json:"updated_at"`
	CPFs         []BulkResultItem `json:"cpfs"`
}

// Finished reports whether the job is done or failed.
func (s *BulkStatus) Finished() bool { return s.Status == "done" || s.Status == "failed" }

// Client is the CPFHub API client. Create it with New.
type Client struct {
	APIKey     string
	HTTPClient *http.Client
	// BaseURL defaults to https://api.cpfhub.io.
	BaseURL string
	// Timeout for Lookup, Quota and bulk calls (default 30s).
	Timeout time.Duration
	// RealtimeTimeout for LookupRealtime (default 60s).
	RealtimeTimeout time.Duration
}

// Option configures a Client.
type Option func(*Client)

// WithHTTPClient sets a custom *http.Client.
func WithHTTPClient(h *http.Client) Option { return func(c *Client) { c.HTTPClient = h } }

// WithBaseURL overrides the API base URL.
func WithBaseURL(u string) Option { return func(c *Client) { c.BaseURL = u } }

// WithTimeout sets the timeout for Lookup, Quota and bulk calls.
func WithTimeout(d time.Duration) Option { return func(c *Client) { c.Timeout = d } }

// WithRealtimeTimeout sets the timeout for LookupRealtime (keep it at 60s or more).
func WithRealtimeTimeout(d time.Duration) Option { return func(c *Client) { c.RealtimeTimeout = d } }

// New creates a client. Get a free API key at https://app.cpfhub.io.
func New(apiKey string, opts ...Option) *Client {
	c := &Client{
		APIKey:          apiKey,
		HTTPClient:      &http.Client{},
		BaseURL:         BaseURL,
		Timeout:         DefaultTimeout,
		RealtimeTimeout: DefaultRealtimeTimeout,
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

var nonDigits = regexp.MustCompile(`\D`)

// NormalizeCPF strips the mask and checks for 11 digits.
func NormalizeCPF(cpf string) (string, error) {
	d := nonDigits.ReplaceAllString(cpf, "")
	if len(d) != 11 {
		return "", ErrInvalidCPF
	}
	return d, nil
}

// IsValidCPF checks the CPF check digits locally (no API call, no credit).
func IsValidCPF(cpf string) bool {
	d := nonDigits.ReplaceAllString(cpf, "")
	if len(d) != 11 || strings.Count(d, d[:1]) == 11 {
		return false
	}
	for _, n := range []int{9, 10} {
		sum := 0
		for i := 0; i < n; i++ {
			sum += int(d[i]-'0') * (n + 1 - i)
		}
		r := (sum * 10) % 11
		if r == 10 {
			r = 0
		}
		if r != int(d[n]-'0') {
			return false
		}
	}
	return true
}

var (
	brDate  = regexp.MustCompile(`^(\d{2})/?(\d{2})/?(\d{4})$`)
	isoDate = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})$`)
)

// NormalizeBirthDate accepts DD/MM/AAAA, DDMMAAAA or AAAA-MM-DD and returns DD/MM/AAAA.
func NormalizeBirthDate(s string) (string, error) {
	s = strings.TrimSpace(s)
	if m := brDate.FindStringSubmatch(s); m != nil {
		return m[1] + "/" + m[2] + "/" + m[3], nil
	}
	if m := isoDate.FindStringSubmatch(s); m != nil {
		return m[3] + "/" + m[2] + "/" + m[1], nil
	}
	return "", ErrInvalidBirthDate
}

// Lookup runs the Consulta Simples (GET /cpf/{cpf}): name, gender and birth date.
// 1 credit when found; ErrNotFound (404) is free.
func (c *Client) Lookup(ctx context.Context, cpf string) (*Response, error) {
	d, err := NormalizeCPF(cpf)
	if err != nil {
		return nil, err
	}
	var out Response
	if err := c.do(ctx, http.MethodGet, "/cpf/"+d, nil, c.Timeout, false, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// LookupRealtime runs the Consulta em Tempo Real at Receita Federal (POST /cpf/realtime).
// Default timeout 60s. 1.5 credits, only on HTTP 200.
// It is never retried automatically: the POST is not idempotent. After ErrTimeout, the call may
// have completed and been billed, so check Quota before trying again.
func (c *Client) LookupRealtime(ctx context.Context, cpf, birthDate string) (*RealtimeResult, error) {
	d, err := NormalizeCPF(cpf)
	if err != nil {
		return nil, err
	}
	bd, err := NormalizeBirthDate(birthDate)
	if err != nil {
		return nil, err
	}
	var out RealtimeResult
	body := map[string]string{"cpf": d, "birthDate": bd}
	if err := c.do(ctx, http.MethodPost, "/cpf/realtime", body, c.RealtimeTimeout, true, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Quota returns the plan and credits (GET /quota). Free.
func (c *Client) Quota(ctx context.Context) (*Quota, error) {
	var out Quota
	if err := c.do(ctx, http.MethodGet, "/quota", nil, c.Timeout, false, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BulkSubmit queues up to 10,000 CPFs (POST /cpf/bulk). Simple lookup, 1 credit per CPF found. Not idempotent.
func (c *Client) BulkSubmit(ctx context.Context, cpfs []string, opts *BulkOptions) (*BulkJob, error) {
	if len(cpfs) == 0 {
		return nil, fmt.Errorf("cpfhub: cpfs must not be empty")
	}
	if len(cpfs) > MaxBulkCPFs {
		return nil, fmt.Errorf("cpfhub: at most %d CPFs per bulk request", MaxBulkCPFs)
	}
	body := map[string]interface{}{"cpfs": cpfs}
	if opts != nil {
		if opts.FileName != "" {
			body["fileName"] = opts.FileName
		}
		if opts.Format != "" {
			body["format"] = opts.Format
		}
	}
	var out BulkJob
	if err := c.do(ctx, http.MethodPost, "/cpf/bulk", body, c.Timeout, false, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BulkStatus returns progress and results of a bulk job (GET /cpf/bulk/{jobId}). Free.
func (c *Client) BulkStatus(ctx context.Context, jobID string) (*BulkStatus, error) {
	if jobID == "" {
		return nil, fmt.Errorf("cpfhub: jobID is required")
	}
	var out BulkStatus
	if err := c.do(ctx, http.MethodGet, "/cpf/bulk/"+url.PathEscape(jobID), nil, c.Timeout, false, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BulkWait polls BulkStatus every interval (default 2s) until the job is done or failed,
// or until ctx is cancelled.
func (c *Client) BulkWait(ctx context.Context, jobID string, interval time.Duration) (*BulkStatus, error) {
	if interval <= 0 {
		interval = 2 * time.Second
	}
	for {
		s, err := c.BulkStatus(ctx, jobID)
		if err != nil {
			return nil, err
		}
		if s.Finished() {
			return s, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(interval):
		}
	}
}

type envelope struct {
	Data json.RawMessage `json:"data"`
}

func (c *Client) do(ctx context.Context, method, path string, body interface{}, timeout time.Duration, realtime bool, out interface{}) error {
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rdr = bytes.NewReader(b)
	}
	base := c.BaseURL
	if base == "" {
		base = BaseURL
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(base, "/")+path, rdr)
	if err != nil {
		return withoutURL(err)
	}
	req.Header.Set("x-api-key", c.APIKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "cpfhub-go/"+Version)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	hc := c.HTTPClient
	if hc == nil {
		hc = http.DefaultClient
	}
	// Never follow redirects: net/http would resend x-api-key to the other host.
	noRedirect := *hc
	noRedirect.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	requestError := func(err error) error {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			if realtime {
				return fmt.Errorf("%w: real-time lookup did not finish in %s; it may have completed and been billed, do not retry blindly (check Quota first)", ErrTimeout, timeout)
			}
			return fmt.Errorf("%w after %s", ErrTimeout, timeout)
		}
		return withoutURL(err)
	}
	resp, err := noRedirect.Do(req)
	if err != nil {
		return requestError(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return requestError(err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return newAPIError(resp, raw)
	}
	var env envelope
	if err := json.Unmarshal(raw, &env); err == nil && len(env.Data) > 0 && string(env.Data) != "null" {
		return json.Unmarshal(env.Data, out)
	}
	return json.Unmarshal(raw, out)
}

// withoutURL keeps the cause and drops the request URL, which contains the CPF.
func withoutURL(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return fmt.Errorf("cpfhub: request failed: %w", ue.Err)
	}
	return err
}

func newAPIError(resp *http.Response, raw []byte) *APIError {
	e := &APIError{StatusCode: resp.StatusCode, Body: raw, Message: errorMessage(raw, resp.StatusCode)}
	if ra := resp.Header.Get("Retry-After"); ra != "" {
		if secs, err := strconv.Atoi(strings.TrimSpace(ra)); err == nil {
			e.RetryAfter = time.Duration(secs) * time.Second
		} else if t, err := http.ParseTime(ra); err == nil {
			e.RetryAfter = time.Until(t)
		}
	}
	return e
}

// errorMessage reads both API error formats: {"error":{"message":"..."}} and {"error":"..."}.
func errorMessage(raw []byte, status int) string {
	var b struct {
		Error   json.RawMessage `json:"error"`
		Message string          `json:"message"`
	}
	if json.Unmarshal(raw, &b) == nil {
		var obj struct {
			Message string `json:"message"`
		}
		if len(b.Error) > 0 && json.Unmarshal(b.Error, &obj) == nil && obj.Message != "" {
			return obj.Message
		}
		if b.Message != "" {
			return b.Message
		}
		var s string
		if len(b.Error) > 0 && json.Unmarshal(b.Error, &s) == nil && s != "" {
			return s
		}
	}
	return fmt.Sprintf("CPFHub API returned HTTP %d", status)
}
