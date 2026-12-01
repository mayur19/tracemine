# Tracemine

Tracemine reads the event logs your systems already produce and shows you
how your processes actually run: every path, every loop, every bit of
rework, and where cases sit waiting. You point it at a log, it discovers
the process model, checks each case against the model you intended, and
tells you where time is lost.

It is written in Go using only the standard library, with a small
TypeScript web interface. Everything runs offline on an ordinary machine.

> **Status: early construction.** The foundations are in place: the event
> log store, CSV import, variants, directly-follows graphs, process trees
> and nets, the log generator, and the test suites that will judge
> everything else. Discovery, alignments, quality metrics, most analytics
> and the bulk of the interface are specified in
> [`docs/SPEC.md`](docs/SPEC.md) and broken down into 139 tasks in
> [`docs/tasks/TASKS.md`](docs/tasks/TASKS.md).

## Why

Most process analysis starts with a whiteboard drawing of how things are
supposed to work. The event log tells a different story. Tracemine is meant
to be a dependable, open tool for reading that story: fast enough for logs
with millions of events, and precise enough that its numbers can be
trusted.

## What it will do

* **Import** CSV and XES logs with flexible column mapping into a compact
  columnar store.
* **Discover** process models: directly-follows graphs, a footprint-based
  baseline, the inductive family (base, infrequent-behaviour filtering,
  directly-follows based) and a frequency-heuristic miner.
* **Check conformance** per case with token replay and optimal alignments,
  using A* over the synchronous product with a marking-equation heuristic
  solved by a built-in simplex solver.
* **Measure** fitness, precision, generalisation and simplicity.
* **Analyse** throughput time, waiting time, bottlenecks, rework and
  resource handovers, with drill-down to the cases behind every number.
* **Show** it in the browser: variant explorer, process maps with layered
  layout, model views and conformance dashboards.

## How we keep it honest

Process mining is easy to fake with nice-looking pictures, so the core is
held to bars that can be checked:

1. **Rediscovery.** Logs are generated from known ground-truth models.
   For noise-free logs, discovery must return a model with exactly the same
   behaviour as the source, compared trace by trace up to a length bound.
   With noise, fitness and precision must stay above stated thresholds.
   31 cases.
2. **Optimal alignments.** 48 cases over 13 nets with hand-worked optimal
   costs. Every expected cost is also proven by an exhaustive checker that
   enumerates all relevant model runs, so "nearly optimal" fails.
3. **Speed.** On five million generated events and four cores, the
   directly-follows graph must take under 60 ms, variant grouping under
   150 ms, throughput statistics under 25 ms and bottleneck ranking under
   250 ms. Alignment must manage 2,000 variants per second.

All test data is generated. No real logs are used or needed.

## Status

| Area | Component | Status |
|------|-----------|--------|
| Log | Columnar store, dictionaries, stable ordering | Done |
| | CSV import and export | Done |
| | XES import, typed attributes, snapshots | Planned (T-104, T-106, T-108) |
| | Filters | Planned (T-202 to T-208) |
| Views | Variants, directly-follows graph with timings | Done |
| | Pruning, footprints | Planned (T-303, T-304) |
| Models | Process trees: parser, language, playout, random trees | Done |
| | Nets: spec format, firing, playout | Done |
| | Conversion, soundness, canonical form | Planned (T-501 to T-505, T-405) |
| Discovery | Inductive family, baseline, heuristic | Planned (T-305, T-401 to T-412) |
| Conformance | Exhaustive alignment checker | Done |
| | Token replay, simplex, A* alignments, caching | Planned (T-601 to T-616) |
| Metrics | Fitness, precision, generalisation, simplicity | Planned (T-701 to T-708) |
| Analytics | Throughput statistics | Done |
| | Waiting time, bottlenecks, rework, handovers | Planned (T-802 to T-812) |
| Server | JSON API with health, log, dfg, variants, throughput | Done |
| Interface | Shell, interim process map, variant table | Started (T-1001) |
| | Layered layout and the remaining screens | Planned (T-1002 to T-1016) |
| Testing | Generator, fixtures, suite runners, benchmark | Done |

Current suite results: alignment 0/48, rediscovery 0/31. That is expected;
the suites exist first so progress can be measured.

## Building and running

You need Go 1.21 or newer. Node is only needed for the web interface.

```
make check                 # gofmt, go vet, go test
make conformance           # pass/total per suite
make conformance-verbose   # every case with its result
make bench                 # performance budgets at 5M events
make gen                   # write demo.csv from a random model
make serve                 # build the web UI and serve a demo log
```

Load your own CSV:

```
go run ./cmd/tracemine -log events.csv
```

The CSV needs `case`, `activity` and `timestamp` columns; `resource` is
optional. Timestamps in RFC 3339 work out of the box.

Generate a log from a model of your choice:

```
go run ./cmd/tmgen -tree "seq(register, xor(check, tau), and(review, pay), close)" \
    -cases 50000 -noise-swap 0.02 -out sample.csv
```

## Project layout

```
cmd/            tracemine server, tmgen, conformance, tmbench
internal/       engine packages (see docs/ARCHITECTURE.md)
testdata/       rediscovery and alignment fixtures
web/            TypeScript interface
docs/           specification, architecture, roadmap, tasks
```

## Contributing

Pick a task from [`docs/tasks/TASKS.md`](docs/tasks/TASKS.md) whose
dependencies are done, keep the change focused, and land it with the tests
the task names. See [`CONTRIBUTING.md`](CONTRIBUTING.md).

## License

MIT. See [`LICENSE`](LICENSE).
