# Verification — goference

Run from a clean checkout with Go 1.26+ installed:

```bash
cd active-goference
go build -mod=readonly ./...
go test -mod=readonly -count=1 ./...
go vet -mod=readonly ./...
cd ..
python3 -m unittest tests/test_repository_standard.py -v
```

`.github/workflows/ci.yml` builds the module, runs `make test` (which invokes `go test -mod=readonly -count=1 ./...` inside `active-goference`), runs `go vet`, and builds/smoke-runs the standalone examples. The Go test suite under `active-goference/tests/` covers belief updates, inference, planning, and utilities; existing API docs live under `docs/api/`. The docxology standard checker verifies docs/manuscript/API/versioning/CI metadata.
