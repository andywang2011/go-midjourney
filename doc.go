// Package midjourney is a GoAPI Midjourney (/mj/v2) HTTP client with config injection.
//
// Design constraints:
//   - No viper, environment variables, or config file paths inside the library.
//   - No global singletons or log.Fatal; callers construct via NewClient / NewClientWithHTTPClient.
//   - NewClient returns Client (client_iface.go) for mocks and dependency injection.
//   - Config holds Host, APIKey, optional ProxyURL, Timeout, and an optional HTTP client.
//   - A non-2xx response returns *APIError; APIError.Temporary tells retryable
//     failures (429, 5xx) from request errors.
//   - Async helpers (status constants, ParseFetchJSON, NormalizeFetch,
//     TaskFinished / TaskFailed / TaskInProgress) parse poll and webhook
//     payloads without owning queues or databases.
//
// Async flow: a create call (Imagine, Upscale, ...) returns a task id with
// status "success", meaning accepted. The caller then either polls Fetch or
// receives webhooks at WebhookFields.WebhookEndpoint; both carry the FetchResp
// shape. See docs/async_flow.puml.
package midjourney
