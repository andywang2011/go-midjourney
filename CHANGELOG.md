# Changelog

## v0.1.0

### Added

- Midjourney (GoAPI `/mj/v2`) client: Imagine, Blend, Describe, Upscale,
  Variation, Reroll, Inpaint, Outpaint, Pan, Cancel, Validation, Fetch.
- Endpoint path constants `APIImagine`, `APIFetch`, ... for `httptest` muxes.
- `*APIError` for non-2xx responses, with `Temporary()` for 429 and 5xx.
- Response bodies over `MaxResponseBytes` (8 MiB) fail instead of being truncated.
- Async helpers: status constants, `TaskFinished` / `TaskFailed` / `TaskInProgress`,
  `ParseFetchJSON`, `NormalizeFetch`. `TaskFinished` matches only `finished`:
  `success` is the create-accepted status, not a task outcome.
