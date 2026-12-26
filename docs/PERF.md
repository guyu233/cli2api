---
id: cli2api-perf-archive
title: Perf archive (bench + pprof)
scope: [build, validate]
status: canonical
read-when: capturing hot-path bench, end-to-end gateway baseline, or pprof evidence after routing / prepare / stream changes
summary: How to record bench baselines and local pprof archives; profiles stay out of git.
related: [docs/DEVELOPMENT.md]
last-updated: 2026-12-26
---

# Perf archive

Bench numbers in [`docs/DEVELOPMENT.md`](DEVELOPMENT.md) are the published baseline. Local CPU/heap profiles are **not** committed; write them under `artifacts/perf/` (gitignored).

## Baseline environment

Every number in this file was measured on one reference host. Absolute values move with CPU, clock, and Go version, so re-measure before comparing a change against them.

| Item | Value (2026-12-26 baseline) |
|------|------------------------------|
| CPU | 12th Gen Intel Core i5-12500, 12 logical processors |
| Memory | 15.7 GiB |
| OS | Windows 11 10.0.26300, windows/amd64 |
| Go | 1.26.12 |
| Node | 24.18.0 |

### Clock resolution

`time.Now()` differences on this host tick at roughly 0.5 ms, which is slower than one gateway request (tens of microseconds). A single request timed with `time.Now()` therefore reads either 0 or one tick. `BenchmarkGatewayEndToEnd` measures the tick (`clock-min-ns`) and, when the clock is too coarse, times `lat-batch` requests per sample; the reported percentiles are then per-request means over a batch. Run the same benchmark on a host with a high-resolution clock (a Linux CI runner) for true per-request percentiles; `lat-batch` is 1 there.

## End-to-end gateway baseline

`internal/server/gateway_e2e_bench_test.go` drives real HTTP requests through the assembled server (auth, middleware, route table, parse, route pick, prepare, translate, relay) against an in-process upstream that answers from memory. The upstream never waits, so the measured time is the gateway's own cost.

```bash
go test ./internal/server -run '^$' -bench BenchmarkGatewayEndToEnd -benchmem -benchtime=300ms -count=1
```

Matrix: 1 / 4 / 8 accounts x 1 / 4 / 16 concurrent workers x five workloads (chat non-stream, chat stream with 4 chunks, chat stream with 200 chunks, Anthropic messages stream, Responses non-stream). Larger account pools belong in stress runs, not in this baseline.

Metrics: `ns/op`, `B/op`, `allocs/op` and `req/s` cover the whole run; `total-p{50,95,99}-ns` is request start to last byte; `first-byte-p{50,95,99}-ns` is request start to the first client byte; `lat-batch` and `clock-min-ns` qualify the percentiles.

### Reference numbers (2026-12-26, `lat-batch` 64, clock ~0.5 ms)

| workload | accounts | concurrency | ns/op | req/s | total p50 / p95 / p99 (us) | first byte p50 / p95 / p99 (us) | B/op | allocs/op |
|---|---|---|---|---|---|---|---|---|
| chat-nonstream | 1 | 1 | 34463 | 29017 | 31 / 55 / 111 | 31 / 55 / 111 | 27261 | 303 |
| chat-nonstream | 1 | 4 | 15807 | 63263 | 58 / 78 / 93 | 58 / 78 / 93 | 27298 | 303 |
| chat-nonstream | 1 | 16 | 15713 | 63642 | 242 / 296 / 328 | 241 / 296 / 328 | 27279 | 303 |
| chat-stream-4 | 1 | 1 | 62057 | 16114 | 55 / 86 / 173 | 47 / 74 / 157 | 40192 | 418 |
| chat-stream-4 | 1 | 4 | 24749 | 40406 | 97 / 115 / 119 | 80 / 106 / 110 | 42235 | 418 |
| chat-stream-4 | 1 | 16 | 19411 | 51516 | 299 / 370 / 404 | 246 / 311 / 339 | 42406 | 418 |
| chat-stream-200 | 1 | 1 | 150959 | 6624 | 143 / 172 / 251 | 58 / 94 / 109 | 98008 | 619 |
| chat-stream-200 | 1 | 4 | 61827 | 16174 | 235 / 294 / 628 | 90 / 140 / 246 | 101059 | 620 |
| chat-stream-200 | 1 | 16 | 45837 | 21816 | 699 / 836 / 859 | 392 / 512 / 566 | 101870 | 619 |
| messages-stream | 1 | 1 | 76651 | 13046 | 72 / 102 / 191 | 55 / 86 / 120 | 56149 | 573 |
| messages-stream | 1 | 4 | 32818 | 30471 | 125 / 155 / 212 | 98 / 127 / 171 | 58910 | 574 |
| messages-stream | 1 | 16 | 30784 | 32484 | 478 / 560 / 599 | 406 / 494 / 515 | 59490 | 573 |
| responses-nonstream | 1 | 1 | 36346 | 27513 | 32 / 48 / 55 | 32 / 48 / 55 | 33727 | 361 |
| responses-nonstream | 1 | 4 | 18214 | 54902 | 67 / 92 / 227 | 67 / 92 / 227 | 33756 | 361 |
| responses-nonstream | 1 | 16 | 21894 | 45675 | 344 / 416 / 432 | 343 / 416 / 432 | 33763 | 361 |
| chat-nonstream | 4 | 1 | 32796 | 30492 | 31 / 47 / 49 | 31 / 47 / 49 | 30047 | 305 |
| chat-nonstream | 4 | 4 | 15427 | 64822 | 62 / 78 / 86 | 62 / 78 / 86 | 30087 | 305 |
| chat-nonstream | 4 | 16 | 18049 | 55404 | 277 / 361 / 401 | 275 / 361 / 401 | 30082 | 305 |
| chat-stream-4 | 4 | 1 | 59277 | 16870 | 55 / 78 / 82 | 47 / 72 / 82 | 43003 | 420 |
| chat-stream-4 | 4 | 4 | 26901 | 37174 | 99 / 141 / 247 | 82 / 125 / 227 | 45331 | 420 |
| chat-stream-4 | 4 | 16 | 27386 | 36515 | 411 / 566 / 715 | 340 / 473 / 554 | 45130 | 420 |
| chat-stream-200 | 4 | 1 | 150286 | 6654 | 149 / 172 / 172 | 47 / 99 / 117 | 100927 | 621 |
| chat-stream-200 | 4 | 4 | 60959 | 16404 | 233 / 290 / 345 | 94 / 142 / 204 | 104230 | 622 |
| chat-stream-200 | 4 | 16 | 49636 | 20147 | 761 / 895 / 962 | 452 / 563 / 588 | 105412 | 621 |
| messages-stream | 4 | 1 | 81109 | 12329 | 78 / 102 / 117 | 63 / 86 / 102 | 64542 | 579 |
| messages-stream | 4 | 4 | 43324 | 23082 | 173 / 197 / 205 | 139 / 170 / 178 | 68001 | 580 |
| messages-stream | 4 | 16 | 43235 | 23130 | 671 / 793 / 810 | 582 / 710 / 743 | 69652 | 580 |
| responses-nonstream | 4 | 1 | 45647 | 21907 | 47 / 63 / 73 | 44 / 63 / 73 | 44393 | 367 |
| responses-nonstream | 4 | 4 | 32106 | 31147 | 117 / 228 / 314 | 113 / 228 / 314 | 44430 | 367 |
| responses-nonstream | 4 | 16 | 33926 | 29476 | 522 / 692 / 711 | 522 / 692 / 711 | 44438 | 367 |
| chat-nonstream | 8 | 1 | 35802 | 27931 | 31 / 55 / 63 | 31 / 55 / 63 | 34085 | 306 |
| chat-nonstream | 8 | 4 | 23354 | 42820 | 86 / 118 / 134 | 86 / 118 / 134 | 34133 | 306 |
| chat-nonstream | 8 | 16 | 26036 | 38409 | 386 / 717 / 843 | 386 / 717 / 843 | 34141 | 306 |
| chat-stream-4 | 8 | 1 | 69523 | 14384 | 63 / 97 / 113 | 55 / 82 / 105 | 47063 | 421 |
| chat-stream-4 | 8 | 4 | 31632 | 31613 | 117 / 180 / 197 | 100 / 157 / 194 | 49863 | 421 |
| chat-stream-4 | 8 | 16 | 28267 | 35376 | 440 / 529 / 574 | 362 / 462 / 506 | 50196 | 421 |
| chat-stream-200 | 8 | 1 | 152045 | 6577 | 149 / 172 / 174 | 47 / 88 / 110 | 105027 | 622 |
| chat-stream-200 | 8 | 4 | 62881 | 15903 | 239 / 291 / 313 | 99 / 150 / 172 | 108809 | 623 |
| chat-stream-200 | 8 | 16 | 57278 | 17459 | 886 / 1059 / 1251 | 561 / 722 / 849 | 110384 | 622 |
| messages-stream | 8 | 1 | 98708 | 10131 | 94 / 130 / 134 | 79 / 117 / 125 | 76833 | 582 |
| messages-stream | 8 | 4 | 58633 | 17055 | 228 / 269 / 275 | 191 / 236 / 245 | 80561 | 583 |
| messages-stream | 8 | 16 | 55122 | 18141 | 873 / 990 / 1088 | 751 / 872 / 938 | 83170 | 584 |
| responses-nonstream | 8 | 1 | 55094 | 18151 | 52 / 71 / 215 | 48 / 71 / 215 | 59829 | 370 |
| responses-nonstream | 8 | 4 | 45222 | 22113 | 166 / 301 / 373 | 165 / 301 / 373 | 59879 | 370 |
| responses-nonstream | 8 | 16 | 50868 | 19659 | 788 / 998 / 1067 | 788 / 998 / 1067 | 59889 | 370 |

Reading the table: allocations per request grow with the account count on every workload, and `messages-stream` / `responses-nonstream` also grow in `ns/op` from 1 to 8 accounts, so candidate projection is the scaling term to watch. A 16-worker run on this 12-thread host queues, which is why its per-request percentiles are several times the single-worker ones at the same throughput.

### Comparing runs

Keep the raw `go test -bench` output of both runs and compare them with `benchstat`; the CI gate `scripts/check-benchstat.sh` does this for the hot-path packages listed in `scripts/bench-hot-paths.txt`. For the end-to-end baseline, only compare runs with the same `lat-batch` and the same host.

A single end-to-end run on the reference host is noisy: five repeats of `accounts=4/concurrency=4/chat-stream-200` spread from 57.7 to 65.6 µs/op and `accounts=4/concurrency=16/messages-stream` from 39.7 to 44.7 µs/op, so one run can differ from the baseline by more than 20% in either direction. Use `-count=5` and `benchstat` for any claim about a change, and treat allocation counts (`allocs/op`, `B/op`) as the stable signal: they did not move at all between the 2026-12-26 baseline and the first protocol-correctness batch.

## Bench (reference)

```bash
go test ./internal/executor -bench=BenchmarkPickRoute -benchmem -count=1
go test ./internal/core/route -bench=BenchmarkSelect -benchmem -count=1
go test ./internal/accounts -bench='BenchmarkCanonicalModelID|BenchmarkNormalizeModelName' -benchmem -count=1
go test ./internal/adapters/workbuddy -bench=BenchmarkPrepareBodyObj -benchmem -count=1
```

Re-measure after edits that touch CanonicalModelID / PickRoute / SelectStateful / Spec+Hooks prepare. Update the reference block in `docs/DEVELOPMENT.md` when the delta is intentional and stable.

## pprof archive (local)

```bash
mkdir -p artifacts/perf
# CPU: short PickRoute bench with profile
# Use absolute -cpuprofile/-memprofile paths (go test may otherwise write beside the package).
PROF_DIR="$PWD/artifacts/perf"
go test ./internal/executor -bench=BenchmarkPickRouteRoundRobin -benchtime=2s \
  -cpuprofile="$PROF_DIR/pickroute.cpu.prof" -count=1
go tool pprof -top "$PROF_DIR/pickroute.cpu.prof" | head -n 40 > "$PROF_DIR/pickroute.cpu.top.txt"

# Heap (optional)
go test ./internal/core/route -bench=BenchmarkSelectWRR -benchtime=2s \
  -memprofile="$PROF_DIR/select.mem.prof" -count=1
go tool pprof -top "$PROF_DIR/select.mem.prof" | head -n 40 > "$PROF_DIR/select.mem.top.txt"
```


Keep `*.prof` / `*.top.txt` local. Paste a short top-N summary into a PR only when arguing a perf regression or win.

## deadcode semantics

`deadcode -test=false ./cmd/...` (production roots from `cmd/server`) will list adapters Hooks, `internal/api` test-facade aliases, and other intentionally unreachable symbols. That is **not** deleted-package debt. Expected prefixes: see [`docs/deadcode-allowlist.md`](deadcode-allowlist.md). Prefer `staticcheck ./...` (must stay clean) for unused production code.
