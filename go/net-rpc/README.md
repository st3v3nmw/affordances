# `net/rpc`

[`net/rpc`](https://pkg.go.dev/net/rpc) is Go's built-in package for remote procedure calls.
It's simple, opinionated, and a good way to understand [RPC](https://en.wikipedia.org/wiki/Remote_procedure_call)
concepts before moving to [gRPC](https://grpc.io/) or [Twirp](https://github.com/twitchtv/twirp).

## How it works

The server exposes methods on an object. The client calls those methods as if they were local,
but the call goes over the network. Go's `net/rpc` uses `encoding/gob` for serialization by default.

For a method to be exported over RPC, it must follow this exact signature:

```go
func (t *T) MethodName(args ArgType, reply *ReplyType) error
```

- Both `ArgType` and `ReplyType` must be exported (or built-in types)
- The method must be exported
- It must return exactly one value: `error`
