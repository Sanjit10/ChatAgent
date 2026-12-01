# Go tests

[Testing and verification](README.md)

## Placement

Follow [Go's normal layout](https://go.dev/doc/code#Testing): put package tests beside the
code they exercise, in files ending in `*_test.go`.

```text
internal/platform/rabbitmq/
  topology.go
  topology_test.go
```

- Test files are included by `go test`, not by ordinary builds; colocation does not ship test
  code in application binaries.
- Use the same package (`package rabbitmq`) when tests need unexported behavior. Use an
  external test package (`package rabbitmq_test`) in the same directory when testing only
  the exported API. Choose based on the behavior, not a blanket rule about visibility.
- Do not export private functions or add production hooks solely to make tests accessible.
- Broader cross-package or service-level tests may use `tests/integration/<feature>/`.
  This is a project organization option, not a Go requirement; package-level integration
  tests can stay beside their package. Keep all tests in the existing Go module.
- Keep fixtures in the test package's `testdata/` directory. Share helpers only when tests
  actually need them; do not introduce a test framework or scaffold empty suites.

## Writing tests

Follow the standard library's [testing conventions](https://pkg.go.dev/testing):

- Use `TestXxx(t *testing.T)` with descriptive names. Use table-driven cases and `t.Run`
  when cases share setup and assertions; keep independent behavior tests straightforward.
- Assert observable results and errors, including relevant invalid input and failure paths.
  Do not substitute copies of production logic or incidental call ordering for behavior.
- Use standard-library assertions (`t.Fatal`, `t.Error`, and their formatted variants).
  Prefer `errors.Is` or `errors.As` for error contracts where appropriate; diagnostics should
  identify the case and expected versus actual result.
- Mark helpers with `t.Helper`. Use `t.TempDir`, `t.Setenv`, and `t.Cleanup` for owned state;
  check setup and cleanup errors. Do not silently discard failures that leave resources behind.
- Unit tests must not require network services, local credentials, or developer machine state.
  Use small fakes only at existing boundaries; they do not prove dependency behavior.
- Keep tests independent and deterministic. Use `t.Parallel` only when state is isolated;
  never combine it with process-wide environment changes or shared dependency fixtures.
- For goroutines, arrange cancellation and wait for exit. Synchronize explicitly or use
  bounded condition polling, not fixed sleeps as proof of completion. Run the race detector
  for shared-state and goroutine changes.
