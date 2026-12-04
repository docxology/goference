# Development setup

The module declares Go `1.26.0` in [go.mod](../../active-goference/go.mod).
For contributor checks, start with Go `1.27.4` from the
[official Go downloads](https://go.dev/dl/). Go `1.26.11` is the patch
used for checks on the maintained Go 1.26 series.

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

On Linux amd64 at signed revision
[`49e84f8c`](https://github.com/docxology/goference/commit/49e84f8c33b8e94b5af3f38f79616166fba89fc8),
both versions passed module verification, the build, all 77 tests and subtests,
vet, and four standalone demos. CLI checks covered custom labels, zero and
negative step counts, and a blocked report destination.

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
