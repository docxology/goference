# Development setup

The module declares Go `1.26.0` in [go.mod](../../active-goference/go.mod).
Use Go `1.27.4` and `1.26.11` from the
[official Go downloads](https://go.dev/dl/) to check the current checkout.
Put one version at a time on your `PATH`, confirm it with `go version`, and
run the same commands with each toolchain.

```bash
git clone https://github.com/docxology/goference.git
cd goference/active-goference
(
  set -e
  export GOTOOLCHAIN=local
  go version
  go mod download
  export GOPROXY=off
  go mod verify
  go build -mod=readonly ./...
  go test -mod=readonly -count=1 ./...
  go vet -mod=readonly ./...
)
```

`GOTOOLCHAIN=local` pins the check to the Go executable on your path.
The download step fills the module cache using the repository's
[dependency checksums](../../active-goference/go.sum). The subsequent steps
use that cache with the module proxy disabled.

[PR #18](https://github.com/docxology/goference/pull/18) records three isolated
CLI runs with Go `1.26.11`. GitHub records a signed merge at
[`49e84f8c`](https://github.com/docxology/goference/commit/49e84f8c33b8e94b5af3f38f79616166fba89fc8).
The reported exit statuses were `2` for negative steps, `0` for a successful
one-step run, and `1` for an unwritable report destination. Use the checks above
to qualify the current checkout.

The standalone files in `examples/` have the `ignore` build constraint.
Recursive module builds and tests skip those files, so compile and smoke-run
them explicitly:

```bash
mkdir -p /tmp/goference-examples
go build -mod=readonly -o /tmp/goference-examples/basic examples/basic_example.go
go build -mod=readonly -o /tmp/goference-examples/navigation examples/navigation_example.go
go build -mod=readonly -o /tmp/goference-examples/exploration examples/exploration_example.go
(cd /tmp/goference-examples && ./basic && ./navigation && ./exploration)
```

The CI workflow runs the same compile and smoke-run steps. Run a standalone
example directly by file as shown in the [examples guide](../examples/README.md).

For package coverage and benchmark runs from the module directory:

```bash
go test -count=1 -coverpkg=./pkg/... -coverprofile=coverage.out ./tests/...
go tool cover -func=coverage.out
go test ./tests/... -run '^$' -bench=. -benchmem
```

Benchmark timings depend on the machine and workload. The example and utility
tests write logs and outputs relative to their working directories. Use a
disposable copy of the module if you need to keep your working tree clean.
