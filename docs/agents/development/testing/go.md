# Go tests

[Testing and verification](README.md)

- Keep package tests beside the code and fixtures in `testdata/`. Don't export private functions
  or add production hooks solely for tests.
- Use standard-library assertions and small fakes at existing boundaries. Unit tests must not
  depend on network services, local credentials, or machine state; fakes don't verify a real dependency.
- Keep parallel tests isolated. Don't combine `t.Parallel` with process-wide environment changes
  or shared dependency fixtures.
- For goroutines, cancel and wait for exit. Synchronize explicitly or use bounded polling instead
  of fixed sleeps. Run the race detector for shared-state and goroutine changes.
