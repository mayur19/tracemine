# Tracemine

Tracemine reads the event logs your systems already produce and shows you how
your processes actually run: every path, every loop, every bit of rework, and
where cases sit waiting. You point it at a log, it discovers the process
model, checks each case against the model you intended, and tells you where
time is lost.

It is written in Go using only the standard library, with a small TypeScript
web interface. Everything runs offline on an ordinary machine.

> **Status: early construction.** Today you get the event log model, a CSV
> loader, the columnar in-memory store and trace variant grouping. Discovery,
> conformance checking, analytics and the web interface are specified and
> broken down into tasks in [`docs/tasks/TASKS.md`](docs/tasks/TASKS.md).

## What it will do

* **Import** CSV and XES logs with flexible column mapping, into a compact
  columnar store that handles millions of events.
* **Discover** process models from the log: directly-follows graphs, a
  footprint-based baseline, the inductive family (base, infrequent-behaviour
  filtering, directly-follows based) and a frequency-heuristic miner.
* **Check conformance** per case with token replay and optimal alignments
  (A* over the synchronous product net, with a marking-equation heuristic
  solved by a built-in simplex solver).
* **Measure** fitness, precision, generalisation and simplicity.
* **Analyse** throughput time, waiting time, bottlenecks, rework and resource
  handovers, with drill-down from any number to the cases behind it.
* **Show** it all in a browser: variant explorer, process maps with automatic
  layered layout, and conformance dashboards.

## How we keep it honest

Process mining is easy to fake with pretty pictures, so every core feature is
held to a bar that can be checked:

1. **Rediscovery.** Logs are generated from known ground-truth models. On
   noise-free, complete logs, discovery must return a model with exactly the
   same behaviour as the source. With noise, fitness and precision must stay
   above stated thresholds.
2. **Optimal alignments.** Alignment costs are compared against hand-worked
   reference cases and an exhaustive checker that enumerates every model run
   for small cases, so "close enough" alignments fail.
3. **Speed.** Analytics over five million generated events must finish inside
   stated time budgets on four cores.

All test data is generated. No real logs are used or needed.

## Building

You need Go 1.21 or newer. Node is only needed for the web interface.

```
go build ./...
go test ./...
```

## Project layout

```
internal/stub       the not-implemented error every stub returns
internal/eventlog   event model, columnar log store, CSV loader, variants
docs/tasks          the work that remains, as numbered tasks
```

## Contributing

Pick a task from [`docs/tasks/TASKS.md`](docs/tasks/TASKS.md) whose
dependencies are done, keep changes small, and make sure `go vet ./...` and
`go test ./...` pass. Every feature should land with the tests named in its
task. See [`CONTRIBUTING.md`](CONTRIBUTING.md).

## License

MIT. See [`LICENSE`](LICENSE).
