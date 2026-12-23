# Spike verification

## File-backed SQLite spike

M0-T03.4 uses Go 1.26.1 and `modernc.org/sqlite` v1.64.0 in an isolated module. Each test uses synthetic data under a temporary directory. From the repository root run

```powershell
Set-Location scripts/spikes/storage
go mod verify
gofmt -l .
go vet ./...
go test -v -count=1 -timeout=60s ./...
```

All three tests passed on Windows with cgo disabled. The test executable also compiled with `GOOS=linux`, `GOARCH=arm64` and `CGO_ENABLED=0` using `go test -c`. This covers a clean close and reopen. Power loss, physical Pi operation and end-to-end display latency remain untested.

### Reading the tests

The [Go transactions video](https://www.youtube.com/watch?v=BLr2V6zB5k4) introduces the standard library methods used below. Its database is PostgreSQL. The spike uses SQLite.

| Function in storage_test.go | What it does here |
| --- | --- |
| [openDB · line 21](../scripts/spikes/storage/storage_test.go#L21) | Creates a database handle and registers cleanup. [SetMaxOpenConns · line 27](../scripts/spikes/storage/storage_test.go#L27) caps each pool at one connection so saves queue on the writer while a separate reader remains available. |
| [exec · line 36](../scripts/spikes/storage/storage_test.go#L36) | Runs SQL that returns no rows and stops the test if setup or a required update fails. |
| [replace · line 43](../scripts/spikes/storage/storage_test.go#L43) | Replaces the watchlist as a single operation. [BeginTx · line 44](../scripts/spikes/storage/storage_test.go#L44) starts a transaction, [ExecContext · line 49](../scripts/spikes/storage/storage_test.go#L49) runs each edit under its deadline, and [Commit · line 57](../scripts/spikes/storage/storage_test.go#L57) saves them together. Deferred [Rollback · line 48](../scripts/spikes/storage/storage_test.go#L48) discards unfinished edits on early return. |
| [checkOrder · line 60](../scripts/spikes/storage/storage_test.go#L60) and [checkSettings · line 69](../scripts/spikes/storage/storage_test.go#L69) | Compare saved symbols and display values with expectations. [QueryRow and Scan · line 72](../scripts/spikes/storage/storage_test.go#L72) read one result into Go variables so lost settings fail the test. |
| [checkConstraint · line 78](../scripts/spikes/storage/storage_test.go#L78) | Checks the SQLite error code so an unrelated failure cannot pass a rejection test. |
| [TestRestartAndRestore · line 87](../scripts/spikes/storage/storage_test.go#L87) | Rejects duplicates, a 21st symbol and zero speed, then checks order and settings across reopen. [VACUUM INTO · line 120](../scripts/spikes/storage/storage_test.go#L120) writes a [consistent snapshot](https://sqlite.org/lang_vacuum.html#vacuum_with_an_into_clause) that restores into a fresh file even after the original changes. |
| [TestOverlappingEdits · line 134](../scripts/spikes/storage/storage_test.go#L134) | Holds a transaction open while another save waits and a reader sees committed data. [WithTimeout · line 150](../scripts/spikes/storage/storage_test.go#L150) bounds that wait to 100 ms for this test. A retry succeeds after commit. |
| [TestMigration · line 168](../scripts/spikes/storage/storage_test.go#L168) | Exercises a hypothetical older settings table. [upgrade · line 173](../scripts/spikes/storage/storage_test.go#L173) changes the schema and version together so an invalid speed leaves the old table usable for correction and retry. |
