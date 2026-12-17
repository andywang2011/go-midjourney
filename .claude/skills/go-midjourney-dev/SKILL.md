---
name: go-midjourney-dev
description: >-
  Modify, extend, or fix the go-midjourney GoAPI client (create endpoints,
  Fetch, webhook parsing, status helpers). Use when changing go-midjourney
  itself. Not for wiring Midjourney into demo-* apps (that is app-layer work).
---

# Working on go-midjourney

[CLAUDE.md](../../../CLAUDE.md) is the single source of truth; the
contributor rules are in [CONTRIBUTING.md](../../../CONTRIBUTING.md).

## Hard rules

- Config is injected. No viper, no environment reads, no Fatal, no singletons. I/O takes a `context.Context`.
- A new endpoint gets its own file holding the `API*` path constant, request and response types, and the method; add it to `Client` in `client_iface.go` and to the mock in `mock_test.go`.
- Requests go through the generic `call` helper so status checks, the body limit and `*APIError` stay uniform.
- The library owns no queue, storage or retry loop.

## Done when

- `go vet ./...` and `go test -race ./...` pass, with an httptest case for the new path.
- `python3 scripts/check_no_han.py` and `python3 scripts/check_readme_headings.py` pass.
- `CHANGELOG.md` is updated; ask the maintainer to tag.
