# Tracemine architecture

Tracemine is one Go module with no third-party dependencies, plus a static
TypeScript front end. Packages are small and depend only downwards.

```
cmd/tracemine     HTTP server binary
cmd/tmgen         log generator
cmd/conformance   rediscovery and alignment suites
cmd/tmbench       performance budgets
        │
internal/server   JSON API, static files
internal/suite    fixture loading, suite runners
        │
internal/discovery   inductive family, footprint baseline, heuristic miner
internal/quality     token replay, fitness, precision, generalisation, simplicity
internal/analytics   throughput, waiting time, bottlenecks, handovers
internal/align       A* alignments, exhaustive checker
internal/lp          simplex solver for the alignment heuristic
internal/dfg         directly-follows graphs
        │
internal/generate    log simulation from trees and nets
internal/ptree       process trees: parse, print, language, playout
internal/pnet        place/transition nets: spec format, firing, playout
internal/eventlog    columnar log store, CSV and XES import, variants
internal/stub        the not-implemented error
```

## Data flow

1. **Import.** CSV or XES is parsed into a `Builder`, which interns
   activity and resource names into dictionaries and produces an immutable
   `Log`. The log stores one slice per column (activity code, resource
   code, timestamp) with events grouped by case, plus an offset array that
   marks where each case starts. Scans over the log are tight loops over
   integer slices.
2. **Views.** The directly-follows graph, variants and analytics are pure
   functions of a log. They never modify it, so the server can share one
   log between all requests without locks.
3. **Discovery** produces a process tree (inductive family) or a net
   (baseline and heuristic miners). Trees convert to nets for conformance
   checking.
4. **Conformance.** Alignments are computed per variant, not per case, and
   cached. The A* search runs over the synchronous product of trace and
   model, guided by the marking-equation heuristic, which is solved by the
   built-in simplex code.
5. **Presentation.** The server returns JSON in a fixed envelope. The web
   interface draws maps on a canvas and lays them out itself.

## Immutability

Logs, trees and nets are immutable once built. Operations such as
filtering, relabelling and firing a transition return new values. This
keeps the server free of locks and makes caching by content hash safe.

## Concurrency

Scans that dominate run time (directly-follows graph, variants, analytics)
will be partitioned by case across a worker pool with a deterministic
merge (T-1102), so results do not depend on the number of cores.
Alignments are independent per variant and run in parallel (T-608).

## Testing strategy

* **Unit tests** in every package, with expected values worked out by hand.
* **Conformance suites** (`make conformance`) judge discovery and alignment
  against generated logs with known ground truth and hand-worked optimal
  costs. Fixture correctness is itself checked in `go test`: alignment costs
  by the exhaustive checker, rediscovery logs for directly-follows
  completeness.
* **Benchmarks** (`make bench`) compare run times against the budgets in
  SPEC §12.
* **Browser tests** for the main flow (T-1016).

## Error handling

Every unfinished feature returns `stub.NotImplemented(task, feature)`,
which wraps `stub.ErrNotImplemented`. The server turns it into a 501
response carrying the task ID. Import errors carry line numbers. Nothing
panics on bad input; `Must*` helpers exist only for tests and built-in
fixtures.
