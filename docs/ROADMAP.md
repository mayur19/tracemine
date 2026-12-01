# Tracemine roadmap

Milestones group the tasks in [`tasks/TASKS.md`](tasks/TASKS.md). Each one
ends with a check you can run.

## M0: foundations (done)

Event log store, CSV import, variants, directly-follows graph, process
trees and nets, log generator, fixtures, suite runners, benchmark harness,
server skeleton and web shell.

**Check:** `go test ./...` passes; `make conformance` runs both suites.

## M1: import and filtering

XES import and export, typed and case attributes, snapshots, filters and
the filter pipeline (T-103 to T-112, T-202 to T-210).

**Check:** a 1M-event generated XES file imports in bounded memory;
filter definitions replay to identical logs.

## M2: models and conformance core

Tree and net conversion, soundness, token replay, simplex solver,
marking-equation heuristic, A* alignments (T-501 to T-505, T-601 to T-606).

**Check:** the alignment suite passes 48/48, and 10,000 random small cases
agree with the exhaustive checker.

## M3: discovery

Footprint baseline, inductive family, heuristic miner (T-304 to T-306,
T-401 to T-414).

**Check:** the rediscovery suite passes in full, including noisy cases.

## M4: quality and analytics

Fitness, precision, generalisation, simplicity; waiting time, bottlenecks,
rework, handovers, workload, drift (T-701 to T-708, T-801 to T-812).

**Check:** hand-computed metric fixtures pass; an injected bottleneck in a
generated log ranks first.

## M5: interface

Import screen, layered layout, process map, variant explorer, model
rendering, conformance and analytics screens, case drill-down, replay
animation (T-902 to T-908, T-1001 to T-1016).

**Check:** the end-to-end browser test runs import, discovery, alignment
and drill-down in one go.

## M6: performance

Parallel scans, compact variant hashing, memory budget, incremental views,
alignment caching and pooling (T-607, T-608, T-611, T-1102 to T-1110).

**Check:** `make bench` passes every budget at 5,000,000 events on four
cores.
