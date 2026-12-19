# Go SRE Toolkit — small tools, real reliability work

![ci](https://github.com/purushottam-borase/go-sre-toolkit/actions/workflows/ci.yml/badge.svg)

Go is the language of the cloud-native ecosystem (Kubernetes, Prometheus, Terraform are all Go).
This repo is my Go learning path made useful: small, single-binary SRE tools with tests.

## Tools
- `uptime-checker` — concurrent HTTP health checks with latency percentiles (p50/p95/p99),
  SLO-style availability reporting over a rolling window
- `logscan` — streaming log analyzer: error-rate per minute, top error signatures,
  burst detection (spike vs baseline)

## Run
```bash
go run ./cmd/uptime-checker -url https://example.com -n 50
go run ./cmd/logscan -file app.log
go test ./...
```

## What this demonstrates
- Go concurrency done right: goroutines + channels with bounded workers, context timeouts
- SRE thinking in code: percentiles over averages, error budgets over raw counts
- Tested, single-binary tools that drop onto any server — the way SRE utilities should ship

## Roadmap
- [ ] Prometheus exporter mode for uptime-checker
- [ ] Burn-rate calculator CLI (SLO math from the observability lab)
- [ ] Kubernetes operator basics (controller-runtime)

— Purushottam Borase · github.com/purushottam-borase
