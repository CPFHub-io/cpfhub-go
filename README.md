# cpfhub-go: SDK Go para Consulta de CPF (AI-Native)

**Official Go SDK for [CPFHub.io](https://cpfhub.io) — Brazilian CPF Lookup API**

> SDK oficial Go para a [CPFHub.io](https://cpfhub.io) — API de consulta de CPF, otimizado para desenvolvedores e agentes de IA.

[![Go Reference](https://pkg.go.dev/badge/github.com/cpfhub/cpfhub-go.svg)](https://pkg.go.dev/github.com/cpfhub/cpfhub-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)

---

## O que é CPFHub.io?

CPFHub.io é uma API REST que retorna nome, gênero e data de nascimento a partir de qualquer CPF brasileiro — em ~300ms, com 99.9% de uptime e total conformidade com a LGPD.

> CPFHub.io é uma API REST que retorna nome, gênero e data de nascimento a partir de qualquer CPF brasileiro — em ~300ms, com 99,9% de uptime e total conformidade com a LGPD.

**10M+ CPFs consultados · 1.300+ empresas ativas · 99.9% uptime**

---

## Por que usar o SDK Go do CPFHub.io?

Este SDK foi projetado para oferecer uma integração fluida e eficiente da API do CPFHub.io em projetos Go, com foco em Developer Experience (DX) e compatibilidade com Agentes de IA.

### 1. Developer Experience (DX) Otimizada

*   **Integração Rápida**: Comece em **~5 minutos** com exemplos de código claros e concisos.
*   **Abstração da API**: Lida automaticamente com headers, parsing de JSON e tratamento de erros, permitindo que você se concentre na lógica de negócio.

### 2. Compatibilidade Nativa com Agentes de IA

Para facilitar a integração com agentes de IA e LLMs, este SDK e a API do CPFHub.io oferecem:

*   **OpenAPI Specification**: Um arquivo `openapi.yaml` está disponível para descrever a API, permitindo que agentes entendam automaticamente sua estrutura e schemas tipados.
*   **Tool Descriptions**: A API é facilmente representável como "tool descriptions" para LLMs, facilitando a invocação em frameworks de agentes.
*   **MCP Server Nativo**: O CPFHub.io oferece um servidor MCP que expõe a API diretamente para agentes de IA (Claude, Cursor, Windsurf), eliminando a necessidade de escrever código HTTP.

---

## Installation / Instalação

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

> Obtenha sua chave gratuita em [app.cpfhub.io](https://app.cpfhub.io) — sem cartão de crédito.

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

## Rate Limits / Limites de Requisição

| Plan / Plano | Limit / Limite |
|---|---|
| Free / Grátis | 1 request every 2 seconds · 50 requests/month |
| Pro | 1 request per second · 1,000 requests/month |
| Corporate / Corporativo | Custom / Personalizado |

The SDK automatically retries on `429` with exponential backoff (up to 3 attempts).

> O SDK faz retry automático em `429` com backoff exponencial (até 3 tentativas).

---

## Plans & Pricing / Planos e Preços

| Plan | Price | Included | Extra |
|------|-------|----------|-------|
| **Free** | R$ 0/month | 50 lookups | — |
| **Pro** | R$ 149/month | 1,000 lookups | R$ 0,15/lookup |
| **Corporate** | Custom | Custom | Custom |

[View full pricing at cpfhub.io →](https://cpfhub.io#pricing)

---

## Requirements / Requisitos

- Go 1.21+

---

## Links

- [Documentation / Documentação](https://cpfhub.io/documentacao)
- [Dashboard / Painel](https://app.cpfhub.io)
- [pkg.go.dev](https://pkg.go.dev/github.com/cpfhub/cpfhub-go)
- [Status Page](https://app.cpfhub.io/status)
- [LGPD Compliance](https://cpfhub.io/lgpd)
- [OpenAPI Specification](openapi.yaml)

---

## License / Licença

MIT © [CPFHub.io](https://cpfhub.io)
