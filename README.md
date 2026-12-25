# Go Rate Limiting Examples

[![CI](https://github.com/snipep/go-ratelimit/actions/workflows/ci.yml/badge.svg)](https://github.com/snipep/go-ratelimit/actions/workflows/ci.yml)

Three small HTTP servers showing different ways to rate limit an API in Go. Each one serves `GET /ping` on port 8000 and returns `429 Too Many Requests` with a JSON body when the limit is reached.

| Example | Approach | Limit |
| --- | --- | --- |
| [`token-bucket`](token-bucket) | `golang.org/x/time/rate`, one bucket shared by every client | 2 requests/second, burst of 5 |
| [`per-client-rate-limiting`](per-client-rate-limiting) | One bucket per client IP, idle clients are cleaned up | 2 requests/second, burst of 4 |
| [`tollbooth`](tollbooth) | [Tollbooth](https://github.com/didip/tollbooth) middleware | 2 requests/second |

## Run

Requires Go 1.26 or newer. Each folder is its own module:

```bash
cd token-bucket
go run .
```

Then send a quick burst from another terminal:

```bash
for i in 1 2 3 4 5 6 7; do curl -s -o /dev/null -w "%{http_code}\n" localhost:8000/ping; done
```

## Test

```bash
go test ./...
```

## Limits to know about

- Limits are kept in memory, so they reset on restart and are not shared between instances.
- The per-client example uses the connection's IP address. Behind a proxy or load balancer, every request appears to come from the proxy.
