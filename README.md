[![Go Reference](https://pkg.go.dev/badge/github.com/andywang2011/go-midjourney.svg)](https://pkg.go.dev/github.com/andywang2011/go-midjourney)
[![test](https://github.com/andywang2011/go-midjourney/actions/workflows/test.yml/badge.svg)](https://github.com/andywang2011/go-midjourney/actions/workflows/test.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

GoAPI Midjourney (`/mj/v2`) HTTP client with config injection and async fetch helpers.

## Install

```bash
go get github.com/andywang2011/go-midjourney@v0.1.0
```

## Quick start

```go
cfg := midjourney.Config{
    Host:   "https://api.goapi.ai",
    APIKey: apiKey,
    // ProxyURL: "socks5://proxy:7899", // optional
}
client, err := midjourney.NewClient(cfg)
// handle err
defer client.Close()

resp, err := client.Imagine(ctx, midjourney.ImagineReq{
    Prompt:      "a red bicycle --v 6",
    ProcessMode: "fast",
    AspectRatio: "1:1",
})
// handle err; poll with client.Fetch or NormalizeFetch
_ = resp
```

## Examples

See `example_test.go` and pkg.go.dev. Async poll/webhook flow diagrams: `docs/async_flow.puml`.

## License

[MIT](LICENSE)
