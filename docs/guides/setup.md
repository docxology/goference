# Development setup

The module declares Go `1.26.0` in [go.mod](../../active-goference/go.mod).
Install a maintained patch release for your platform from the [official Go downloads](https://go.dev/dl/).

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

On Linux amd64, Go `1.26.11` passed the build and all 77 tests and subtests at signed
revision [`07e0e5ff`](https://github.com/docxology/goference/commit/07e0e5ffdc4c0d7845cd0271c5cfea56e1c78245).

The standalone files in `examples/` have the `ignore` build constraint.
Recursive module builds and tests skip those files. Run a standalone example
by file as shown in the [examples guide](../examples/README.md).

For package coverage and benchmark runs from the module directory:

```bash
go test -count=1 -coverpkg=./pkg/... -coverprofile=coverage.out ./tests/...
go tool cover -func=coverage.out
go test ./tests/... -run '^$' -bench=. -benchmem
```

Benchmark timings depend on the machine and workload. The example and utility
tests write logs and outputs relative to their working directories. Use a
disposable copy of the module if you need to keep your working tree clean.
