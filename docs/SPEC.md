# Tracemine specification

This document is normative. Section numbers are stable and are referenced
from code comments, tasks and tests. "Must" marks a requirement that a test
can check.

## 1. Scope and terms

1.1. Tracemine discovers process models from event logs, checks logs
against models, and analyses performance. It runs offline, as a single Go
binary using only the standard library, plus a static web interface.

1.2. Terms:

* **Activity**: a named step of a process, for example "approve invoice".
* **Event**: one occurrence of an activity in a case, with a timestamp.
* **Case**: one execution of the process, for example one invoice.
* **Trace**: the sequence of activities of one case, ordered by time.
* **Variant**: a distinct trace together with all cases that follow it.
* **Model**: a process tree (§3) or a place/transition net (§4).

## 2. Event log model

2.1. An event has a case identifier, an activity, a timestamp with
millisecond precision, an optional resource, and optional attributes.

2.2. A log groups events by case. Cases keep the order of their first
appearance in the input. Within a case, events are ordered by timestamp;
events with equal timestamps keep their input order (stable sort).

2.3. **CSV import.** The first row is a header. A mapping names the case,
activity and timestamp columns (required) and the resource and attribute
columns (optional). Timestamps are parsed with a configured layout or, when
none is given, with RFC 3339 and the layouts in `DefaultTimeLayouts`. A row
with an empty case or activity, or an unparseable timestamp, must fail the
import with its line number.

2.4. **XES import.** The importer must stream the document, support the
concept, time, lifecycle and org extensions, global attributes, and
classifiers. By default only events with lifecycle transition "complete"
are kept, and the activity name is `concept:name`.

2.5. **Attributes** are stored per column, never as per-event maps, and are
typed as string, integer, float, time or boolean (T-106). Case attributes
are stored per case (T-107).

2.6. The in-memory log is immutable. Filters (§7.7) produce new logs.

## 3. Process trees

3.1. **Syntax.**

```
node  := label | "tau" | op "(" node { "," node } ")"
op    := "seq" | "xor" | "and" | "loop"
label := [A-Za-z0-9_.-]+  |  '"' any characters except '"' '"'
```

`seq`, `xor` and `and` take two or more children. `loop` takes exactly two:
the do part and the redo part. Reserved words used as labels must be
quoted. Printing a parsed tree must reproduce the input up to whitespace
after commas.

3.2. **Semantics.** The language L(n) of a node is a set of traces:

* L(a) = {⟨a⟩}; L(tau) = {⟨⟩}.
* L(seq(n1..nk)) = concatenations t1·…·tk with ti ∈ L(ni).
* L(xor(n1..nk)) = L(n1) ∪ … ∪ L(nk).
* L(and(n1..nk)) = all interleavings of t1..tk with ti ∈ L(ni).
* L(loop(d, r)) = { d0·r1·d1·…·rm·dm : m ≥ 0, di ∈ L(d), ri ∈ L(r) }.

3.3. **Bounded language.** `Language(n, k, limit)` returns exactly the
traces of L(n) with at most k events, sorted, and must fail with
`ErrLanguageTooLarge` when an intermediate set exceeds `limit`. Two trees
are k-equivalent when their bounded languages are equal.

3.4. **Playout.** Exclusive choices pick each child with equal
probability. A loop takes another iteration with the configured redo
probability, up to a cap. Concurrent children are played independently and
merged by a uniformly random interleaving. Every played trace must belong
to L(n).

3.5. **Random trees.** `RandomTree` produces trees with distinct activity
labels a, b, c, …, an operator mix given by weights, and an optional chance
of turning a leaf directly under a sequence into `xor(leaf, tau)`. A loop is
never a direct child of another loop. The same seed must give the same
tree.

3.6. **Canonical form** (T-405). Nested operators of the same kind are
flattened (except loop), children of `xor` and `and` are sorted by their
printed form, `tau` children of `seq` and `and` are removed, duplicate
`tau` children of `xor` are merged, and single-child operators are
replaced by their child. Canonicalisation must preserve the language.

## 4. Place/transition nets

4.1. A net has places, transitions and arcs. Each transition is either
labelled with an activity or silent. Several transitions may share a
label. A net has an initial marking and a final marking.

4.2. A transition is enabled when every input place holds at least as many
tokens as arcs from it. Firing removes those tokens and adds one token per
output arc. A complete run fires transitions from the initial marking until
the final marking is reached. Its trace is the sequence of labels of the
visible transitions.

4.3. **Tree conversion** (T-501, T-502). Converting a tree to a net and
back must preserve the bounded language. The net is a workflow net: one
source place, one sink place, every node on a path between them.

4.4. **Soundness** (T-504). A workflow net is sound when the final marking
is reachable from every reachable marking, the final marking is the only
reachable marking that marks the sink, and every transition can fire in
some run. The check explores the reachability graph up to a state limit
and must report which property failed.

4.5. **Text format.** Fixtures describe nets as JSON:

```json
{"transitions": ["t1 a: p0 -> p1, p2", "t2 tau: p1 -> p3"],
 "initial": ["p0"], "final": ["p3"]}
```

A place repeated in a list is an arc of weight two; `tau` marks a silent
transition.

## 5. Conformance

5.1. **Moves.** An alignment between a trace and a net is a sequence of
moves: synchronous (event and transition with the same label), log-only
(event without transition), model-only (visible transition without event)
and silent (silent transition). The log side, read in order, must equal
the trace; the model side must be a complete run.

5.2. **Token replay** (T-602). Replay fires each event's transition,
creating missing tokens when needed, and counts produced, consumed, missing
and remaining tokens. Silent transitions may be fired to enable the next
event, with a bounded search. Replay fitness is
½(1 − m/c) + ½(1 − r/p).

5.3. **Synchronous product** (T-601). The product of the trace net and the
model net has one transition per move type in §5.1. Its states are pairs of
trace position and model marking.

5.4. **Marking-equation heuristic** (T-604). For a state, the heuristic is
the optimum of the linear relaxation of the marking equation: minimise
the cost of a firing vector x ≥ 0 such that the state's marking plus the
incidence matrix times x equals the final marking. It is solved with the
built-in simplex solver (§5.8). The heuristic must never exceed the true
remaining cost.

5.5. **A\* search** (T-605). The search finds a minimum-cost path from the
initial to the final product state. With the standard cost function,
synchronous and silent moves cost 0 and log-only and visible model-only
moves cost 1. Custom costs per activity and move type are allowed
(T-610). Returned alignments must be optimal.

5.6. **Exhaustive checker.** With unit costs, aligning trace s with a model
run whose visible trace is g costs |s| + |g| − 2·LCS(s, g). If k is the
fewest visible steps of any complete run, the optimal cost is at most
|s| + k, and any run with more than 2|s| + k visible steps costs more, so
enumerating runs up to that length is exhaustive. `ExhaustiveCost`
implements this independently of the A\* code and is the reference for
fixtures and randomised optimality tests (T-606).

5.7. **Caching** (T-607). Alignments depend only on the variant, so each
variant is aligned once. Prefix sharing between variants may be used as
long as results stay optimal.

5.8. **Linear programming** (T-603). The solver handles equality
constraints with bounded variables using the bounded simplex method with
an anti-cycling rule. It must detect infeasible and unbounded problems.

## 6. Discovery

6.1. **Directly-follows graph.** Nodes are activities with event counts,
start counts and end counts. An edge a→b counts how often b directly
follows a within a case, with total, minimum and maximum time between the
two events. Pruning (T-303) must keep every remaining node on a path from
a start activity to an end activity.

6.2. **Footprint baseline** (T-305). From the directly-follows relation >,
derive causality (a > b and not b > a), parallelism (both directions) and
choice (neither). Places are created for maximal pairs of activity sets
(A, B) where every a ∈ A causes every b ∈ B and the members of A, and of B,
are pairwise in choice. Known limitations (short loops, silent steps) must
be documented by tests.

6.3. **Inductive discovery, base** (T-401 to T-404). Recursively: detect a
cut of the directly-follows graph in the order exclusive, sequence,
concurrent, loop; split the log by the cut; recurse on each sublog. Base
cases handle the empty log, empty traces and single activities.
Fall-throughs (activity once per trace, activity concurrent, tau loop,
flower model) apply when no cut exists. On a log that contains every
directly-follows pair of the source tree, the result must be
language-equivalent to a source tree that has distinct labels and no
silent steps in loop do parts.

6.4. **Infrequent-behaviour variant** (T-406, T-407). Before detecting
cuts, edges whose frequency is below the noise threshold times the
strongest outgoing edge of their source are removed. Splitting assigns
deviating events to the best-matching sublog.

6.5. **Directly-follows variant** (T-408). The recursion works on
directly-follows graphs only, never on the log, so memory and time depend
on the number of activities, not events.

6.6. **Frequency-heuristic miner** (T-411, T-412). The dependency measure
of a→b is (|a>b| − |b>a|) / (|a>b| + |b>a| + 1), with separate measures
for length-one and length-two loops. Splits and joins are classified as
exclusive or parallel by the and-measure.

## 7. Analytics

7.1. **Variants** are ordered by descending case count, ties broken by the
activity sequence.

7.2. **Waiting and service time** (T-802). With lifecycle start and
complete events, service time is complete minus start and waiting time is
start minus the previous complete in the same case.

7.3. **Bottlenecks** (T-803). Each edge and activity is scored by its
total time in excess of its median, summed over cases. The top items are
returned with their distribution summaries.

7.4. **Rework** (T-804): an activity that occurs more than once in a case.

7.5. **Handover of work** (T-806): an edge r1→r2 counts how often an event
by r2 directly follows an event by r1 in the same case, with r1 ≠ r2.

7.6. **Work in progress** (T-805): the number of cases with first event
at or before t and last event after t.

7.7. **Filters** (T-202 to T-208) take a log and return a new log. They
compose, serialise to JSON, and replay to the same result.

## 8. Log generation

8.1. Logs are simulated from a tree or net with a seeded random source.
The same model, configuration and seed must produce the same log.

8.2. Case arrivals follow an exponential distribution. Each activity's
duration is log-normal with a mean between 5 and 120 minutes derived from
the label and a configurable spread. Each activity has a pool of 2 to 5
resources, also derived from the label.

8.3. Noise is applied per case: with the configured probabilities, one
adjacent swap, one removal and one insertion of a random activity from the
model's alphabet. Timestamps are assigned after noise.

## 9. Quality metrics

9.1. **Fitness** (T-701): 1 − (total alignment cost) / (total cost of the
worst alignment), where the worst alignment of a trace moves every event
on the log only and takes the cheapest complete model run on the model
only.

9.2. **Precision** (T-703): over the states visited by the aligned model
runs, the share of enabled behaviour that the log actually uses; escaping
edges are enabled visible transitions never taken from that state.

9.3. **Generalisation** (T-704): 1 − (1/|N|) Σ (√(#executions of n))⁻¹ over
model nodes n.

9.4. **Simplicity** (T-705): 1 / (1 + (mean arc degree − 2)) for nets of
mean degree at least two, otherwise 1.

## 10. Conformance suites

10.1. **Rediscovery.** `testdata/conformance/rediscovery/cases.json` lists
ground-truth trees, case counts and bounds. For a noise-free case, the
inductive base variant must return a tree whose bounded language equals
the source's. For a noisy case, the infrequent variant's model must reach
the stated fitness and precision. `go test` checks that every fixture
parses, is enumerable within its bound, and that each noise-free log shows
every directly-follows pair of its source.

10.2. **Optimal alignment.** `testdata/conformance/alignment/cases.json`
lists nets, traces and hand-worked optimal costs. The A\* search must
return exactly that cost with a consistent move sequence. `go test` proves
every expected cost with the exhaustive checker (§5.6).

10.3. `make conformance` prints pass/total per suite. The project is done
when both suites pass in full.

## 11. HTTP API

11.1. Every response is JSON in the envelope `{"ok": true, "data": …}` or
`{"ok": false, "error": "…", "task": "T-…"}`. Unimplemented features answer
501 with the task that will add them.

11.2. Endpoints: `GET /api/health`, `GET /api/log`, `GET /api/dfg`,
`GET /api/variants?limit=n` (1 ≤ n ≤ 10000), `GET /api/throughput`.
Planned: discovery and alignment jobs (T-904), analytics (T-905), import
(T-902).

## 12. Performance budgets

12.1. On a generated log of 5,000,000 events, on four cores, `make bench`
must report:

| Measurement | Budget |
|-------------|--------|
| Directly-follows graph | 60 ms |
| Variant grouping | 150 ms |
| Throughput summary | 25 ms |
| Bottleneck ranking | 250 ms |

Budgets scale linearly when a smaller log is used.

12.2. Alignment must reach at least 2,000 variant alignments per second on
the benchmark net in `cmd/tmbench`, with 30% swap, removal and insertion
noise.

12.3. A log of 5,000,000 events must fit in 400 MB of heap (T-1104).
