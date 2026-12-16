# MCP P0/P1 implementation review

This draft tracks the 21 P0/P1 items in the December 2026 Beacon MCP usability review. It contains implementation changes, not only a proposal. "Implemented" below means code is present, **not** that tests have passed.

| Item | Implementation status | Remaining verification or work |
|---|---|---|
| P0-01 | Partial | Catalogue validation on primary traffic, network, node and observer searches and crossings; extend to every area-aware path, including raw operations where appropriate. |
| P0-02 | Partial | Instructions and overview metadata distinguish historical hearing from physical placement. Reliable physical-boundary filtering, areaMatch, heardSince and area-local sort/last-heard are not implemented. |
| P0-03 | Partial | Backfill rows carry observationId; lookahead provides hasMore and nextAfterObservationId; preserve repeated packet hashes. Initial head checkpoint and a safe concurrent-insert/replay strategy remain. Regenerate sqlc and integration-test. |
| P0-04 | Partial | Coverage metadata, missing-hour semantics, weighted signal means, hourly distinct-hash count definition and payload-count discrepancy indicator. Consistent snapshot boundaries across all overview reads remain. |
| P0-05 | Implemented, unverified | Only register subscription handlers when enabled. Verify modern/legacy protocol behavior on stateless HTTP. |
| P0-06 | Partial | Redact observed no-rows driver error and give actionable region not_found. Audit remaining upstream error paths. |
| P1-01 | Implemented, unverified | Scope breakdown orders by packet traffic before truncation, optional empty and hourly rows; verify all modes. |
| P1-02 | Implemented, unverified | Explicit ask_user opt-in, re-resolve and check echoed choices, share original lookup/time budget. Verify MRTR wire flow and stale choices. |
| P1-03 | Partial | HTTP retryAfterSeconds, normalized tool errors and effective rate limits. Audit classifications across all tools. |
| P1-04 | Partial | Channel schema matches supported filters; effective raw-operation limits and parameter precedence documented. Remaining cross-parameter and format constraints. |
| P1-05 | Partial | Effective REST query metadata on primary lists. Extend to remaining tools and distinguish lookahead/backend query parameters from public result limits. |
| P1-06 | Partial | Shared structured output envelope expanded. Tool-specific data schemas remain. |
| P1-07 | Partial | Optional field projection for nodes/observers and summaryOnly for selected lists; preserve identity and text fallback. Time-series aggregation and wider field support remain. |
| P1-08 | Partial | Normal tool timestamps ISO 8601 UTC, including detailed/candidates; raw operations retain epoch-ms. Unit and radio/meshmapper conventions need a separate audit. |
| P1-09 | Partial | Accent-insensitive area search, explicit STO country/continent fallback with provenance. Additional aliases and deployment-specific region metadata remain. |
| P1-10 | Partial | Exact scope matching documented on traffic search. Dynamic observer-type facets and didYouMean not implemented. |
| P1-11 | Partial | Returned counts and known totals on relevant list results; backfill continuation. Database-wide total counts and uniform pagination remain. |
| P1-12 | Partial | Temporal coverage and sample-weighted averages; no inferred universal battery/SNR thresholds. More per-tool quality and diagnostic context remain. |
| P1-13 | Implemented, unverified | SDK cache hints for discovery/list calls (private, 300s), embedded skill resource reads (private, skill TTL), live resource reads uncached. Verify protocol and cache behavior. |
| P1-14 | Implemented, unverified | Opt-in progress on selected multi-read tools, monotonic completed read counts and SDK notifications; SSE when enabled. Verify actual client interoperability and cancellation. |
| P1-15 | Implemented, unverified | Reject comparisons of the same resolved node or canonical area and overlapping crossing sides. Test equivalent area sets and aliases. |

## Compatibility

- New optional MCP config key: `progress: true` under `mcp`. Default false retains JSON-only responses. Enabling it switches the streamable HTTP handler to SSE responses; verify client and proxy support.
- Default ambiguity handling now returns candidates. Interactive clients can use `onAmbiguous: "ask_user"`.
- Normal tools return ISO timestamps even in detailed mode. The raw `beacon_call_operation` fallback keeps epoch-ms.
- Scope breakdown hides scopes with explicitly zero packet traffic by default; `includeEmpty: true` restores inventory rows and `includeHourly: true` includes hourly detail.
- Backfill pagination is by observation ID, not packet hash or commit time. Do not treat the returned checkpoint as a transactionally safe watermark. Clients may need replay and deduplication by observation ID.
- No write tools or deployment changes are included.

## Before merge

- Run repository Go version (go.mod: 1.26.12), gofmt and the normal project generation and test procedures.
- Regenerate sqlc from the amended query and compare generated output. The generated query/scan fields were updated manually in this draft; the generator has not been run.
- Run `go test ./internal/mcp ./internal/config ./db ./internal/api` and the repository's full test/CI suite.
- Run database-backed backfill tests (empty/full pages, repeated hashes, filtered rows, concurrent inserts) and real MCP wire tests for subscriptions, MRTR, cache hints, progress/cancellation and older clients.
- Finish remaining items listed above or explicitly split them into follow-up PRs.

Validation limitation: the editing environment could not resolve GitHub for cloning and only had Go 1.23.2. Regression tests were added and existing fixtures updated through the GitHub integration, but neither a build nor a test suite nor sqlc generation was executed locally. This PR must remain draft until validated.
