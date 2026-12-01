# Tracemine tasks

Every piece of remaining work, as numbered tasks. Sizes are relative: S, M, L, XL.
A task is done when its acceptance check passes. Tests that prove a task
are named after it (`TestT401CutDetection`, `BenchmarkT1102Scan`), so
`go test -run TestT401 ./...` shows its state. Tasks finished before this
convention keep their descriptive test names.
Rows whose "Done when" column starts with "Done." are already in the code. The
specification is in [`../SPEC.md`](../SPEC.md) and milestones in
[`../ROADMAP.md`](../ROADMAP.md).

## Log model and import

| ID | Task | Size | Depends on | Done when | Proved by |
|----|------|------|------------|-----------|-----------|
| T-101 | Columnar event log store, dictionary-encoded activities and resources | M | — | Done. Builder groups by case, stable-sorts by time; unit tests in internal/eventlog. | `TestT101*` in internal/eventlog |
| T-102 | CSV loader with column mapping and timestamp layouts | M | T-101 | Done. Missing columns, bad timestamps and empty keys fail with line numbers. | `TestT102*` in internal/eventlog |
| T-103 | CSV import of lifecycle start/complete pairs into events with duration | M | T-102 | Paired start/complete rows become one event with start and end; unpaired rows reported. | `TestT103*` in internal/eventlog |
| T-104 | Streaming XES import with extensions, globals and classifiers | L | T-101 | Loads a 1M-event generated XES file in bounded memory; classifier keys build activity names. | `TestT104*` in internal/eventlog |
| T-105 | XES export | M | T-104 | Round trip XES → log → XES keeps cases, events, timestamps and attributes. | `TestT105*` in internal/eventlog |
| T-106 | Typed attributes (string, int, float, time, bool) in columnar form | L | T-101 | Attributes stored per type; typed filters compare correctly; memory test shows no per-event maps. | `TestT106*` in internal/eventlog |
| T-107 | Case-level attributes | M | T-106 | Case attributes loaded from CSV/XES and queryable in filters and analytics. | `TestT107*` in internal/eventlog |
| T-108 | Binary snapshot format for fast reload | L | T-106 | 5M-event log saves and reloads at least 5x faster than CSV; checksum detects corruption. | `TestT108*` in internal/eventlog |
| T-109 | Import mapping wizard API: column profiling and suggestions | M | T-102 | Endpoint returns per-column type guesses, distinct counts and suggested mapping. | `TestT109*` in internal/eventlog |
| T-110 | Timezone and ambiguous-timestamp handling | S | T-102 | Offsets respected; naive timestamps use configured zone; DST tests pass. | `TestT110*` in internal/eventlog |
| T-111 | Activity relabelling and merging rules | S | T-101 | Rules map several labels to one; new log is produced without mutating the old one. | `TestT111*` in internal/eventlog |
| T-112 | Multiple logs per workspace with metadata | M | T-108 | Workspace lists logs with event, case and activity counts and load time. | `TestT112*` in internal/eventlog |

## Generator and fixtures

| ID | Task | Size | Depends on | Done when | Proved by |
|----|------|------|------------|-----------|-----------|
| T-121 | Process tree data model with parser and printer | M | — | Done. internal/ptree: parser, printer, round-trip tests. | `TestT121*` in internal/ptree, internal/pnet, internal/generate, internal/suite |
| T-122 | Process tree playout with seeded randomness | M | T-121 | Done. Seeded playout; uniform interleaving test. | `TestT122*` in internal/ptree, internal/pnet, internal/generate, internal/suite |
| T-123 | Bounded language enumeration of process trees | M | T-121 | Done. Language enumeration with hand-checked languages for 15 trees. | `TestT123*` in internal/ptree, internal/pnet, internal/generate, internal/suite |
| T-124 | Random ground-truth tree generator | M | T-121 | Done. RandomTree with deterministic seeds. | `TestT124*` in internal/ptree, internal/pnet, internal/generate, internal/suite |
| T-125 | place/transition net model, compact text format and firing rule | M | — | Done. internal/pnet: compact spec format, enabling and firing tests. | `TestT125*` in internal/ptree, internal/pnet, internal/generate, internal/suite |
| T-126 | place/transition net playout to final marking | S | T-125 | Done. Net playout with deadlock detection. | `TestT126*` in internal/ptree, internal/pnet, internal/generate, internal/suite |
| T-127 | Timestamps from per-activity duration distributions and resource pools | M | T-122 | Done. Log-normal durations and resource pools; mean-duration test. | `TestT127*` in internal/ptree, internal/pnet, internal/generate, internal/suite |
| T-128 | Noise injection: swaps, removals, insertions at configured rates | S | T-122 | Done. Noise injection; measured rate test. | `TestT128*` in internal/ptree, internal/pnet, internal/generate, internal/suite |
| T-129 | XES output for tmgen and 5M-event generation speed | S | T-127, T-105 | CSV output exists; add XES and generate 5M events to CSV in under 30 s on 4 cores. | `TestT129*` in internal/ptree, internal/pnet, internal/generate, internal/suite |
| T-130 | Rediscovery fixture suite (hand-designed and random trees, noise levels) | M | T-123, T-124 | Done. 31 fixtures (25 noise-free, 6 noisy); directly-follows completeness of every log checked in go test. | `TestT130*` in internal/ptree, internal/pnet, internal/generate, internal/suite |
| T-131 | Alignment fixture suite with hand-worked optimal costs | M | T-125 | Done. 48 cases over 13 nets, every cost proven by the exhaustive checker in go test. | `TestT131*` in internal/ptree, internal/pnet, internal/generate, internal/suite |
| T-132 | Exhaustive alignment checker for small cases | M | T-125 | Done. align.ExhaustiveCost with the 2|s|+k length bound. | `TestT132*` in internal/ptree, internal/pnet, internal/generate, internal/suite |
| T-133 | Conformance runner command with JSON report | S | T-130, T-131 | Done. cmd/conformance with -v, -json and -strict. | `TestT133*` in internal/ptree, internal/pnet, internal/generate, internal/suite |

## Filtering and variants

| ID | Task | Size | Depends on | Done when | Proved by |
|----|------|------|------------|-----------|-----------|
| T-201 | Trace variant grouping | S | T-101 | Done. Variants sorted by count; unit test. | `TestT201*` in internal/filter (new) |
| T-202 | Filter by time window (contained, intersecting, started, completed) | M | T-101 | Each mode matches hand-checked cases; filters return new logs. | `TestT202*` in internal/filter (new) |
| T-203 | Filter by case attribute and event attribute | M | T-106 | Typed comparisons; combined with AND/OR; tests per type. | `TestT203*` in internal/filter (new) |
| T-204 | Filter by variant coverage (top N variants, top p% of cases) | S | T-201 | Coverage filter keeps exactly the expected cases. | `TestT204*` in internal/filter (new) |
| T-205 | Filter by follows relation (a eventually/directly followed by b) | M | T-101 | Positive and negative forms; matches hand-checked log. | `TestT205*` in internal/filter (new) |
| T-206 | Filter by endpoints (start/end activities) | S | T-101 | Cases not starting/ending with given activities removed. | `TestT206*` in internal/filter (new) |
| T-207 | Filter by throughput time and event count | S | T-801 | Range filters on case duration and length. | `TestT207*` in internal/filter (new) |
| T-208 | Filter pipeline with undo and shareable filter definition | M | T-202..T-207 | Filter stack serialises to JSON and replays to the same log. | `TestT208*` in internal/filter (new) |
| T-209 | Variant similarity and clustering | L | T-201 | Edit-distance clustering groups near-identical variants; deterministic output. | `TestT209*` in internal/filter (new) |
| T-210 | Variant explorer API with paging and per-variant statistics | M | T-201, T-801 | Returns counts, share, mean throughput per variant; pages of 100 in under 50 ms on 5M events. | `TestT210*` in internal/filter (new) |

## Directly-follows graph and baseline discovery

| ID | Task | Size | Depends on | Done when | Proved by |
|----|------|------|------------|-----------|-----------|
| T-301 | Directly-follows graph with frequency annotations | M | T-101 | Done. internal/dfg with hand-counted test, including start and end counts and edge min, max and mean. | `TestT301*` in internal/dfg, internal/discovery |
| T-302 | Performance annotations (mean, median, p90, min, max per edge) | M | T-301 | Hand-checked durations; exact median. | `TestT302*` in internal/dfg, internal/discovery |
| T-303 | DFG pruning by frequency with connectivity preserved | M | T-301 | Pruned graph keeps every node reachable from start and able to reach end. | `TestT303*` in internal/dfg, internal/discovery |
| T-304 | Footprint matrix (causality, parallel, choice) | S | T-301 | Matrix matches hand-derived footprints for 10 logs. | `TestT304*` in internal/dfg, internal/discovery |
| T-305 | Footprint-based baseline miner producing a place/transition net | L | T-304, T-125 | Rediscovers structured nets without short loops; known limitations documented and tested. | `TestT305*` in internal/dfg, internal/discovery |
| T-306 | Short-loop extension for the baseline miner | M | T-305 | Length-one and length-two loops rediscovered. | `TestT306*` in internal/dfg, internal/discovery |
| T-307 | DFG export (JSON and DOT) | S | T-301 | Stable output; golden files. | `TestT307*` in internal/dfg, internal/discovery |
| T-308 | Parallel DFG construction over case partitions | M | T-301 | Same result as single-threaded; at least 3x faster on 4 cores at 5M events. | `TestT308*` in internal/dfg, internal/discovery |

## Inductive discovery family

| ID | Task | Size | Depends on | Done when | Proved by |
|----|------|------|------------|-----------|-----------|
| T-401 | Inductive miner: cut detection (sequence, exclusive, concurrent, loop) | XL | T-301, T-121 | Each cut type found on hand-made DFGs; maximal cuts chosen as specified. | `TestT401*` in internal/discovery + `make conformance` (rediscovery) |
| T-402 | Inductive miner: log splitting per cut | L | T-401 | Split sublogs match hand-split logs for each operator. | `TestT402*` in internal/discovery + `make conformance` (rediscovery) |
| T-403 | Inductive miner: base cases and fall-throughs | L | T-402 | Empty traces, single activity, activity-once-per-trace, tau-loop and flower fall-throughs tested. | `TestT403*` in internal/discovery + `make conformance` (rediscovery) |
| T-404 | Rediscovery bar for noise-free fixtures | L | T-403, T-130 | All noise-free rediscovery fixtures produce language-equivalent trees. | `TestT404*` in internal/discovery + `make conformance` (rediscovery) |
| T-405 | Process tree canonicalisation and reduction | M | T-121 | Equivalent trees reduce to the same canonical form; associativity and tau rules tested. | `TestT405*` in internal/discovery + `make conformance` (rediscovery) |
| T-406 | Infrequent-behaviour variant with cut filtering threshold | L | T-404 | Noise fixtures meet fitness and precision thresholds. | `TestT406*` in internal/discovery + `make conformance` (rediscovery) |
| T-407 | Infrequent-behaviour fall-throughs | M | T-406 | Fall-through filtering tested on noisy logs. | `TestT407*` in internal/discovery + `make conformance` (rediscovery) |
| T-408 | Directly-follows based variant (works on the DFG only) | L | T-404 | Same results as base variant on complete logs; runs on 5M events within budget. | `TestT408*` in internal/discovery + `make conformance` (rediscovery) |
| T-409 | Lifecycle-aware discovery using start and complete events | L | T-103, T-404 | Concurrency detected from overlapping intervals. | `TestT409*` in internal/discovery + `make conformance` (rediscovery) |
| T-410 | Frequency annotations on discovered trees | M | T-404 | Each node reports how many times it was executed in replay. | `TestT410*` in internal/discovery + `make conformance` (rediscovery) |
| T-411 | Frequency-heuristic miner: dependency measures | L | T-301 | Dependency values match hand-computed formula on 5 logs. | `TestT411*` in internal/discovery + `make conformance` (rediscovery) |
| T-412 | Heuristic miner: splits, joins and long-distance dependencies | L | T-411 | Produces a sound net on structured fixtures. | `TestT412*` in internal/discovery + `make conformance` (rediscovery) |
| T-413 | Discovery parameter API and progress reporting | S | T-404 | Long runs report progress and can be cancelled. | `TestT413*` in internal/discovery + `make conformance` (rediscovery) |
| T-414 | Discovery quality report (fitness, precision, size) per run | M | T-701, T-703 | Report generated for every discovery call. | `TestT414*` in internal/discovery + `make conformance` (rediscovery) |

## Models

| ID | Task | Size | Depends on | Done when | Proved by |
|----|------|------|------------|-----------|-----------|
| T-501 | Process tree to place/transition net conversion | M | T-121, T-125 | Converted nets have the same bounded language as the source tree. | `TestT501*` in internal/ptree, internal/pnet |
| T-502 | place/transition net to process tree conversion for block-structured nets | L | T-501 | Round trip tree → net → tree is language-equivalent. | `TestT502*` in internal/ptree, internal/pnet |
| T-503 | Reachability graph construction with state limit | M | T-125 | Correct graphs for hand-made nets; limit reported cleanly. | `TestT503*` in internal/ptree, internal/pnet |
| T-504 | Soundness check for workflow nets | L | T-503 | Detects deadlocks, livelocks, dead transitions and improper completion on fixtures. | `TestT504*` in internal/ptree, internal/pnet |
| T-505 | Net reduction rules preserving behaviour | M | T-125 | Silent-step reductions keep the language; tests per rule. | `TestT505*` in internal/ptree, internal/pnet |
| T-506 | BPMN-style model representation (tasks, gateways, flows) | M | T-121 | Trees and nets convert to the BPMN-style model; gateways match operators. | `TestT506*` in internal/ptree, internal/pnet |
| T-507 | Model import/export (standard net-exchange XML and own JSON) | M | T-125 | Round trip keeps places, transitions, arcs, markings. | `TestT507*` in internal/ptree, internal/pnet |
| T-508 | Model editor operations as immutable updates | M | T-506 | Add/remove/rewire produce new models; undo stack works. | `TestT508*` in internal/ptree, internal/pnet |
| T-509 | Bounded language equivalence for nets | M | T-503 | Net vs tree comparison up to length k. | `TestT509*` in internal/ptree, internal/pnet |
| T-510 | Model diff view data (added/removed edges and nodes) | S | T-506 | Diff of two models listed correctly. | `TestT510*` in internal/ptree, internal/pnet |
| T-511 | Language-size estimate and warning for huge models | S | T-123 | Warns before enumeration explodes. | `TestT511*` in internal/ptree, internal/pnet |
| T-512 | Model statistics (size, depth, control-flow complexity) | S | T-506 | Numbers match hand counts. | `TestT512*` in internal/ptree, internal/pnet |

## Conformance

| ID | Task | Size | Depends on | Done when | Proved by |
|----|------|------|------------|-----------|-----------|
| T-601 | Synchronous product net construction | M | T-125 | Product of trace net and model net has the specified moves and costs. | `TestT601*` in internal/align, internal/lp, internal/quality + `make conformance` (alignment) |
| T-602 | Token-based replay with missing/remaining/produced/consumed counts | L | T-125 | Counts match hand-worked replays; silent transition search bounded. | `TestT602*` in internal/align, internal/lp, internal/quality + `make conformance` (alignment) |
| T-603 | Simplex LP solver (bounded variables, equality constraints) | XL | — | Solves textbook problems exactly; degenerate and infeasible cases detected. | `TestT603*` in internal/align, internal/lp, internal/quality + `make conformance` (alignment) |
| T-604 | Marking-equation heuristic for alignments | L | T-603, T-601 | Heuristic never overestimates on fixtures (checked against exhaustive cost). | `TestT604*` in internal/align, internal/lp, internal/quality + `make conformance` (alignment) |
| T-605 | A* alignment search | XL | T-601 | Costs equal the hand-worked expected cost on every alignment fixture. | `TestT605*` in internal/align, internal/lp, internal/quality + `make conformance` (alignment) |
| T-606 | Optimality proof harness: A* vs exhaustive checker on random small cases | M | T-605, T-132 | 10,000 random (net, trace) pairs agree. | `TestT606*` in internal/align, internal/lp, internal/quality + `make conformance` (alignment) |
| T-607 | Alignment caching across variants and prefixes | L | T-605 | Aligning a 5M-event log only aligns each variant once; reuse rate reported. | `TestT607*` in internal/align, internal/lp, internal/quality + `make conformance` (alignment) |
| T-608 | Parallel alignment over variants | M | T-607 | Same results; near-linear speedup to 4 cores. | `TestT608*` in internal/align, internal/lp, internal/quality + `make conformance` (alignment) |
| T-609 | Alignment output: move list, deviation summary per activity | M | T-605 | Per-activity log-only and model-only counts match fixtures. | `TestT609*` in internal/align, internal/lp, internal/quality + `make conformance` (alignment) |
| T-610 | Custom cost functions (per activity, per move type) | M | T-605 | Fixtures with non-unit costs pass. | `TestT610*` in internal/align, internal/lp, internal/quality + `make conformance` (alignment) |
| T-611 | Alignment throughput target | M | T-608 | At least 2,000 variant alignments per second on the medium benchmark model. | `TestT611*` in internal/align, internal/lp, internal/quality + `make conformance` (alignment) |
| T-612 | Deviation explanation: where in the model each deviation happens | M | T-609 | Deviations mapped to model elements in the UI data. | `TestT612*` in internal/align, internal/lp, internal/quality + `make conformance` (alignment) |
| T-613 | Prefix alignments for running cases | L | T-605 | Incomplete cases aligned without forcing completion. | `TestT613*` in internal/align, internal/lp, internal/quality + `make conformance` (alignment) |
| T-614 | Conformance dashboard data (fitness distribution, top deviations) | M | T-609, T-701 | Endpoint returns histogram and top deviations. | `TestT614*` in internal/align, internal/lp, internal/quality + `make conformance` (alignment) |
| T-615 | Conformance results stored and compared across models | S | T-614 | Two models compared on the same log. | `TestT615*` in internal/align, internal/lp, internal/quality + `make conformance` (alignment) |
| T-616 | Time-boxed alignment with graceful fallback to replay | S | T-605, T-602 | Cases exceeding the budget report replay fitness and are flagged. | `TestT616*` in internal/align, internal/lp, internal/quality + `make conformance` (alignment) |

## Quality metrics

| ID | Task | Size | Depends on | Done when | Proved by |
|----|------|------|------------|-----------|-----------|
| T-701 | Alignment-based fitness | M | T-605 | Log fitness matches hand-computed values on fixtures. | `TestT701*` in internal/quality |
| T-702 | Replay-based fitness | S | T-602 | Matches hand-computed values. | `TestT702*` in internal/quality |
| T-703 | Precision via escaping edges | L | T-605 | Hand-computed precision on 8 small log/model pairs. | `TestT703*` in internal/quality |
| T-704 | Generalisation measure | M | T-605 | Matches definition in SPEC on fixtures. | `TestT704*` in internal/quality |
| T-705 | Simplicity measure | S | T-512 | Matches definition on fixtures. | `TestT705*` in internal/quality |
| T-706 | Noise thresholds for rediscovery bar | S | T-701, T-703, T-406 | Noisy fixtures report fitness and precision above thresholds. | `TestT706*` in internal/quality |
| T-707 | Metric caching keyed by log and model hash | S | T-701 | Repeat calls return cached values. | `TestT707*` in internal/quality |
| T-708 | Metric comparison report across discovery algorithms | M | T-414 | Table comparing miners on the fixture suite. | `TestT708*` in internal/quality |

## Analytics

| ID | Task | Size | Depends on | Done when | Proved by |
|----|------|------|------------|-----------|-----------|
| T-801 | Throughput time per case with summary statistics | M | T-101 | Mean, median, p90 match hand values. | `TestT801*` in internal/analytics |
| T-802 | Waiting time between activities (lifecycle-aware) | M | T-103 | Waiting vs service time split correctly. | `TestT802*` in internal/analytics |
| T-803 | Bottleneck detection: ranked slow transitions and activities | L | T-302, T-802 | Injected bottleneck in generated log ranked first. | `TestT803*` in internal/analytics |
| T-804 | Rework and loop detection per case | M | T-101 | Repeated activities counted per case and per activity. | `TestT804*` in internal/analytics |
| T-805 | Arrival rate and work-in-progress over time | M | T-101 | WIP series matches hand-computed values. | `TestT805*` in internal/analytics |
| T-806 | Handover-of-work social network | M | T-101 | Edge counts match hand-counted resource handovers. | `TestT806*` in internal/analytics |
| T-807 | Resource workload and utilisation | M | T-806 | Hours per resource per period match hand values. | `TestT807*` in internal/analytics |
| T-808 | Attribute impact analysis on throughput time | L | T-107, T-801 | Generated attribute with known effect detected. | `TestT808*` in internal/analytics |
| T-809 | Case drill-down: events, timeline, alignment for one case | M | T-609 | Endpoint returns full case detail. | `TestT809*` in internal/analytics |
| T-810 | Time-series of variants and process drift indicators | L | T-201 | Generated drift point located within one window. | `TestT810*` in internal/analytics |
| T-811 | Analytics performance budgets at 5M events | L | T-801..T-806 | make bench passes: DFG < 60 ms, variants < 150 ms, throughput < 25 ms, bottlenecks < 250 ms at 5M events on 4 cores. | `TestT811*` in internal/analytics |
| T-812 | Analytics export (CSV) for all tables | S | T-801 | Exports match on-screen numbers. | `TestT812*` in internal/analytics |

## Server and API

| ID | Task | Size | Depends on | Done when | Proved by |
|----|------|------|------------|-----------|-----------|
| T-901 | HTTP server skeleton with health endpoint and static UI | S | — | Done. internal/server with envelope, health, log, dfg, variants, throughput. | `TestT901*` in internal/server |
| T-902 | Log upload and import endpoints with progress | M | T-102, T-901 | Upload CSV, poll progress, get log summary. | `TestT902*` in internal/server |
| T-903 | DFG and variant endpoints | S | T-301, T-210 | JSON matches library output. | `TestT903*` in internal/server |
| T-904 | Discovery and conformance job endpoints | M | T-404, T-605 | Long jobs run in background with cancel. | `TestT904*` in internal/server |
| T-905 | Analytics endpoints | M | T-801..T-807 | Each analytics table available as JSON. | `TestT905*` in internal/server |
| T-906 | Consistent error envelope and input validation | S | T-901 | Bad input returns 4xx with clear message; tests per endpoint. | `TestT906*` in internal/server |
| T-907 | Workspace persistence on disk | M | T-108 | Server restart keeps logs, models and results. | `TestT907*` in internal/server |
| T-908 | API reference document | S | T-902..T-905 | Every endpoint documented with examples. | `TestT908*` in internal/server |

## Web interface and layout

| ID | Task | Size | Depends on | Done when | Proved by |
|----|------|------|------------|-----------|-----------|
| T-1001 | TypeScript build and app shell | S | T-901 | tsc builds; shell loads with navigation. | `TestT1001*` in web/ + browser tests in tests/e2e (new) |
| T-1002 | Log import screen with column mapping | M | T-109, T-1001 | Generated CSV imported through the UI (browser test). | `TestT1002*` in web/ + browser tests in tests/e2e (new) |
| T-1003 | Process map view of the DFG on canvas | L | T-903 | Nodes and edges drawn with counts; pan and zoom. | `TestT1003*` in web/ + browser tests in tests/e2e (new) |
| T-1004 | Layered graph layout: cycle removal and layering | L | T-1003 | Layouts deterministic; no node overlaps on fixtures. | `TestT1004*` in web/ + browser tests in tests/e2e (new) |
| T-1005 | Layered layout: crossing minimisation | L | T-1004 | Crossings reduced versus naive order on benchmark graphs. | `TestT1005*` in web/ + browser tests in tests/e2e (new) |
| T-1006 | Layered layout: coordinate assignment and edge routing | L | T-1005 | Straight, readable edges; golden screenshots. | `TestT1006*` in web/ + browser tests in tests/e2e (new) |
| T-1007 | Frequency and performance sliders on the process map | M | T-303, T-1003 | Sliders prune edges live within one frame. | `TestT1007*` in web/ + browser tests in tests/e2e (new) |
| T-1008 | Variant explorer screen | M | T-210, T-1001 | Paged variants with chevrons and statistics. | `TestT1008*` in web/ + browser tests in tests/e2e (new) |
| T-1009 | BPMN-style model rendering | L | T-506, T-1006 | Gateways and tasks rendered; layout reused. | `TestT1009*` in web/ + browser tests in tests/e2e (new) |
| T-1010 | Conformance overlay on the model | M | T-612, T-1009 | Deviations highlighted per element. | `TestT1010*` in web/ + browser tests in tests/e2e (new) |
| T-1011 | Conformance dashboard screen | M | T-614 | Histogram and deviation table. | `TestT1011*` in web/ + browser tests in tests/e2e (new) |
| T-1012 | Case drill-down screen | M | T-809 | Timeline and alignment for one case. | `TestT1012*` in web/ + browser tests in tests/e2e (new) |
| T-1013 | Analytics screens (throughput, bottlenecks, handovers) | L | T-905 | Charts and tables for each analytics endpoint. | `TestT1013*` in web/ + browser tests in tests/e2e (new) |
| T-1014 | Filter builder UI | M | T-208 | Filters added, reordered and removed; results update. | `TestT1014*` in web/ + browser tests in tests/e2e (new) |
| T-1015 | Animated replay of cases over the map | L | T-1003 | Tokens move along edges in time order; 60 fps with 1,000 tokens. | `TestT1015*` in web/ + browser tests in tests/e2e (new) |
| T-1016 | End-to-end browser tests for the main flow | M | T-1002..T-1012 | Import, discover, align and drill down in one scripted run. | `TestT1016*` in web/ + browser tests in tests/e2e (new) |

## Performance and concurrency

| ID | Task | Size | Depends on | Done when | Proved by |
|----|------|------|------------|-----------|-----------|
| T-1101 | Benchmark harness with budget table | S | T-129 | Done. cmd/tmbench prints each measurement against its budget. | `TestT1101*` in `make bench` + package benchmarks |
| T-1102 | Worker pool for case-partitioned scans | M | T-101 | Shared by DFG, variants and analytics; deterministic merge. | `TestT1102*` in `make bench` + package benchmarks |
| T-1103 | Compact trace encoding for variant hashing | M | T-201 | Variant grouping at 5M events under budget. | `TestT1103*` in `make bench` + package benchmarks |
| T-1104 | Memory budget: 5M events under 400 MB | M | T-106 | Measured heap within budget. | `TestT1104*` in `make bench` + package benchmarks |
| T-1105 | Incremental DFG and variants after filter changes | L | T-208 | Filter changes update results without full rescans. | `TestT1105*` in `make bench` + package benchmarks |
| T-1106 | Alignment search memory pooling | M | T-605 | Allocation profile shows no per-node heap allocation in hot loop. | `TestT1106*` in `make bench` + package benchmarks |
| T-1107 | Profiling guide and pprof endpoints | S | T-901 | Documented and available behind a flag. | `TestT1107*` in `make bench` + package benchmarks |
| T-1108 | Load test: 20 concurrent API users on a 5M-event log | M | T-905 | p95 response under 300 ms for cached views. | `TestT1108*` in `make bench` + package benchmarks |
| T-1109 | Startup time with snapshot reload | S | T-108 | Server ready with a 5M-event workspace in under 3 s. | `TestT1109*` in `make bench` + package benchmarks |
| T-1110 | Performance regression check in CI | S | T-1101 | Fails when a budget regresses by more than 20%. | `TestT1110*` in `make bench` + package benchmarks |
