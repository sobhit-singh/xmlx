# XMLX Execution-Ready Development Roadmap

This package turns the version roadmap into an issue-level execution plan. Each release has concrete work items, priorities, rough estimates, handoff rules, and release gates so developers can understand what to do without reconstructing the strategy themselves.

## Working rules

1. Start with the release RFC.
2. Implement only the approved scope.
3. Add tests with every behavior change.
4. Add benchmarks for hot-path or large-file work.
5. Treat compatibility and security as deliverables, not cleanup.
6. Do not pull later-version architecture forward unless it is an explicit dependency.

## Priority

- **P0** — release-blocking
- **P1** — important but deferrable
- **P2** — exploratory / optional

## Definition of Done

Code + tests + error handling + security/resource behavior + benchmark evidence where applicable + documentation + review.
# v0.4 — Foundation & Contracts

> **Theme:** Make the current toolkit boringly reliable.

## Mission
- Freeze observable behavior before major architectural changes.
- Define stable internal contracts for parsing, serialization, errors, output, configuration, and limits.
- Create benchmark and regression infrastructure for later releases.

## Issue backlog

| ID | Area | Issue | Priority | Estimate | Developer deliverable |
|---|---|---|---|---|---|
| `04-01` | CONTRACT | **Inventory current CLI behavior** | P0 | 2d | List commands, flags, stdin/stdout rules, exit codes, JSON shapes, errors, and limitations; mark stable/ambiguous/undocumented. |
| `04-02` | CORE | **Define internal contracts** | P0 | 3d | Define parser, serializer, error, output, configuration, and resource-limit interfaces. |
| `04-03` | TEST | **Build golden corpus** | P0 | 2d | Create normal, malformed, namespace, encoding, deep, wide, and mixed-content XML fixtures. |
| `04-04` | BENCH | **Build benchmark harness** | P0 | 3d | Create datasets, commands, environment capture, and machine-readable benchmark reports. |
| `04-05` | CLI | **Add capability discovery** | P1 | 2d | Implement `xmlx capabilities` and `xmlx doctor` with stable machine-readable output. |
| `DESIGN` | DESIGN | **RFC / architecture** | P0 | 2d | Write the design note before implementation: current behavior, desired behavior, alternatives, API/data-model impact, migration path, and risks. |
| `TEST` | TEST | **Tests and fixtures** | P0 | 2-3d | Add unit, integration, golden, malformed, namespace, and encoding cases appropriate to the change. |
| `BENCH` | BENCH | **Benchmarks** | P1 | 2d | Add repeatable benchmarks for performance-sensitive work and capture throughput, RSS, allocations, CPU, and correctness. |
| `DOCS` | DOCS | **Documentation** | P1 | 1-2d | Document usage, limitations, examples, errors, and migration behavior. |
| `REVIEW` | REVIEW | **Release review** | P0 | 1d | Verify compatibility, security, performance, documentation, and acceptance criteria. |

## Developer handoff checklist

- [ ] I understand the approved design and compatibility impact.
- [ ] I know which existing behavior must not change.
- [ ] I added or updated tests for the behavior.
- [ ] I tested relevant malformed, namespace, and encoding cases.
- [ ] I measured performance when the change touches a hot path.
- [ ] I checked memory behavior for streaming or large-document work.
- [ ] I documented user-visible behavior and limitations.
- [ ] I documented migration/deprecation behavior if applicable.
- [ ] CI, race detection, static analysis, and release checks pass.

## Release acceptance

- [ ] All P0 issues complete
- [ ] No unexplained correctness regressions
- [ ] No unexplained performance regressions
- [ ] Security/resource behavior reviewed
- [ ] Documentation matches implementation
- [ ] Release and migration notes are ready

# v0.5 — XML Event Engine

> **Theme:** Make XML streaming-native.

## Mission
- Introduce an event-oriented parsing layer.
- Migrate streaming operations away from mandatory DOM construction.
- Keep DOM as a consumer of events.

## Issue backlog

| ID | Area | Issue | Priority | Estimate | Developer deliverable |
|---|---|---|---|---|---|
| `05-01` | CORE | **Define XML Event model** | P0 | 3d | Specify start/end element, text, comment, PI, declaration, error events, ownership, and lifetime rules. |
| `05-02` | CORE | **Implement EventStream** | P0 | 5d | Build streaming event reader with bounded buffering and resource-limit hooks. |
| `05-03` | MIGRATE | **Move formatter/minifier to events** | P0 | 3d | Remove unnecessary DOM construction from formatting and minification. |
| `05-04` | MIGRATE | **Move stats/validation to events** | P0 | 3d | Make statistics and well-formed validation operate directly on events. |
| `05-05` | CORE | **Build DOM-from-events** | P0 | 3d | Make DOM construction an explicit event consumer for XPath/tree/diff. |
| `05-06` | BENCH | **Prove bounded streaming memory** | P0 | 2d | Run 1GB/10GB tests and record RSS versus file size. |
| `DESIGN` | DESIGN | **RFC / architecture** | P0 | 2d | Write the design note before implementation: current behavior, desired behavior, alternatives, API/data-model impact, migration path, and risks. |
| `TEST` | TEST | **Tests and fixtures** | P0 | 2-3d | Add unit, integration, golden, malformed, namespace, and encoding cases appropriate to the change. |
| `BENCH` | BENCH | **Benchmarks** | P1 | 2d | Add repeatable benchmarks for performance-sensitive work and capture throughput, RSS, allocations, CPU, and correctness. |
| `DOCS` | DOCS | **Documentation** | P1 | 1-2d | Document usage, limitations, examples, errors, and migration behavior. |
| `REVIEW` | REVIEW | **Release review** | P0 | 1d | Verify compatibility, security, performance, documentation, and acceptance criteria. |

## Developer handoff checklist

- [ ] I understand the approved design and compatibility impact.
- [ ] I know which existing behavior must not change.
- [ ] I added or updated tests for the behavior.
- [ ] I tested relevant malformed, namespace, and encoding cases.
- [ ] I measured performance when the change touches a hot path.
- [ ] I checked memory behavior for streaming or large-document work.
- [ ] I documented user-visible behavior and limitations.
- [ ] I documented migration/deprecation behavior if applicable.
- [ ] CI, race detection, static analysis, and release checks pass.

## Release acceptance

- [ ] All P0 issues complete
- [ ] No unexplained correctness regressions
- [ ] No unexplained performance regressions
- [ ] Security/resource behavior reviewed
- [ ] Documentation matches implementation
- [ ] Release and migration notes are ready

# v0.6 — XMLX Query

> **Theme:** Make XML queryable like JSON.

## Mission
- Introduce a composable XMLX Query language.
- Keep XPath 1.0 for compatibility.
- Make query execution usable from files, stdin, scripts, and JSON-producing pipelines.

## Issue backlog

| ID | Area | Issue | Priority | Estimate | Developer deliverable |
|---|---|---|---|---|---|
| `06-01` | DESIGN | **Specify XMLX Query grammar** | P0 | 4d | Define paths, attributes, text, sequences, selection, projection, literals, comparisons, booleans, and pipes. |
| `06-02` | CORE | **Implement lexer/parser/AST** | P0 | 5d | Return source-located syntax errors and deterministic ASTs. |
| `06-03` | CORE | **Implement evaluator** | P0 | 5d | Execute the supported query subset over streams and/or materialized values. |
| `06-04` | CLI | **Add `xmlx query`** | P0 | 3d | Support files/stdin, JSON output, errors, and shell pipelines. |
| `06-05` | TEST | **Build query golden suite** | P0 | 3d | Cover happy paths, empty results, namespaces, malformed queries, and compatibility cases. |
| `DESIGN` | DESIGN | **RFC / architecture** | P0 | 2d | Write the design note before implementation: current behavior, desired behavior, alternatives, API/data-model impact, migration path, and risks. |
| `TEST` | TEST | **Tests and fixtures** | P0 | 2-3d | Add unit, integration, golden, malformed, namespace, and encoding cases appropriate to the change. |
| `BENCH` | BENCH | **Benchmarks** | P1 | 2d | Add repeatable benchmarks for performance-sensitive work and capture throughput, RSS, allocations, CPU, and correctness. |
| `DOCS` | DOCS | **Documentation** | P1 | 1-2d | Document usage, limitations, examples, errors, and migration behavior. |
| `REVIEW` | REVIEW | **Release review** | P0 | 1d | Verify compatibility, security, performance, documentation, and acceptance criteria. |

## Developer handoff checklist

- [ ] I understand the approved design and compatibility impact.
- [ ] I know which existing behavior must not change.
- [ ] I added or updated tests for the behavior.
- [ ] I tested relevant malformed, namespace, and encoding cases.
- [ ] I measured performance when the change touches a hot path.
- [ ] I checked memory behavior for streaming or large-document work.
- [ ] I documented user-visible behavior and limitations.
- [ ] I documented migration/deprecation behavior if applicable.
- [ ] CI, race detection, static analysis, and release checks pass.

## Release acceptance

- [ ] All P0 issues complete
- [ ] No unexplained correctness regressions
- [ ] No unexplained performance regressions
- [ ] Security/resource behavior reviewed
- [ ] Documentation matches implementation
- [ ] Release and migration notes are ready

# v0.7 — Query Planner & Optimizer

> **Theme:** Make queries intelligent.

## Mission
- Introduce IR, planning, optimization, and execution boundaries.
- Push filters and projections toward the parser.
- Explain when a query can stream and when it must materialize.

## Issue backlog

| ID | Area | Issue | Priority | Estimate | Developer deliverable |
|---|---|---|---|---|---|
| `07-01` | CORE | **Introduce query IR** | P0 | 4d | Define an intermediate representation independent of surface syntax. |
| `07-02` | CORE | **Build semantic analyzer** | P0 | 4d | Resolve paths, values, required fields, and execution constraints before planning. |
| `07-03` | OPT | **Implement predicate pushdown** | P0 | 4d | Move safe filters earlier so irrelevant subtrees are not fully materialized. |
| `07-04` | OPT | **Implement projection pushdown** | P0 | 4d | Materialize only fields needed by downstream operations. |
| `07-05` | OPT | **Implement early termination** | P1 | 3d | Stop parsing once query semantics allow a final result. |
| `07-06` | CLI | **Add `xmlx explain`** | P1 | 3d | Show execution mode, materialization, pushdowns, memory behavior, and plan steps. |
| `DESIGN` | DESIGN | **RFC / architecture** | P0 | 2d | Write the design note before implementation: current behavior, desired behavior, alternatives, API/data-model impact, migration path, and risks. |
| `TEST` | TEST | **Tests and fixtures** | P0 | 2-3d | Add unit, integration, golden, malformed, namespace, and encoding cases appropriate to the change. |
| `BENCH` | BENCH | **Benchmarks** | P1 | 2d | Add repeatable benchmarks for performance-sensitive work and capture throughput, RSS, allocations, CPU, and correctness. |
| `DOCS` | DOCS | **Documentation** | P1 | 1-2d | Document usage, limitations, examples, errors, and migration behavior. |
| `REVIEW` | REVIEW | **Release review** | P0 | 1d | Verify compatibility, security, performance, documentation, and acceptance criteria. |

## Developer handoff checklist

- [ ] I understand the approved design and compatibility impact.
- [ ] I know which existing behavior must not change.
- [ ] I added or updated tests for the behavior.
- [ ] I tested relevant malformed, namespace, and encoding cases.
- [ ] I measured performance when the change touches a hot path.
- [ ] I checked memory behavior for streaming or large-document work.
- [ ] I documented user-visible behavior and limitations.
- [ ] I documented migration/deprecation behavior if applicable.
- [ ] CI, race detection, static analysis, and release checks pass.

## Release acceptance

- [ ] All P0 issues complete
- [ ] No unexplained correctness regressions
- [ ] No unexplained performance regressions
- [ ] Security/resource behavior reviewed
- [ ] Documentation matches implementation
- [ ] Release and migration notes are ready

# v0.8 — Massive XML

> **Theme:** Make huge XML practical.

## Mission
- Build a serious performance engineering program.
- Measure throughput, memory, allocations, CPU, startup, and concurrency.
- Optimize measured hot paths before parallelizing.

## Issue backlog

| ID | Area | Issue | Priority | Estimate | Developer deliverable |
|---|---|---|---|---|---|
| `08-01` | BENCH | **Create scale corpus** | P0 | 4d | Build tiny through huge datasets plus deep, wide, namespace-heavy, and pathological XML. |
| `08-02` | PERF | **Profile parser hot paths** | P0 | 4d | Use CPU/allocation profiles to identify copies, conversions, allocations, and decoder bottlenecks. |
| `08-03` | PERF | **Reduce allocations and copies** | P0 | 5d | Optimize measured hotspots and add before/after benchmarks. |
| `08-04` | PERF | **Add performance regression CI** | P1 | 3d | Define thresholds and fail CI for unexplained regressions. |
| `08-05` | CLI | **Add `xmlx profile` and `benchmark`** | P1 | 3d | Expose useful profiling summaries without requiring internal tooling knowledge. |
| `DESIGN` | DESIGN | **RFC / architecture** | P0 | 2d | Write the design note before implementation: current behavior, desired behavior, alternatives, API/data-model impact, migration path, and risks. |
| `TEST` | TEST | **Tests and fixtures** | P0 | 2-3d | Add unit, integration, golden, malformed, namespace, and encoding cases appropriate to the change. |
| `BENCH` | BENCH | **Benchmarks** | P1 | 2d | Add repeatable benchmarks for performance-sensitive work and capture throughput, RSS, allocations, CPU, and correctness. |
| `DOCS` | DOCS | **Documentation** | P1 | 1-2d | Document usage, limitations, examples, errors, and migration behavior. |
| `REVIEW` | REVIEW | **Release review** | P0 | 1d | Verify compatibility, security, performance, documentation, and acceptance criteria. |

## Developer handoff checklist

- [ ] I understand the approved design and compatibility impact.
- [ ] I know which existing behavior must not change.
- [ ] I added or updated tests for the behavior.
- [ ] I tested relevant malformed, namespace, and encoding cases.
- [ ] I measured performance when the change touches a hot path.
- [ ] I checked memory behavior for streaming or large-document work.
- [ ] I documented user-visible behavior and limitations.
- [ ] I documented migration/deprecation behavior if applicable.
- [ ] CI, race detection, static analysis, and release checks pass.

## Release acceptance

- [ ] All P0 issues complete
- [ ] No unexplained correctness regressions
- [ ] No unexplained performance regressions
- [ ] Security/resource behavior reviewed
- [ ] Documentation matches implementation
- [ ] Release and migration notes are ready

# v0.9 — Security & Validation

> **Theme:** Make XML safe by default.

## Mission
- Formalize secure parser defaults and resource limits.
- Build adversarial fixtures and fuzzing.
- Create an extensible validation architecture.

## Issue backlog

| ID | Area | Issue | Priority | Estimate | Developer deliverable |
|---|---|---|---|---|---|
| `09-01` | SECURITY | **Define secure defaults** | P0 | 3d | Document DTDs, external entities, network access, entity expansion, depth, size, attributes, and text limits. |
| `09-02` | SECURITY | **Implement resource limits** | P0 | 5d | Enforce configurable limits before resource exhaustion becomes catastrophic. |
| `09-03` | SECURITY | **Build adversarial corpus** | P0 | 3d | Add XXE/entity expansion, deep nesting, huge text, malformed, encoding, and decompression cases. |
| `09-04` | SECURITY | **Add fuzz targets** | P0 | 4d | Fuzz tokenizer/parser/event transitions and security-sensitive resource handling. |
| `09-05` | VALIDATION | **Define validation adapter** | P1 | 4d | Create an interface for DTD and future XSD/Relax NG/Schematron integrations. |
| `DESIGN` | DESIGN | **RFC / architecture** | P0 | 2d | Write the design note before implementation: current behavior, desired behavior, alternatives, API/data-model impact, migration path, and risks. |
| `TEST` | TEST | **Tests and fixtures** | P0 | 2-3d | Add unit, integration, golden, malformed, namespace, and encoding cases appropriate to the change. |
| `BENCH` | BENCH | **Benchmarks** | P1 | 2d | Add repeatable benchmarks for performance-sensitive work and capture throughput, RSS, allocations, CPU, and correctness. |
| `DOCS` | DOCS | **Documentation** | P1 | 1-2d | Document usage, limitations, examples, errors, and migration behavior. |
| `REVIEW` | REVIEW | **Release review** | P0 | 1d | Verify compatibility, security, performance, documentation, and acceptance criteria. |

## Developer handoff checklist

- [ ] I understand the approved design and compatibility impact.
- [ ] I know which existing behavior must not change.
- [ ] I added or updated tests for the behavior.
- [ ] I tested relevant malformed, namespace, and encoding cases.
- [ ] I measured performance when the change touches a hot path.
- [ ] I checked memory behavior for streaming or large-document work.
- [ ] I documented user-visible behavior and limitations.
- [ ] I documented migration/deprecation behavior if applicable.
- [ ] CI, race detection, static analysis, and release checks pass.

## Release acceptance

- [ ] All P0 issues complete
- [ ] No unexplained correctness regressions
- [ ] No unexplained performance regressions
- [ ] Security/resource behavior reviewed
- [ ] Documentation matches implementation
- [ ] Release and migration notes are ready

# v1.0 — Stable Production Toolkit

> **Theme:** Make the toolkit production-grade.

## Mission
- Freeze stable CLI behavior and machine-readable output.
- Complete release, security, performance, compatibility, and documentation gates.
- Make v1.0 a dependable foundation.

## Issue backlog

| ID | Area | Issue | Priority | Estimate | Developer deliverable |
|---|---|---|---|---|---|
| `10-01` | STABILITY | **Freeze CLI semantics** | P0 | 4d | Freeze commands, flags, exit codes, JSON output, errors, and documented query behavior. |
| `10-02` | RELEASE | **Create compatibility policy** | P0 | 2d | Define stable, deprecated, experimental, and breaking-change rules. |
| `10-03` | SECURITY | **Complete security gate** | P0 | 4d | Run fuzzing, adversarial corpus, resource-limit tests, and unsafe-default review. |
| `10-04` | PERF | **Complete performance gate** | P0 | 3d | Run the benchmark matrix and document expected performance characteristics. |
| `10-05` | RELEASE | **Cross-platform release gate** | P0 | 3d | Verify builds, checksums, reproducibility expectations, and installation paths. |
| `DESIGN` | DESIGN | **RFC / architecture** | P0 | 2d | Write the design note before implementation: current behavior, desired behavior, alternatives, API/data-model impact, migration path, and risks. |
| `TEST` | TEST | **Tests and fixtures** | P0 | 2-3d | Add unit, integration, golden, malformed, namespace, and encoding cases appropriate to the change. |
| `BENCH` | BENCH | **Benchmarks** | P1 | 2d | Add repeatable benchmarks for performance-sensitive work and capture throughput, RSS, allocations, CPU, and correctness. |
| `DOCS` | DOCS | **Documentation** | P1 | 1-2d | Document usage, limitations, examples, errors, and migration behavior. |
| `REVIEW` | REVIEW | **Release review** | P0 | 1d | Verify compatibility, security, performance, documentation, and acceptance criteria. |

## Developer handoff checklist

- [ ] I understand the approved design and compatibility impact.
- [ ] I know which existing behavior must not change.
- [ ] I added or updated tests for the behavior.
- [ ] I tested relevant malformed, namespace, and encoding cases.
- [ ] I measured performance when the change touches a hot path.
- [ ] I checked memory behavior for streaming or large-document work.
- [ ] I documented user-visible behavior and limitations.
- [ ] I documented migration/deprecation behavior if applicable.
- [ ] CI, race detection, static analysis, and release checks pass.

## Release acceptance

- [ ] All P0 issues complete
- [ ] No unexplained correctness regressions
- [ ] No unexplained performance regressions
- [ ] Security/resource behavior reviewed
- [ ] Documentation matches implementation
- [ ] Release and migration notes are ready

# v1.1 — SDK & Library

> **Theme:** Make the engine embeddable.

## Mission
- Expose stable Go APIs for the engine.
- Make the CLI a consumer of the same APIs.
- Document compatibility guarantees.

## Issue backlog

| ID | Area | Issue | Priority | Estimate | Developer deliverable |
|---|---|---|---|---|---|
| `11-01` | API | **Design public Go API** | P0 | 4d | Separate stable public interfaces from internal implementation packages. |
| `11-02` | API | **Expose streaming API** | P0 | 4d | Provide stable event-stream ownership and error semantics. |
| `11-03` | API | **Expose query and XPath APIs** | P0 | 4d | Make query execution embeddable without the CLI. |
| `11-04` | MIGRATE | **Refactor CLI onto SDK** | P0 | 4d | Ensure the CLI exercises the same public engine APIs users receive. |
| `11-05` | DOCS | **Publish embedding guide** | P1 | 2d | Provide examples for servers, batch tools, libraries, and tests. |
| `DESIGN` | DESIGN | **RFC / architecture** | P0 | 2d | Write the design note before implementation: current behavior, desired behavior, alternatives, API/data-model impact, migration path, and risks. |
| `TEST` | TEST | **Tests and fixtures** | P0 | 2-3d | Add unit, integration, golden, malformed, namespace, and encoding cases appropriate to the change. |
| `BENCH` | BENCH | **Benchmarks** | P1 | 2d | Add repeatable benchmarks for performance-sensitive work and capture throughput, RSS, allocations, CPU, and correctness. |
| `DOCS` | DOCS | **Documentation** | P1 | 1-2d | Document usage, limitations, examples, errors, and migration behavior. |
| `REVIEW` | REVIEW | **Release review** | P0 | 1d | Verify compatibility, security, performance, documentation, and acceptance criteria. |

## Developer handoff checklist

- [ ] I understand the approved design and compatibility impact.
- [ ] I know which existing behavior must not change.
- [ ] I added or updated tests for the behavior.
- [ ] I tested relevant malformed, namespace, and encoding cases.
- [ ] I measured performance when the change touches a hot path.
- [ ] I checked memory behavior for streaming or large-document work.
- [ ] I documented user-visible behavior and limitations.
- [ ] I documented migration/deprecation behavior if applicable.
- [ ] CI, race detection, static analysis, and release checks pass.

## Release acceptance

- [ ] All P0 issues complete
- [ ] No unexplained correctness regressions
- [ ] No unexplained performance regressions
- [ ] Security/resource behavior reviewed
- [ ] Documentation matches implementation
- [ ] Release and migration notes are ready

# v1.2 — WASM & IDE

> **Theme:** Make XMLX available everywhere.

## Mission
- Reuse the core engine in WASM and editor integrations.
- Provide formatting, validation, query, tree, diff, and diagnostics workflows.
- Maintain semantic parity with native execution.

## Issue backlog

| ID | Area | Issue | Priority | Estimate | Developer deliverable |
|---|---|---|---|---|---|
| `12-01` | WASM | **Define WASM boundary** | P0 | 3d | Select APIs safe for browsers while keeping filesystem/network capabilities explicit. |
| `12-02` | WASM | **Build WASM package** | P0 | 5d | Compile core query/format/validation functionality with explicit limits. |
| `12-03` | IDE | **Build editor integration** | P1 | 5d | Add diagnostics, formatting, query execution, tree view, and profile hooks. |
| `12-04` | TEST | **Prove semantic parity** | P0 | 3d | Run shared fixtures through native and WASM paths and compare outputs/errors. |
| `DESIGN` | DESIGN | **RFC / architecture** | P0 | 2d | Write the design note before implementation: current behavior, desired behavior, alternatives, API/data-model impact, migration path, and risks. |
| `TEST` | TEST | **Tests and fixtures** | P0 | 2-3d | Add unit, integration, golden, malformed, namespace, and encoding cases appropriate to the change. |
| `BENCH` | BENCH | **Benchmarks** | P1 | 2d | Add repeatable benchmarks for performance-sensitive work and capture throughput, RSS, allocations, CPU, and correctness. |
| `DOCS` | DOCS | **Documentation** | P1 | 1-2d | Document usage, limitations, examples, errors, and migration behavior. |
| `REVIEW` | REVIEW | **Release review** | P0 | 1d | Verify compatibility, security, performance, documentation, and acceptance criteria. |

## Developer handoff checklist

- [ ] I understand the approved design and compatibility impact.
- [ ] I know which existing behavior must not change.
- [ ] I added or updated tests for the behavior.
- [ ] I tested relevant malformed, namespace, and encoding cases.
- [ ] I measured performance when the change touches a hot path.
- [ ] I checked memory behavior for streaming or large-document work.
- [ ] I documented user-visible behavior and limitations.
- [ ] I documented migration/deprecation behavior if applicable.
- [ ] CI, race detection, static analysis, and release checks pass.

## Release acceptance

- [ ] All P0 issues complete
- [ ] No unexplained correctness regressions
- [ ] No unexplained performance regressions
- [ ] Security/resource behavior reviewed
- [ ] Documentation matches implementation
- [ ] Release and migration notes are ready

# v1.3 — Indexing

> **Theme:** Make repeated XML queries fast.

## Mission
- Add optional persistent indexes.
- Accelerate repeated lookup without becoming a database.
- Guarantee identical correctness with and without indexes.

## Issue backlog

| ID | Area | Issue | Priority | Estimate | Developer deliverable |
|---|---|---|---|---|---|
| `13-01` | INDEX | **Design index format** | P0 | 4d | Define path/element/attribute offsets, versioning, checksums, and invalidation. |
| `13-02` | INDEX | **Build indexer** | P0 | 5d | Create indexes without changing source XML or requiring full DOM. |
| `13-03` | INDEX | **Build indexed reader** | P0 | 5d | Allow planners to use metadata for direct or narrowed reads. |
| `13-04` | OPT | **Add indexed planning** | P1 | 4d | Teach the planner when an index is beneficial and when a scan is cheaper. |
| `13-05` | BENCH | **Compare indexed vs scan** | P0 | 3d | Measure build cost, index size, lookup latency, and repeated-query break-even. |
| `DESIGN` | DESIGN | **RFC / architecture** | P0 | 2d | Write the design note before implementation: current behavior, desired behavior, alternatives, API/data-model impact, migration path, and risks. |
| `TEST` | TEST | **Tests and fixtures** | P0 | 2-3d | Add unit, integration, golden, malformed, namespace, and encoding cases appropriate to the change. |
| `BENCH` | BENCH | **Benchmarks** | P1 | 2d | Add repeatable benchmarks for performance-sensitive work and capture throughput, RSS, allocations, CPU, and correctness. |
| `DOCS` | DOCS | **Documentation** | P1 | 1-2d | Document usage, limitations, examples, errors, and migration behavior. |
| `REVIEW` | REVIEW | **Release review** | P0 | 1d | Verify compatibility, security, performance, documentation, and acceptance criteria. |

## Developer handoff checklist

- [ ] I understand the approved design and compatibility impact.
- [ ] I know which existing behavior must not change.
- [ ] I added or updated tests for the behavior.
- [ ] I tested relevant malformed, namespace, and encoding cases.
- [ ] I measured performance when the change touches a hot path.
- [ ] I checked memory behavior for streaming or large-document work.
- [ ] I documented user-visible behavior and limitations.
- [ ] I documented migration/deprecation behavior if applicable.
- [ ] CI, race detection, static analysis, and release checks pass.

## Release acceptance

- [ ] All P0 issues complete
- [ ] No unexplained correctness regressions
- [ ] No unexplained performance regressions
- [ ] Security/resource behavior reviewed
- [ ] Documentation matches implementation
- [ ] Release and migration notes are ready

# v2.0 — XML Execution Runtime

> **Theme:** Make XMLX a runtime.

## Mission
- Unify parsing, query planning, streaming/hybrid execution, and orchestration.
- Introduce reusable XMLX programs and pipelines.
- Make execution mode, limits, and observability explicit.

## Issue backlog

| ID | Area | Issue | Priority | Estimate | Developer deliverable |
|---|---|---|---|---|---|
| `20-01` | RUNTIME | **Define execution model** | P0 | 5d | Specify programs, steps, inputs, outputs, streaming/hybrid modes, cancellation, limits, and errors. |
| `20-02` | RUNTIME | **Implement pipeline runtime** | P0 | 7d | Compose parser, query, transformation, validation, and output stages with backpressure. |
| `20-03` | CLI | **Add `xmlx run` and `pipe`** | P0 | 4d | Allow reusable XMLX programs and shell-friendly pipelines. |
| `20-04` | OBS | **Add execution observability** | P1 | 4d | Expose stage timings, bytes processed, memory, errors, and cancellation. |
| `DESIGN` | DESIGN | **RFC / architecture** | P0 | 2d | Write the design note before implementation: current behavior, desired behavior, alternatives, API/data-model impact, migration path, and risks. |
| `TEST` | TEST | **Tests and fixtures** | P0 | 2-3d | Add unit, integration, golden, malformed, namespace, and encoding cases appropriate to the change. |
| `BENCH` | BENCH | **Benchmarks** | P1 | 2d | Add repeatable benchmarks for performance-sensitive work and capture throughput, RSS, allocations, CPU, and correctness. |
| `DOCS` | DOCS | **Documentation** | P1 | 1-2d | Document usage, limitations, examples, errors, and migration behavior. |
| `REVIEW` | REVIEW | **Release review** | P0 | 1d | Verify compatibility, security, performance, documentation, and acceptance criteria. |

## Developer handoff checklist

- [ ] I understand the approved design and compatibility impact.
- [ ] I know which existing behavior must not change.
- [ ] I added or updated tests for the behavior.
- [ ] I tested relevant malformed, namespace, and encoding cases.
- [ ] I measured performance when the change touches a hot path.
- [ ] I checked memory behavior for streaming or large-document work.
- [ ] I documented user-visible behavior and limitations.
- [ ] I documented migration/deprecation behavior if applicable.
- [ ] CI, race detection, static analysis, and release checks pass.

## Release acceptance

- [ ] All P0 issues complete
- [ ] No unexplained correctness regressions
- [ ] No unexplained performance regressions
- [ ] Security/resource behavior reviewed
- [ ] Documentation matches implementation
- [ ] Release and migration notes are ready

# v2.x — Enterprise & Cloud

> **Theme:** Make XMLX infrastructure.

## Mission
- Add optional network/cloud/database connectors.
- Support remote streaming and enterprise workflows.
- Keep network access explicit and isolated from the local core.

## Issue backlog

| ID | Area | Issue | Priority | Estimate | Developer deliverable |
|---|---|---|---|---|---|
| `2X-01` | CONNECTOR | **Define connector API** | P0 | 4d | Keep network/cloud/database adapters outside the core parser with explicit capabilities. |
| `2X-02` | CONNECTOR | **Implement HTTP/S3/SFTP adapters** | P1 | 7d | Provide secure streaming inputs/outputs with retries and bounded buffering. |
| `2X-03` | CONNECTOR | **Prototype Kafka/database adapters** | P2 | 7d | Keep enterprise integrations optional and isolated. |
| `2X-04` | RELIABILITY | **Implement backpressure and retry policy** | P0 | 5d | Define failure semantics, cancellation, retry boundaries, and observability. |
| `DESIGN` | DESIGN | **RFC / architecture** | P0 | 2d | Write the design note before implementation: current behavior, desired behavior, alternatives, API/data-model impact, migration path, and risks. |
| `TEST` | TEST | **Tests and fixtures** | P0 | 2-3d | Add unit, integration, golden, malformed, namespace, and encoding cases appropriate to the change. |
| `BENCH` | BENCH | **Benchmarks** | P1 | 2d | Add repeatable benchmarks for performance-sensitive work and capture throughput, RSS, allocations, CPU, and correctness. |
| `DOCS` | DOCS | **Documentation** | P1 | 1-2d | Document usage, limitations, examples, errors, and migration behavior. |
| `REVIEW` | REVIEW | **Release review** | P0 | 1d | Verify compatibility, security, performance, documentation, and acceptance criteria. |

## Developer handoff checklist

- [ ] I understand the approved design and compatibility impact.
- [ ] I know which existing behavior must not change.
- [ ] I added or updated tests for the behavior.
- [ ] I tested relevant malformed, namespace, and encoding cases.
- [ ] I measured performance when the change touches a hot path.
- [ ] I checked memory behavior for streaming or large-document work.
- [ ] I documented user-visible behavior and limitations.
- [ ] I documented migration/deprecation behavior if applicable.
- [ ] CI, race detection, static analysis, and release checks pass.

## Release acceptance

- [ ] All P0 issues complete
- [ ] No unexplained correctness regressions
- [ ] No unexplained performance regressions
- [ ] Security/resource behavior reviewed
- [ ] Documentation matches implementation
- [ ] Release and migration notes are ready

# v3.0 — XML Platform

> **Theme:** Make XMLX the modern XML platform.

## Mission
- Unify CLI, SDK, WASM, IDE, runtime, plugins, connectors, indexing, query, validation, security, and observability.
- Create stable extension and compatibility rules.
- Turn XMLX into an ecosystem.

## Issue backlog

| ID | Area | Issue | Priority | Estimate | Developer deliverable |
|---|---|---|---|---|---|
| `30-01` | PLATFORM | **Define extension model** | P0 | 5d | Specify plugin lifecycle, capabilities, permissions, compatibility, and versioning. |
| `30-02` | PLATFORM | **Implement plugin boundaries** | P0 | 7d | Load extensions without silently weakening security guarantees. |
| `30-03` | PLATFORM | **Build conformance suite** | P0 | 5d | Test CLI, SDK, WASM, runtime, indexes, plugins, and connectors against shared semantics. |
| `30-04` | RELEASE | **Publish platform compatibility policy** | P0 | 3d | Define long-term compatibility and extension guarantees. |
| `DESIGN` | DESIGN | **RFC / architecture** | P0 | 2d | Write the design note before implementation: current behavior, desired behavior, alternatives, API/data-model impact, migration path, and risks. |
| `TEST` | TEST | **Tests and fixtures** | P0 | 2-3d | Add unit, integration, golden, malformed, namespace, and encoding cases appropriate to the change. |
| `BENCH` | BENCH | **Benchmarks** | P1 | 2d | Add repeatable benchmarks for performance-sensitive work and capture throughput, RSS, allocations, CPU, and correctness. |
| `DOCS` | DOCS | **Documentation** | P1 | 1-2d | Document usage, limitations, examples, errors, and migration behavior. |
| `REVIEW` | REVIEW | **Release review** | P0 | 1d | Verify compatibility, security, performance, documentation, and acceptance criteria. |

## Developer handoff checklist

- [ ] I understand the approved design and compatibility impact.
- [ ] I know which existing behavior must not change.
- [ ] I added or updated tests for the behavior.
- [ ] I tested relevant malformed, namespace, and encoding cases.
- [ ] I measured performance when the change touches a hot path.
- [ ] I checked memory behavior for streaming or large-document work.
- [ ] I documented user-visible behavior and limitations.
- [ ] I documented migration/deprecation behavior if applicable.
- [ ] CI, race detection, static analysis, and release checks pass.

## Release acceptance

- [ ] All P0 issues complete
- [ ] No unexplained correctness regressions
- [ ] No unexplained performance regressions
- [ ] Security/resource behavior reviewed
- [ ] Documentation matches implementation
- [ ] Release and migration notes are ready

