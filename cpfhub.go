package cpfhub

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"time"
)

const (
	BaseURL = "https://api.cpfhub.io/v1"
)

var (
	ErrInvalidCPF    = errors.New("invalid CPF format")
	ErrUnauthorized  = errors.New("invalid or missing API key")
	ErrNotFound      = errors.New("CPF not found")
	ErrRateLimited   = errors.New("rate limit exceeded")
	ErrInternalError = errors.New("internal server error")
)

// Client is the CPFHub API client
type Client struct {
	APIKey     string
	HTTPClient *http.Client
}

// Response represents the identity data returned by the API
type Response struct {
	CPF       string `json:"cpf"`
	Name      string `json:"name"`
	NameUpper string `json:"nameUpper"`
	Gender    string `json:"gender"`
	BirthDate string `json:"birthDate"`
	Day       int    `json:"day"`
	Month     int    `json:"month"`
	Year      int    `json:"year"`
}

// New creates a new CPFHub client
func New(apiKey string) *Client {
	return &Client{
		APIKey: apiKey,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Lookup retrieves identity information for a given CPF
func (c *Client) Lookup(ctx context.Context, cpf string) (*Response, error) {
	// Clean CPF: remove non-digits
	re := regexp.MustCompile(`\D`)
	cleanCPF := re.ReplaceAllString(cpf, "")

	if len(cleanCPF) != 11 {
		return nil, ErrInvalidCPF
	}

	url := fmt.Sprintf("%s/cpf/%s", BaseURL, cleanCPF)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "CPFHub-Go-SDK/"+Version)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		var result Response
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return nil, err
		}
		return &result, nil
	case http.StatusBadRequest:
		return nil, ErrInvalidCPF
	case http.StatusUnauthorized:
		return nil, ErrUnauthorized
	case http.StatusNotFound:
		return nil, ErrNotFound
	case http.StatusTooManyRequests:
		return nil, ErrRateLimited
	case http.StatusInternalServerError:
		return nil, ErrInternalError
	default:
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
}
