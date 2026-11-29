# request-or-stream

One live feed, served three ways in Go, so you can see the tradeoffs side by side.

When a backend has data to push out, the usual question is framed from the client's side. This project looks at it from the server's side: **is this a request, or a stream?** It serves the same live source three ways and runs them next to each other, so the latency and the engineering effort are visible, not theoretical.

Demo for the talk **"The Other Side of the API: REST, gRPC, or Streaming in Go."**

## The three transports

All three read from one shared source (`internal/feed`): a reading produced every 500 ms.

| Transport | Endpoint | Shape |
|---|---|---|
| **REST poll** | `GET /api/latest` (net/http) | A request. The client asks; the server answers once. To see changes, you poll. |
| **SSE push** | `GET /api/sse` (net/http) | A stream. One open connection; the server writes each new reading as it happens. |
| **gRPC stream** | `Feed.Subscribe` (grpc-go) | A stream too, but typed and binary. Server-streaming RPC. |

## What it shows

- The **"request or a stream?"** decision, made concrete.
- **Latency:** the REST card is always a bit stale (it only updates when it next asks); the SSE/gRPC sides update the instant the server produces a reading.
- **Effort and backpressure:** the feed drops to a slow subscriber rather than stalling — backpressure you can point at.

## Quick start

Prereqs: Go 1.23+, `protoc` (`brew install protobuf`).

```bash
make tools      # once: install the protoc Go plugins
make generate   # generate gen/feedpb from proto/feed.proto
make tidy       # resolve deps

make run        # terminal 1: REST + SSE on :8080, gRPC on :9090
# open http://localhost:8080  — REST poll vs SSE push, side by side

make client     # terminal 2: watch the gRPC server stream print readings
```

On the web page, watch the gap: the **REST** card changes only when it next polls (and fires a request every second whether anything changed or not); the **SSE** card updates immediately. The **gRPC** client in terminal 2 behaves like SSE, the server pushes, but over a typed, binary stream.

## Layout

```
proto/feed.proto          the gRPC contract
gen/feedpb/               generated gRPC code (make generate)
internal/feed/            the single shared source
internal/httpapi/         REST (/api/latest) + SSE (/api/sse) over net/http
cmd/server/               runs all three transports off one feed
cmd/grpcclient/           subscribes to the gRPC stream and prints it
web/index.html            side-by-side REST-poll vs SSE-push viewer
```

## Status

Early, built for the talk. Code is deliberately small and standard-library-first so the comparison is the point, not the framework.

## Licence

MIT.
