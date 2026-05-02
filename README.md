# cpfhub-go: SDK for CPFHub.io

**Official Go SDK for [CPFHub.io](https://cpfhub.io) — Brazilian CPF Lookup API**

> Official SDK for [CPFHub.io](https://cpfhub.io) — CPF lookup API, optimized for developers and AI agents.

[![Go Reference](https://pkg.go.dev/badge/github.com/cpfhub/cpfhub-go.svg)](https://pkg.go.dev/github.com/cpfhub/cpfhub-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)

---

## What is CPFHub.io?

CPFHub.io is a REST API that returns name, gender, and date of birth from any Brazilian CPF number — in ~300ms, with 99.9% uptime and full LGPD compliance.

**10M+ CPFs queried · 1,300+ active companies · 99.9% uptime**

---

## Why use the CPFHub.io Go SDK?

This SDK is designed to offer a fluid and efficient integration of the CPFHub.io API into Go projects, focusing on Developer Experience (DX) and compatibility with AI Agents.

### 1. Optimized Developer Experience (DX)

*   **Fast Integration**: Get started in **~5 minutes** with clear and concise code examples.
*   **API Abstraction**: Automatically handles headers, JSON parsing, and error handling, allowing you to focus on business logic.

### 2. Native Compatibility with AI Agents

To facilitate integration with AI agents and LLMs, this SDK and the CPFHub.io API offer:

*   **OpenAPI Specification**: The official API specification is available at [cpfhub-openapi](https://github.com/cpfhub/cpfhub-openapi), allowing agents to automatically understand its structure and typed schemas.
*   **Tool Descriptions**: The API is easily representable as "tool descriptions" for LLMs, facilitating invocation in agent frameworks.
*   **Native MCP Server**: CPFHub.io offers an MCP server that exposes the API directly to AI agents (Claude, Cursor, Windsurf), eliminating the need to write HTTP code.

---

## Installation

```bash
go get github.com/cpfhub/cpfhub-go
```

---

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/cpfhub/cpfhub-go"
)

func main() {
    client := cpfhub.NewClient("YOUR_API_KEY")

    result, err := client.Lookup(context.Background(), "00000000000")
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(result.Name)      // "Fulano de Tal"
    fmt.Println(result.Gender)    // "M"
    fmt.Println(result.BirthDate) // "15/06/1990"
}
```

Get your free API key at [app.cpfhub.io](https://app.cpfhub.io) — no credit card required.

---

## API Reference

### `cpfhub.NewClient(apiKey string, opts ...Option) *Client`

| Option | Default | Description |
|--------|---------|-------------|
| `WithTimeout(d time.Duration)` | `10s` | Request timeout |
| `WithBaseURL(url string)` | `https://api.cpfhub.io` | API base URL |
| `WithHTTPClient(c *http.Client)` | default | Custom HTTP client |

### `client.Lookup(ctx context.Context, cpf string) (*CPFResult, error)`

Looks up a CPF and returns the associated data.

Accepts CPF with or without formatting (`000.000.000-00` or `00000000000`).

#### `CPFResult` fields

```go
type CPFResult struct {
    CPF       string // CPF number (digits only)
    Name      string // Full name — "Fulano de Tal"
    NameUpper string // Full name in uppercase
    Gender    string // "M" or "F"
    BirthDate string // Date of birth — "DD/MM/YYYY"
    Day       int    // Birth day
    Month     int    // Birth month
    Year      int    // Birth year
}
```

---

## Error Handling

```go
result, err := client.Lookup(ctx, "00000000000")
if err != nil {
    var cpfErr *cpfhub.Error
    if errors.As(err, &cpfErr) {
        fmt.Printf("CPFHub error %d: %s\n", cpfErr.StatusCode, cpfErr.Message)
        // 400 — Invalid CPF format
        // 401 — Invalid or missing API key
        // 404 — CPF not found
        // 429 — Rate limit exceeded
        // 500 — Server error
        // 503 — Service temporarily unavailable
    }
    log.Fatal(err)
}
```

---

## Examples

Check the `examples/` directory for sample usage:

*   [simple_lookup.go](examples/simple_lookup.go)
*   [real_world_onboarding.go](examples/real_world_onboarding.go)

### Standard HTTP server

```go
package main

import (
    "context"
    "encoding/json"
    "net/http"
    "os"

    "github.com/cpfhub/cpfhub-go"
)

func main() {
    client := cpfhub.NewClient(os.Getenv("CPFHUB_API_KEY"))

    http.HandleFunc("/cpf/", func(w http.ResponseWriter, r *http.Request) {
        cpf := r.URL.Path[len("/cpf/"):]
        result, err := client.Lookup(r.Context(), cpf)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(result)
    })

    http.ListenAndServe(":8080", nil)
}
```

### With timeout

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

result, err := client.Lookup(ctx, "00000000000")
```

### Concurrent lookups

```go
cpfs := []string{"00000000000", "11111111111", "22222222222"}
results := make(chan *cpfhub.CPFResult, len(cpfs))

for _, cpf := range cpfs {
    go func(c string) {
        result, err := client.Lookup(context.Background(), c)
        if err == nil {
            results <- result
        }
    }(cpf)
}
```

---

## Rate Limits

| Plan | Limit |
|---|---|
| Free | 1 request every 2 seconds · 50 requests/month |
| Pro | 1 request per second · 1,000 requests/month |
| Corporate | Custom |

The SDK automatically retries on `429` with exponential backoff (up to 3 attempts).

---

## Plans & Pricing

| Plan | Price | Included | Extra |
|------|-------|----------|-------|
| **Free** | R$ 0/month | 50 lookups | — |
| **Pro** | R$ 149/month | 1,000 lookups | R$ 0,15/lookup |
| **Corporate** | Custom | Custom | Custom |

[View full pricing at cpfhub.io →](https://cpfhub.io#pricing)

---

## Requirements

- Go 1.21+

---

## Links

- [Documentation](https://cpfhub.io/documentacao)
- [Dashboard](https://app.cpfhub.io)
- [pkg.go.dev](https://pkg.go.dev/github.com/cpfhub/cpfhub-go)
- [Status Page](https://app.cpfhub.io/status)
- [LGPD Compliance](https://cpfhub.io/lgpd)
- [OpenAPI Specification](https://github.com/cpfhub/cpfhub-openapi/blob/main/openapi.yaml)

---

## License

MIT © [CPFHub.io](https://cpfhub.io)
