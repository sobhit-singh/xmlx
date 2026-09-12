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
