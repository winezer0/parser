# ValueFlow Refactor Review

## Review conclusion

The parser-side refactor is substantially complete. BaseValueFlow and optional
FullValueFlow are implemented for the supported language handlers, and the
parser keeps FullValueFlow disabled by default.

The implementation has now addressed the identified correctness issues in the
`mgsast` and `codeindex` integration layers. Final completion still depends on
the verification commands listed below, especially race testing and complete
repository test/vet runs.

## Confirmed problems

### High priority

#### 1. Switchable provider lifetime race: fixed

Location:

- `mgsast/graphprov/switchable_provider.go`

Current behavior obtains the provider under a read lock, releases the lock,
and then executes the query. `Close` can therefore close the same provider
while a query is still running. Several delegated methods also call `p.get()`
directly and can dereference a nil provider after close.

Implemented:

- All delegated queries acquire the provider under `RWMutex` and release it
  after the call returns.
- `Close` waits for active queries and rejects all post-close calls.
- A regression test covers close during an active query.

#### 2. Concurrent rules can trigger repeated upgrades: fixed

Location:

- `mgsast/scanengine/engine/run.go`
- `mgsast/scanengine/pathmatch/executor.go`

Rules run concurrently. Multiple failed base searches can discover overlapping
candidates and rebuild the full SQLite index at the same time. This causes
unnecessary full repository indexing and makes provider replacement behavior
harder to reason about.

Implemented:

- Upgrades are serialized per provider and candidate requests are normalized
  against the installed candidate set.
- Identical completed requests return `ErrUnsupported` without rebuilding.

#### 3. Upgrade failures are silently discarded: fixed

Location:

- `mgsast/scanengine/pathmatch/executor.go`

Candidate discovery and upgrade errors currently fall back to the base result
without distinguishing unsupported capability, cancellation, timeout, or real
index/database failure. This can make an incomplete scan appear successful.

Implemented:

- Context, indexing, database, and other real errors are returned to the caller.
- Only `graphprov.ErrUnsupported` falls back to the base result.
- A regression test covers an upgrade failure.

### Medium priority

#### 4. Temporary upgrade databases are not cleaned up: fixed

Location:

- `mgsast/auditflow/graphindex/adapter/local.go`

Each upgrade creates a file named like
`codeindex.full-value-flow.<timestamp>.sqlite` under the source root. The file
is not removed after the provider is closed, so repeated scans accumulate
databases.

Implemented:

- Upgrade SQLite providers register cleanup for database, WAL, and shared-memory
  files; failed generation also removes created files.

#### 5. Candidate discovery ignores SourceRoot: fixed

Location:

- `mgsast/scanengine/pathmatch/executor.go`

Candidate scope currently checks repository, workspace, and project metadata,
but does not constrain candidate file paths to the engine source root. A graph
can therefore return candidates outside the requested scan root.

Implemented:

- The optional runtime source-root capability is checked using normalized paths,
  in addition to repository, workspace, and project scope.
- A regression test covers inside-root and outside-root candidates.

#### 6. External contract sources use the wrong scope owner: fixed

Location:

- `mgsast/scanengine/pathmatch/executor.go`
- `mgsast/scanengine/graphutil/entrypoint.go`

For an external contract source, `endpoint.node` is the contract node while
the callable node is stored separately as the entry point handler. Candidate
scope matching against the contract can reject valid handler candidates when
their metadata differs.

Implemented:

- Pathmatch endpoints retain the callable handler owner and use it for scope
  matching. A contract/handler scope regression is covered.

#### 7. Existing parser options can be overwritten: fixed

Location:

- `codeindex/indexer/indexcfg.go`

`ApplyFullValueFlowCandidates` replaces `ParserOptions` with a newly created
FullValueFlow option set. Existing disabled stages, edge limits, and other
parser options can be lost.

Implemented:

- Codeindex clones parser stage maps and budgets, then only enables value flow
  and replaces candidate IDs. A regression test verifies preservation.

## Test and verification gaps

The following verification was required during the remediation:

- Provider query and close concurrency under `go test -race`.
- Concurrent rule upgrades and candidate-set merging under race testing.
- Upgrade error and context propagation.
- Temporary SQLite cleanup.
- SourceRoot filtering.
- External contract handler scope.
- Graph-index service upgrade-factory integration.
- Preservation of existing `ParserOptions`.
- Full `go test ./...` and `go vet ./...` for the affected repositories.

Focused graph provider, pathmatch, graph-index, and codeindex tests pass after
the remediation. The affected graph/provider race tests now pass. Complete
repository-wide verification remains pending.

## Recommended implementation order

1. Fix `SwitchableProvider` lifetime and post-close behavior.
2. Serialize and coalesce FullValueFlow upgrades.
3. Correct upgrade and context error propagation.
4. Fix handler-based scope matching and SourceRoot filtering.
5. Preserve existing codeindex parser options.
6. Add managed temporary-database cleanup.
7. Add the missing integration and concurrency tests.
8. Run the complete test, race, vet, and diff checks serially.

## Scope boundary

This review does not identify a parser extraction correctness blocker in the
implemented BaseValueFlow and FullValueFlow stages. The outstanding items are
integration and operational correctness issues in the on-demand scan workflow.

## Current Partial-Implementation TODO

- Complete serial `go test ./...` verification for affected repositories.
- Expand performance coverage to larger projects, memory usage, path-level
  measurements, and repeated upgrades.
- Calibrate the implemented FullValueFlow depth and complexity budgets on small,
  medium, and large projects. The parser and upgrade path already enforce
  candidate, traversal, edge, fanout, cyclomatic, and loop-depth budgets.

Completed verification:

- The real SQLite-backed graph-index path from `pathmatch.Execute` through
  `GenerateWithCandidates` passed and returned the upgraded path.
- Targeted race tests passed for provider lifetime and concurrent upgrade code.
- Go and TypeScript controlled fixtures were benchmarked with three samples.
- Adapter adjacency pagination and real SQLite context/error propagation tests
  pass, including `go test -race`.

Newly implemented:

- Budget-aware upgrades and resolver-aware cross-file candidate discovery are
  connected through the graph-index service.
- Parser-side complexity and loop-depth admission limits are enforced for
  selected FullValueFlow owners.

Parser verification also now fixes the normalized node/edge snapshot digest for
all 11 built-in primary language fixtures. This catches semantic drift instead
of only checking repeated-run determinism.

## 2026-08-13 Completion Update

- Resolver-aware cross-file candidate selection is implemented and covered by
  real SQLite upgrade tests.
- The complete upgrade path verifies resolver-produced calls and Contracts
  matches after regeneration.
- Benchmarks cover Go, TypeScript, and Python base/candidate runs.

Remaining work:

- Complete serial repository-wide verification on all affected modules.
- Expand benchmarks to large projects, memory usage, path-level metrics, and
  repeated upgrades.

## 2026-08-14 Parser Workspace Verification

- Parser `go test ./...`, `go test -race ./...`, and `go vet ./...` now pass.
- The parser workspace includes repeated extraction benchmarks for all 11
  primary language handlers.
- Large-project, peak-memory, path-level, and fixed-repository snapshot
  comparisons remain incomplete; the review stays `[部分实施]` because these
  measurement gaps are not covered by targeted external integration tests.
