# CPFHub.io Go SDK: Brazilian CPF lookup API

🇺🇸 English · [🇧🇷 Português](#-português)

[![Go Reference](https://pkg.go.dev/badge/github.com/cpfhub/cpfhub-go.svg)](https://pkg.go.dev/github.com/cpfhub/cpfhub-go)
[![CI](https://github.com/CPFHub-io/cpfhub-go/actions/workflows/ci.yml/badge.svg)](https://github.com/CPFHub-io/cpfhub-go/actions)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Official Go client for [CPFHub.io](https://www.cpfhub.io), the Brazilian CPF lookup API:

- **Simple lookup** (`GET /cpf/{cpf}`): name, gender and birth date for a CPF. 1 credit per CPF found; not found is free.
- **Real-time Receita Federal check** (`POST /cpf/realtime`): situação cadastral (registration status), death year and official proof, straight from Receita Federal. 1.5 credits, only on success.
- **Bulk** (`POST /cpf/bulk`): up to 10,000 CPFs per job (simple lookup). **Quota** (`GET /quota`): credits and plan, free.

**10,000+ companies · 50M+ validations · Free plan: 50 credits/month, no credit card**

## Install

```bash
go get github.com/cpfhub/cpfhub-go@main
```

> **Version 1.1.0 is not tagged yet**, so the command above installs from `main`. Do not use `v1.0.0`: its calls fail.

Go 1.21+. Standard library only.

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/cpfhub/cpfhub-go"
)

func main() {
	client := cpfhub.New(os.Getenv("CPFHUB_API_KEY"))

	person, err := client.Lookup(context.Background(), "123.456.789-09")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(person.Name, person.Gender, person.BirthDate) // Fulano de Tal M 15/06/1990
}
```

## Real-time check at Receita Federal

```go
r, err := client.LookupRealtime(ctx, "12345678909", "15/06/1990") // also 15061990 or 1990-06-15
if err != nil {
	log.Fatal(err)
}
fmt.Println(r.Situation)        // "REGULAR"
fmt.Println(r.DeathYear == nil) // true: no death recorded (nil is NOT proof of life)
fmt.Println(r.ControlCode)      // optional proof field
```

| `situation` | Meaning |
|---|---|
| `REGULAR` | In good standing (the only status with no pending issues) |
| `PENDENTE DE REGULARIZAÇÃO` | Missing tax return or registration update |
| `SUSPENSA` | Incorrect or incomplete registration |
| `CANCELADA` | Registration closed |
| `NULA` | Annulled |
| `TITULAR FALECIDO` | Death recorded |

- The death year is always present: an integer or null. Null is **not** proof of life.
- Proof fields (emission date and time, control code, `validationUrl`, `validationHtmlUrl`) are optional. `validationHtmlUrl` is a public link to personal data: keep it server-side.
- The SDK uses a 60 s timeout for this call and **never retries automatically**. `422` (e.g. birth date mismatch), `429`, `502` and `503` are not billed. Never retry a `422` with the same data. For `429`, `502` and `503`, wait the `Retry-After` seconds, or 2, 4 and 8 seconds, and stop after 3 attempts. After a timeout, don't retry blindly: the POST is not idempotent and may already have been billed. Check the quota first.

## Bulk

```go
job, err := client.BulkSubmit(ctx, []string{"12345678909", "11144477735"}, &cpfhub.BulkOptions{FileName: "customers.csv"})
if err != nil {
	log.Fatal(err)
}
status, err := client.BulkWait(ctx, job.JobID, 5*time.Second) // polls GET /cpf/bulk/{jobId}
if err != nil {
	log.Fatal(err)
}
for _, row := range status.CPFs {
	fmt.Println(row.CPF, row.Found)
}

quota, err := client.Quota(ctx)
if err != nil {
	log.Fatal(err)
}
fmt.Println(quota.Plan, quota.RemainingCredits)
```

This SDK has no method for the real-time batch yet: call `POST /cpf/bulk/realtime` over HTTP.

## Errors

```go
_, err := client.Lookup(ctx, "12345678909")
var apiErr *cpfhub.APIError
switch {
case errors.Is(err, cpfhub.ErrNotFound):
	fmt.Println("not found (not billed)")
case errors.Is(err, cpfhub.ErrRateLimited) && errors.As(err, &apiErr):
	fmt.Println("retry in", apiErr.RetryAfter)
case errors.As(err, &apiErr):
	fmt.Println(apiErr.StatusCode, apiErr.Message)
case err != nil:
	log.Fatal(err) // network error, or cpfhub.ErrTimeout
}
```

Every API error exposes the HTTP status, the API message (Portuguese) and, on `429`, the `Retry-After` seconds. Branch on the status, not the text.

| Status | Error | Meaning | Billed? |
|---|---|---|---|
| 400 | `ErrBadRequest` | Invalid CPF or birth date | No |
| 401 | `ErrUnauthorized` | Missing or invalid API key | No |
| 403 | `ErrForbidden` | Out of credits (plan without overage, e.g. Free) or account inactive | No |
| 404 | `ErrNotFound` | CPF not found | No |
| 422 | `ErrUnprocessable` | Wrong check digit; on real time, Receita refused (e.g. birth date mismatch) | No |
| 429 | `ErrRateLimited` | Rate limit: by default 30/min for simple CPF and CNPJ lookups combined, and 5/min for real time. Also too many pending batches, or the same CPF looked up over and over. Wait `RetryAfter`; if it is over 60 seconds, stop and look for a loop | No |
| 5xx | `ErrInternalError` | Temporary failure (Receita Federal or credit check) | 502 and 503: no. 500 on a POST: maybe, check the quota |
| — | `ErrTimeout` | Timeout (real time: 60 s by default) | Maybe: check the quota, or whether the batch exists, before trying again |

Invalid input returns `ErrInvalidCPF` or `ErrInvalidBirthDate` before any request.

## Options

```go
client := cpfhub.New(apiKey,
	cpfhub.WithTimeout(30*time.Second),         // simple lookup, bulk, quota
	cpfhub.WithRealtimeTimeout(60*time.Second), // real-time lookup
	cpfhub.WithHTTPClient(&http.Client{}),
)
```

## Upgrading from 1.0.0

1.0.0 called a wrong URL (`/v1`) with a Bearer token, so every call failed. 1.1.0 fixes that without changing `New` or `Lookup`, and adds `LookupRealtime`, bulk and `Quota`.

## Pricing

Free: 50 credits/month, no card (SLA 95%). Pro: monthly credit tiers, e.g. R$ 149/month for 1,000 credits (SLA 99%). Enterprise: custom (SLA 99.9%). Simple lookup = 1 credit, real time = 1.5 credits. [cpfhub.io/precos](https://www.cpfhub.io/precos)

## Links

[Free API key](https://app.cpfhub.io) · [Docs](https://www.cpfhub.io/documentacao) · [Real-time docs](https://www.cpfhub.io/documentacao/referencia/cpf-tempo-real) · [OpenAPI](https://www.cpfhub.io/openapi.yaml) · [MCP server for AI agents](https://github.com/CPFHub-io/cpfhub-mcp) · [Status](https://app.cpfhub.io/status) · [Changelog](CHANGELOG.md) · suporte@cpfhub.io

This package covers CPF only. For CNPJ lookup and identity verification, use the [REST API](https://www.cpfhub.io/en/documentation/getting-started) with the same key.

## License

MIT

---

## 🇧🇷 Português

SDK oficial em Go da [CPFHub.io](https://www.cpfhub.io), a API de consulta de CPF:

- **Consulta Simples:** nome, gênero e data de nascimento. 1 crédito por CPF encontrado.
- **Consulta em Tempo Real na Receita Federal:** situação cadastral, ano do óbito e comprovante. 1,5 crédito, só quando dá certo. Exige a data de nascimento.
- Também tem lote (até 10.000 CPFs) e saldo.

```go
client := cpfhub.New(os.Getenv("CPFHUB_API_KEY"))

pessoa, err := client.Lookup(ctx, "123.456.789-09") // Consulta Simples
if err != nil {
	log.Fatal(err)
}
r, err := client.LookupRealtime(ctx, "12345678909", "15/06/1990") // Tempo Real na Receita
if err != nil {
	log.Fatal(err)
}
fmt.Println(pessoa.Name, r.Situation, r.DeathYear) // DeathYear nil não prova que a pessoa está viva
```

O SDK não repete chamadas sozinho. Data de nascimento divergente (422), 429, 502 e 503 não são cobrados. Depois de um timeout, confira o saldo antes de tentar de novo: a consulta pode ter sido cobrada. Plano grátis com 50 créditos por mês, sem cartão: [app.cpfhub.io](https://app.cpfhub.io).
