# Changelog

## v1.1.0 (unreleased)

- Fixed: requests go to `https://api.cpfhub.io` with the `x-api-key` header and the `data` envelope is unwrapped. v1.0.0 called `/v1` with a Bearer token and every call failed.
- New: `LookupRealtime` (Consulta em Tempo Real at Receita Federal, `POST /cpf/realtime`): `Situation`, `DeathYear` (`*int`, nil is not proof of life) and optional proof fields. 60 s default timeout, never retried automatically.
- New: `BulkSubmit`, `BulkStatus`, `BulkWait` (`POST /cpf/bulk`, `GET /cpf/bulk/{jobId}`) and `Quota` (`GET /quota`).
- New: `*APIError` with `StatusCode`, `Message` and `RetryAfter`; works with `errors.Is` for `ErrBadRequest`, `ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`, `ErrUnprocessable`, `ErrRateLimited`, `ErrInternalError`. New `ErrTimeout`.
- New: options `WithTimeout`, `WithRealtimeTimeout`, `WithHTTPClient`, `WithBaseURL`; helpers `NormalizeCPF`, `IsValidCPF`, `NormalizeBirthDate`.
- Security: redirects are not followed, so `x-api-key` never reaches another host. Network errors no longer include the URL, which contains the CPF.
- New: `BirthDateWarning` when the birth date is not available.
- `New(apiKey)` and `Lookup(ctx, cpf)` keep their signatures.

## v1.0.0

- Initial release (broken: wrong base URL and auth header).
