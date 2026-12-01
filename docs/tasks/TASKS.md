# Tracemine tasks

Every piece of remaining work, as numbered tasks. Sizes are relative: S, M, L, XL.
A task is done when its acceptance check passes and the tests it names are in the tree.
Tasks marked **Done** are already in the code.

## Log model and import

| ID | Task | Size | Depends on | Done when |
|----|------|------|------------|-----------|
| T-101 | Columnar event log store, dictionary-encoded activities and resources | M | — | Done. Builder groups by case, stable-sorts by time; unit tests in internal/eventlog. |
| T-102 | CSV loader with column mapping and timestamp layouts | M | T-101 | Done. Missing columns, bad timestamps and empty keys fail with line numbers. |
| T-103 | CSV import of lifecycle start/complete pairs into events with duration | M | T-102 | Paired start/complete rows become one event with start and end; unpaired rows reported. |
| T-104 | Streaming XES import with extensions, globals and classifiers | L | T-101 | Loads a 1M-event generated XES file in bounded memory; classifier keys build activity names. |
| T-105 | XES export | M | T-104 | Round trip XES → log → XES keeps cases, events, timestamps and attributes. |
| T-106 | Typed attributes (string, int, float, time, bool) in columnar form | L | T-101 | Attributes stored per type; typed filters compare correctly; memory test shows no per-event maps. |
| T-107 | Case-level attributes | M | T-106 | Case attributes loaded from CSV/XES and queryable in filters and analytics. |
| T-108 | Binary snapshot format for fast reload | L | T-106 | 5M-event log saves and reloads at least 5x faster than CSV; checksum detects corruption. |
| T-109 | Import mapping wizard API: column profiling and suggestions | M | T-102 | Endpoint returns per-column type guesses, distinct counts and suggested mapping. |
| T-110 | Timezone and ambiguous-timestamp handling | S | T-102 | Offsets respected; naive timestamps use configured zone; DST tests pass. |
| T-111 | Activity relabelling and merging rules | S | T-101 | Rules map several labels to one; new log is produced without mutating the old one. |
| T-112 | Multiple logs per workspace with metadata | M | T-108 | Workspace lists logs with event, case and activity counts and load time. |

## Generator and fixtures

| ID | Task | Size | Depends on | Done when |
|----|------|------|------------|-----------|
| T-121 | Process tree data model with parser and printer | M | — | seq/xor/and/loop/tau trees parse and print round trip; invalid arity rejected. |
| T-122 | Process tree playout with seeded randomness | M | T-121 | Same seed gives same log; parallel interleavings uniformly distributed (chi-square test). |
| T-123 | Bounded language enumeration of process trees | M | T-121 | All traces up to length k enumerated; hand-checked languages for 15 small trees. |
| T-124 | Random ground-truth tree generator | M | T-121 | Distinct labels, configurable operator mix and size; seeds documented in fixtures. |
| T-125 | place/transition net model, compact text format and firing rule | M | — | Nets parse from text; enabling and firing tested on hand-made nets. |
| T-126 | place/transition net playout to final marking | S | T-125 | Random runs end in the final marking or report a deadlock. |
| T-127 | Timestamps from per-activity duration distributions and resource pools | M | T-122 | Generated durations match configured means within tolerance; resources drawn from pools. |
| T-128 | Noise injection: swaps, removals, insertions at configured rates | S | T-122 | Measured noise rates match configuration within tolerance on 100k cases. |
| T-129 | tmgen command writing CSV and XES | S | T-127, T-105 | Generates 5M events to CSV in under 60 s on 4 cores. |
| T-130 | Rediscovery fixture suite (hand-designed and random trees, noise levels) | M | T-123, T-124 | At least 30 fixtures with seed, case count, bound and thresholds; runner prints pass/total. |
| T-131 | Alignment fixture suite with hand-worked optimal costs | M | T-125 | At least 30 cases covering sequence, choice, concurrency, loops, silent steps and duplicate labels. |
| T-132 | Exhaustive alignment checker for small cases | M | T-125 | Enumerates visible runs up to the proven length bound and returns the minimum cost; agrees with every hand-worked fixture. |
| T-133 | Conformance runner command with JSON report | S | T-130, T-131 | make conformance prints pass/total per suite; JSON report for CI. |

## Filtering and variants

| ID | Task | Size | Depends on | Done when |
|----|------|------|------------|-----------|
| T-201 | Trace variant grouping | S | T-101 | Done. Variants sorted by count; unit test. |
| T-202 | Filter by time window (contained, intersecting, started, completed) | M | T-101 | Each mode matches hand-checked cases; filters return new logs. |
| T-203 | Filter by case attribute and event attribute | M | T-106 | Typed comparisons; combined with AND/OR; tests per type. |
| T-204 | Filter by variant coverage (top N variants, top p% of cases) | S | T-201 | Coverage filter keeps exactly the expected cases. |
| T-205 | Filter by follows relation (a eventually/directly followed by b) | M | T-101 | Positive and negative forms; matches hand-checked log. |
| T-206 | Filter by endpoints (start/end activities) | S | T-101 | Cases not starting/ending with given activities removed. |
| T-207 | Filter by throughput time and event count | S | T-801 | Range filters on case duration and length. |
| T-208 | Filter pipeline with undo and shareable filter definition | M | T-202..T-207 | Filter stack serialises to JSON and replays to the same log. |
| T-209 | Variant similarity and clustering | L | T-201 | Edit-distance clustering groups near-identical variants; deterministic output. |
| T-210 | Variant explorer API with paging and per-variant statistics | M | T-201, T-801 | Returns counts, share, mean throughput per variant; pages of 100 in under 50 ms on 5M events. |

## Directly-follows graph and baseline discovery

| ID | Task | Size | Depends on | Done when |
|----|------|------|------------|-----------|
| T-301 | Directly-follows graph with frequency annotations | M | T-101 | Edge and node counts match a hand-counted log, including start and end. |
| T-302 | Performance annotations (mean, median, p90, min, max per edge) | M | T-301 | Hand-checked durations; exact median. |
| T-303 | DFG pruning by frequency with connectivity preserved | M | T-301 | Pruned graph keeps every node reachable from start and able to reach end. |
| T-304 | Footprint matrix (causality, parallel, choice) | S | T-301 | Matrix matches hand-derived footprints for 10 logs. |
| T-305 | Footprint-based baseline miner producing a place/transition net | L | T-304, T-125 | Rediscovers structured nets without short loops; known limitations documented and tested. |
| T-306 | Short-loop extension for the baseline miner | M | T-305 | Length-one and length-two loops rediscovered. |
| T-307 | DFG export (JSON and DOT) | S | T-301 | Stable output; golden files. |
| T-308 | Parallel DFG construction over case partitions | M | T-301 | Same result as single-threaded; at least 3x faster on 4 cores at 5M events. |

## Inductive discovery family

| ID | Task | Size | Depends on | Done when |
|----|------|------|------------|-----------|
| T-401 | Inductive miner: cut detection (sequence, exclusive, concurrent, loop) | XL | T-301, T-121 | Each cut type found on hand-made DFGs; maximal cuts chosen as specified. |
| T-402 | Inductive miner: log splitting per cut | L | T-401 | Split sublogs match hand-split logs for each operator. |
| T-403 | Inductive miner: base cases and fall-throughs | L | T-402 | Empty traces, single activity, activity-once-per-trace, tau-loop and flower fall-throughs tested. |
| T-404 | Rediscovery bar for noise-free fixtures | L | T-403, T-130 | All noise-free rediscovery fixtures produce language-equivalent trees. |
| T-405 | Process tree canonicalisation and reduction | M | T-121 | Equivalent trees reduce to the same canonical form; associativity and tau rules tested. |
| T-406 | Infrequent-behaviour variant with cut filtering threshold | L | T-404 | Noise fixtures meet fitness and precision thresholds. |
| T-407 | Infrequent-behaviour fall-throughs | M | T-406 | Fall-through filtering tested on noisy logs. |
| T-408 | Directly-follows based variant (works on the DFG only) | L | T-404 | Same results as base variant on complete logs; runs on 5M events within budget. |
| T-409 | Lifecycle-aware discovery using start and complete events | L | T-103, T-404 | Concurrency detected from overlapping intervals. |
| T-410 | Frequency annotations on discovered trees | M | T-404 | Each node reports how many times it was executed in replay. |
| T-411 | Frequency-heuristic miner: dependency measures | L | T-301 | Dependency values match hand-computed formula on 5 logs. |
| T-412 | Heuristic miner: splits, joins and long-distance dependencies | L | T-411 | Produces a sound net on structured fixtures. |
| T-413 | Discovery parameter API and progress reporting | S | T-404 | Long runs report progress and can be cancelled. |
| T-414 | Discovery quality report (fitness, precision, size) per run | M | T-701, T-703 | Report generated for every discovery call. |

## Models

| ID | Task | Size | Depends on | Done when |
|----|------|------|------------|-----------|
| T-501 | Process tree to place/transition net conversion | M | T-121, T-125 | Converted nets have the same bounded language as the source tree. |
| T-502 | place/transition net to process tree conversion for block-structured nets | L | T-501 | Round trip tree → net → tree is language-equivalent. |
| T-503 | Reachability graph construction with state limit | M | T-125 | Correct graphs for hand-made nets; limit reported cleanly. |
| T-504 | Soundness check for workflow nets | L | T-503 | Detects deadlocks, livelocks, dead transitions and improper completion on fixtures. |
| T-505 | Net reduction rules preserving behaviour | M | T-125 | Silent-step reductions keep the language; tests per rule. |
| T-506 | BPMN-style model representation (tasks, gateways, flows) | M | T-121 | Trees and nets convert to the BPMN-style model; gateways match operators. |
| T-507 | Model import/export (standard net-exchange XML and own JSON) | M | T-125 | Round trip keeps places, transitions, arcs, markings. |
| T-508 | Model editor operations as immutable updates | M | T-506 | Add/remove/rewire produce new models; undo stack works. |
| T-509 | Bounded language equivalence for nets | M | T-503 | Net vs tree comparison up to length k. |
| T-510 | Model diff view data (added/removed edges and nodes) | S | T-506 | Diff of two models listed correctly. |
| T-511 | Language-size estimate and warning for huge models | S | T-123 | Warns before enumeration explodes. |
| T-512 | Model statistics (size, depth, control-flow complexity) | S | T-506 | Numbers match hand counts. |

## Conformance

| ID | Task | Size | Depends on | Done when |
|----|------|------|------------|-----------|
| T-601 | Synchronous product net construction | M | T-125 | Product of trace net and model net has the specified moves and costs. |
| T-602 | Token-based replay with missing/remaining/produced/consumed counts | L | T-125 | Counts match hand-worked replays; silent transition search bounded. |
| T-603 | Simplex LP solver (bounded variables, equality constraints) | XL | — | Solves textbook problems exactly; degenerate and infeasible cases detected. |
| T-604 | Marking-equation heuristic for alignments | L | T-603, T-601 | Heuristic never overestimates on fixtures (checked against exhaustive cost). |
| T-605 | A* alignment search | XL | T-601 | Costs equal the hand-worked expected cost on every alignment fixture. |
| T-606 | Optimality proof harness: A* vs exhaustive checker on random small cases | M | T-605, T-132 | 10,000 random (net, trace) pairs agree. |
| T-607 | Alignment caching across variants and prefixes | L | T-605 | Aligning a 5M-event log only aligns each variant once; reuse rate reported. |
| T-608 | Parallel alignment over variants | M | T-607 | Same results; near-linear speedup to 4 cores. |
| T-609 | Alignment output: move list, deviation summary per activity | M | T-605 | Per-activity log-only and model-only counts match fixtures. |
| T-610 | Custom cost functions (per activity, per move type) | M | T-605 | Fixtures with non-unit costs pass. |
| T-611 | Alignment throughput target | M | T-608 | At least 2,000 variant alignments per second on the medium benchmark model. |
| T-612 | Deviation explanation: where in the model each deviation happens | M | T-609 | Deviations mapped to model elements in the UI data. |
| T-613 | Prefix alignments for running cases | L | T-605 | Incomplete cases aligned without forcing completion. |
| T-614 | Conformance dashboard data (fitness distribution, top deviations) | M | T-609, T-701 | Endpoint returns histogram and top deviations. |
| T-615 | Conformance results stored and compared across models | S | T-614 | Two models compared on the same log. |
| T-616 | Time-boxed alignment with graceful fallback to replay | S | T-605, T-602 | Cases exceeding the budget report replay fitness and are flagged. |

## Quality metrics

| ID | Task | Size | Depends on | Done when |
|----|------|------|------------|-----------|
| T-701 | Alignment-based fitness | M | T-605 | Log fitness matches hand-computed values on fixtures. |
| T-702 | Replay-based fitness | S | T-602 | Matches hand-computed values. |
| T-703 | Precision via escaping edges | L | T-605 | Hand-computed precision on 8 small log/model pairs. |
| T-704 | Generalisation measure | M | T-605 | Matches definition in SPEC on fixtures. |
| T-705 | Simplicity measure | S | T-512 | Matches definition on fixtures. |
| T-706 | Noise thresholds for rediscovery bar | S | T-701, T-703, T-406 | Noisy fixtures report fitness and precision above thresholds. |
| T-707 | Metric caching keyed by log and model hash | S | T-701 | Repeat calls return cached values. |
| T-708 | Metric comparison report across discovery algorithms | M | T-414 | Table comparing miners on the fixture suite. |

## Analytics

| ID | Task | Size | Depends on | Done when |
|----|------|------|------------|-----------|
| T-801 | Throughput time per case with summary statistics | M | T-101 | Mean, median, p90 match hand values. |
| T-802 | Waiting time between activities (lifecycle-aware) | M | T-103 | Waiting vs service time split correctly. |
| T-803 | Bottleneck detection: ranked slow transitions and activities | L | T-302, T-802 | Injected bottleneck in generated log ranked first. |
| T-804 | Rework and loop detection per case | M | T-101 | Repeated activities counted per case and per activity. |
| T-805 | Arrival rate and work-in-progress over time | M | T-101 | WIP series matches hand-computed values. |
| T-806 | Handover-of-work social network | M | T-101 | Edge counts match hand-counted resource handovers. |
| T-807 | Resource workload and utilisation | M | T-806 | Hours per resource per period match hand values. |
| T-808 | Attribute impact analysis on throughput time | L | T-107, T-801 | Generated attribute with known effect detected. |
| T-809 | Case drill-down: events, timeline, alignment for one case | M | T-609 | Endpoint returns full case detail. |
| T-810 | Time-series of variants and process drift indicators | L | T-201 | Generated drift point located within one window. |
| T-811 | Analytics performance budgets at 5M events | L | T-801..T-806 | DFG < 400 ms, variants < 600 ms, throughput < 300 ms, bottlenecks < 800 ms on 4 cores. |
| T-812 | Analytics export (CSV) for all tables | S | T-801 | Exports match on-screen numbers. |

## Server and API

| ID | Task | Size | Depends on | Done when |
|----|------|------|------------|-----------|
| T-901 | HTTP server skeleton with health endpoint and static UI | S | — | Server starts, serves UI and /api/health. |
| T-902 | Log upload and import endpoints with progress | M | T-102, T-901 | Upload CSV, poll progress, get log summary. |
| T-903 | DFG and variant endpoints | S | T-301, T-210 | JSON matches library output. |
| T-904 | Discovery and conformance job endpoints | M | T-404, T-605 | Long jobs run in background with cancel. |
| T-905 | Analytics endpoints | M | T-801..T-807 | Each analytics table available as JSON. |
| T-906 | Consistent error envelope and input validation | S | T-901 | Bad input returns 4xx with clear message; tests per endpoint. |
| T-907 | Workspace persistence on disk | M | T-108 | Server restart keeps logs, models and results. |
| T-908 | API reference document | S | T-902..T-905 | Every endpoint documented with examples. |

## Web interface and layout

| ID | Task | Size | Depends on | Done when |
|----|------|------|------------|-----------|
| T-1001 | TypeScript build and app shell | S | T-901 | tsc builds; shell loads with navigation. |
| T-1002 | Log import screen with column mapping | M | T-109, T-1001 | Generated CSV imported through the UI (browser test). |
| T-1003 | Process map view of the DFG on canvas | L | T-903 | Nodes and edges drawn with counts; pan and zoom. |
| T-1004 | Layered graph layout: cycle removal and layering | L | T-1003 | Layouts deterministic; no node overlaps on fixtures. |
| T-1005 | Layered layout: crossing minimisation | L | T-1004 | Crossings reduced versus naive order on benchmark graphs. |
| T-1006 | Layered layout: coordinate assignment and edge routing | L | T-1005 | Straight, readable edges; golden screenshots. |
| T-1007 | Frequency and performance sliders on the process map | M | T-303, T-1003 | Sliders prune edges live within one frame. |
| T-1008 | Variant explorer screen | M | T-210, T-1001 | Paged variants with chevrons and statistics. |
| T-1009 | BPMN-style model rendering | L | T-506, T-1006 | Gateways and tasks rendered; layout reused. |
| T-1010 | Conformance overlay on the model | M | T-612, T-1009 | Deviations highlighted per element. |
| T-1011 | Conformance dashboard screen | M | T-614 | Histogram and deviation table. |
| T-1012 | Case drill-down screen | M | T-809 | Timeline and alignment for one case. |
| T-1013 | Analytics screens (throughput, bottlenecks, handovers) | L | T-905 | Charts and tables for each analytics endpoint. |
| T-1014 | Filter builder UI | M | T-208 | Filters added, reordered and removed; results update. |
| T-1015 | Animated replay of cases over the map | L | T-1003 | Tokens move along edges in time order; 60 fps with 1,000 tokens. |
| T-1016 | End-to-end browser tests for the main flow | M | T-1002..T-1012 | Import, discover, align and drill down in one scripted run. |

## Performance and concurrency

| ID | Task | Size | Depends on | Done when |
|----|------|------|------------|-----------|
| T-1101 | Benchmark harness with budget table | S | T-129 | make bench prints each measurement against its budget. |
| T-1102 | Worker pool for case-partitioned scans | M | T-101 | Shared by DFG, variants and analytics; deterministic merge. |
| T-1103 | Compact trace encoding for variant hashing | M | T-201 | Variant grouping at 5M events under budget. |
| T-1104 | Memory budget: 5M events under 400 MB | M | T-106 | Measured heap within budget. |
| T-1105 | Incremental DFG and variants after filter changes | L | T-208 | Filter changes update results without full rescans. |
| T-1106 | Alignment search memory pooling | M | T-605 | Allocation profile shows no per-node heap allocation in hot loop. |
| T-1107 | Profiling guide and pprof endpoints | S | T-901 | Documented and available behind a flag. |
| T-1108 | Load test: 20 concurrent API users on a 5M-event log | M | T-905 | p95 response under 300 ms for cached views. |
| T-1109 | Startup time with snapshot reload | S | T-108 | Server ready with a 5M-event workspace in under 3 s. |
| T-1110 | Performance regression check in CI | S | T-1101 | Fails when a budget regresses by more than 20%. |
