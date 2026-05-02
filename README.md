# cpfhub-go: Go SDK for CPFHub.io

🇺🇸 **English** | [🇧🇷 Português](#português)

**Official Go SDK for [CPFHub.io](https://cpfhub.io) — Brazilian CPF Lookup API**

[![Go Reference](https://pkg.go.dev/badge/github.com/cpfhub/cpfhub-go.svg)](https://pkg.go.dev/github.com/cpfhub/cpfhub-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)

---

## What is CPFHub.io?

CPFHub.io is a REST API that returns name, gender, and date of birth from any Brazilian CPF number — in ~300ms, with 99.9% uptime and full LGPD compliance.

**10M+ CPFs queried · 1,300+ active companies · 99.9% uptime**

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

## curl Example

```bash
curl -X GET "https://api.cpfhub.io/cpf/12345678909" \
  -H "x-api-key: YOUR_API_KEY"
```

**Response:**

```json
{
  "success": true,
  "data": {
    "cpf": "12345678909",
    "name": "Fulano de Tal",
    "nameUpper": "FULANO DE TAL",
    "gender": "M",
    "birthDate": "15/06/1990",
    "day": 15,
    "month": 6,
    "year": 1990
  }
}
```

---

## API Reference

### `cpfhub.NewClient(apiKey string, opts ...Option) *Client`

| Option | Default | Description |
|--------|---------|-------------|
| `WithTimeout(d time.Duration)` | `10s` | Request timeout |
| `WithBaseURL(url string)` | `https://api.cpfhub.io` | API base URL |
| `WithHTTPClient(c *http.Client)` | default | Custom HTTP client |

### `client.Lookup(ctx context.Context, cpf string) (*CPFResult, error)`

Looks up a CPF and returns the associated identity data.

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

- [simple_lookup.go](examples/simple_lookup.go)
- [real_world_onboarding.go](examples/real_world_onboarding.go)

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
- [MCP Server (AI Agents)](https://github.com/cpfhub/cpfhub-mcp)

---

## License

MIT © [CPFHub.io](https://cpfhub.io)

---

# Português

[🇺🇸 English](#cpfhub-go-go-sdk-for-cpfhubio) | 🇧🇷 **Português**

**SDK Go oficial para [CPFHub.io](https://cpfhub.io) — API de Consulta de CPF Brasileiro**

---

## O que é o CPFHub.io?

O CPFHub.io é uma API REST que retorna nome, gênero e data de nascimento de qualquer CPF brasileiro — em ~300ms, com 99,9% de uptime e total conformidade com a LGPD.

**10M+ CPFs consultados · 1.300+ empresas ativas · 99,9% uptime**

---

## Instalação

```bash
go get github.com/cpfhub/cpfhub-go
```

---

## Início Rápido

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/cpfhub/cpfhub-go"
)

func main() {
    client := cpfhub.NewClient("SUA_CHAVE_DE_API")

    result, err := client.Lookup(context.Background(), "00000000000")
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(result.Name)      // "Fulano de Tal"
    fmt.Println(result.Gender)    // "M"
    fmt.Println(result.BirthDate) // "15/06/1990"
}
```

Obtenha sua chave de API gratuita em [app.cpfhub.io](https://app.cpfhub.io) — sem cartão de crédito.

---

## Exemplo curl

```bash
curl -X GET "https://api.cpfhub.io/cpf/12345678909" \
  -H "x-api-key: SUA_CHAVE_DE_API"
```

**Resposta:**

```json
{
  "success": true,
  "data": {
    "cpf": "12345678909",
    "name": "Fulano de Tal",
    "nameUpper": "FULANO DE TAL",
    "gender": "M",
    "birthDate": "15/06/1990",
    "day": 15,
    "month": 6,
    "year": 1990
  }
}
```

---

## Referência da API

### `cpfhub.NewClient(apiKey string, opts ...Option) *Client`

| Opção | Padrão | Descrição |
|-------|--------|-----------|
| `WithTimeout(d time.Duration)` | `10s` | Timeout da requisição |
| `WithBaseURL(url string)` | `https://api.cpfhub.io` | URL base da API |
| `WithHTTPClient(c *http.Client)` | padrão | Cliente HTTP personalizado |

### `client.Lookup(ctx context.Context, cpf string) (*CPFResult, error)`

Consulta um CPF e retorna os dados de identidade associados.

Aceita CPF com ou sem formatação (`000.000.000-00` ou `00000000000`).

#### Campos de `CPFResult`

```go
type CPFResult struct {
    CPF       string // CPF (apenas dígitos)
    Name      string // Nome completo — "Fulano de Tal"
    NameUpper string // Nome completo em maiúsculas
    Gender    string // "M" ou "F"
    BirthDate string // Data de nascimento — "DD/MM/YYYY"
    Day       int    // Dia de nascimento
    Month     int    // Mês de nascimento
    Year      int    // Ano de nascimento
}
```

---

## Tratamento de Erros

```go
result, err := client.Lookup(ctx, "00000000000")
if err != nil {
    var cpfErr *cpfhub.Error
    if errors.As(err, &cpfErr) {
        fmt.Printf("Erro CPFHub %d: %s\n", cpfErr.StatusCode, cpfErr.Message)
        // 400 — Formato de CPF inválido
        // 401 — Chave de API inválida ou ausente
        // 404 — CPF não encontrado
        // 429 — Limite de requisições excedido
        // 500 — Erro no servidor
        // 503 — Serviço temporariamente indisponível
    }
    log.Fatal(err)
}
```

---

## Exemplos

Veja o diretório `examples/` para exemplos de uso:

- [simple_lookup.go](examples/simple_lookup.go)
- [real_world_onboarding.go](examples/real_world_onboarding.go)

### Servidor HTTP padrão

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

### Com timeout

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

result, err := client.Lookup(ctx, "00000000000")
```

### Consultas concorrentes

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

## Limites de Requisição

| Plano | Limite |
|---|---|
| Gratuito | 1 requisição a cada 2 segundos · 50 requisições/mês |
| Pro | 1 requisição por segundo · 1.000 requisições/mês |
| Corporativo | Personalizado |

O SDK faz retry automático no erro `429` com backoff exponencial (até 3 tentativas).

---

## Planos e Preços

| Plano | Preço | Incluído | Extra |
|-------|-------|----------|-------|
| **Gratuito** | R$ 0/mês | 50 consultas | — |
| **Pro** | R$ 149/mês | 1.000 consultas | R$ 0,15/consulta |
| **Corporativo** | Personalizado | Personalizado | Personalizado |

[Ver preços completos em cpfhub.io →](https://cpfhub.io#pricing)

---

## Requisitos

- Go 1.21+

---

## Links

- [Documentação](https://cpfhub.io/documentacao)
- [Dashboard](https://app.cpfhub.io)
- [pkg.go.dev](https://pkg.go.dev/github.com/cpfhub/cpfhub-go)
- [Página de Status](https://app.cpfhub.io/status)
- [Conformidade LGPD](https://cpfhub.io/lgpd)
- [Especificação OpenAPI](https://github.com/cpfhub/cpfhub-openapi/blob/main/openapi.yaml)
- [Servidor MCP (Agentes de IA)](https://github.com/cpfhub/cpfhub-mcp)

---

## Licença

MIT © [CPFHub.io](https://cpfhub.io)
