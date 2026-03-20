# thor-clock

`thor-clock` is a small Go module that provides a testable clock abstraction and a deterministic mock clock.

It preserves the API and mock semantics previously used inside Thor so other repositories can share the same time abstraction without copying code.

## Packages

- `github.com/dominicnunez/thor-clock/clock`
- `github.com/dominicnunez/thor-clock/clocktest`
