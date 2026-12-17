# go-midjourney AI development context

> Single source of truth. `AGENTS.md` is a symlink to this file.
> This repository is self-contained: every rule that binds a change to it is in
> this file, in [CONTRIBUTING.md](CONTRIBUTING.md) and in [doc.go](doc.go).

## Scope

- Standalone module `github.com/andywang2011/go-midjourney`: a single-package HTTP client for the GoAPI Midjourney `/mj/v2` API. No dependency on other go-* libraries.
- Consumers: demo-app-api (submits tasks) and demo-script (polls and applies webhooks), or any application that drives Midjourney through GoAPI.
- `git tag` and the CHANGELOG are authoritative for versions.

## Commands

```bash
go build ./... && go vet ./... && go test -race ./...
go doc .                 # query the API in preference to reading the implementation
python3 scripts/check_no_han.py && python3 scripts/check_readme_headings.py
```

## API overview

| Area | Entry point |
|---|---|
| Construction | `NewClient(Config) (Client, error)`, `NewClientWithHTTPClient` for httptest |
| Create tasks | `Imagine`, `Blend`, `Describe`, `Upscale`, `Variation`, `Reroll`, `Inpaint`, `Outpaint`, `Pan` → `TaskCreateResp` |
| Track tasks | `Fetch`, `ParseFetchJSON` (webhook body), `NormalizeFetch`, `TaskFinished` / `TaskFailed` / `TaskInProgress` |
| Other | `Cancel`, `Validation` |
| Errors | `*APIError` for non-2xx; `Temporary()` is true for 429 and 5xx |

## Design constraints

- Config is injected. No viper, no environment reads, no `log.Fatal`, no package-level singletons.
- Every call takes a `context.Context`. A non-2xx status is checked before JSON parsing; bodies over `MaxResponseBytes` fail.
- The library owns no queue, database or retry loop: callers decide how to poll and how to store results.
- `StatusSuccess` means a create call was accepted. Only `finished` is a successful task outcome.

## Rules for changing this library

- File boundaries: `config.go` holds Config; `client.go` holds only the constructors and transport helpers; `client_iface.go` the `Client` interface; `errors.go` `APIError`. Each endpoint's path constant, request and response types and method live together in that endpoint's file (`imagine.go`, `fetch.go`, ...). No `types.go`.
- A behaviour change goes in `CHANGELOG.md`, then ask the maintainer to tag. Do not touch an application's `go.mod` and do not add a `replace`.
- The README has exactly four sections (Install / Quick start / Examples / License). `example_test.go` carries the compiled proof.
- Unit tests use `httptest` and cover non-2xx and the body limit. Every exported identifier carries English godoc. Everything shipped is English (`scripts/check_no_han.py`).

## Document index

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · example_test.go · [CONTRIBUTING.md](CONTRIBUTING.md) · [docs/async_flow.puml](docs/async_flow.puml)
