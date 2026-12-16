# MCP P0/P1 implementation review

This draft tracks all 21 P0/P1 items in the December 2026 Beacon MCP usability review. The second implementation pass extends the first draft. **Code present is not equivalent to a passing build or test.** No item is marked verified.

| Item | Implementation status | Remaining verification or work |
|---|---|---|
| P0-01 | Implemented on primary tool and raw-operation paths, unverified | Configured-area catalogue validation, per-call reuse, UNKNOWN_AREA and AREA_POSITION_MISSING reasons. Check every resource route and edge case, valid empty areas, mixed invalid code lists. |
| P0-02 | Implemented with bounded search, unverified | Explicit heard_in/located_in, lastHeardInArea, heardSince, physical membership using configured GeoJSON and advertised coordinates. Physical mode scans global candidates a page at a time; sparse pages may require continuation. Up to four borders per call. Area-local sort requires a complete candidate set of at most 50; no misleading partial rank. Scalable database-side filtering/sorting remains. |
| P0-03 | Partial | MCP-only limit+1 lookahead and external observation ID (including zero). The existing REST response does not return observation IDs. No next checkpoint is invented. Reliable checkpoint/replay requires a separate upstream change and is outside this PR. |
| P0-04 | Partial | Effective series bounds, temporal coverage, observer-hours, weighted reception means, daily aggregation. Overview pins payload breakdown start and explicitly discloses unknown upper bound and independent snapshots. Atomic/synchronized payload and overview window still needs backend support. |
| P0-05 | Implemented disabled capability fix, unverified | Conditional subscription handlers and disabled/no-hub initialize regression. Modern enabled subscription notifications, filtering, disconnect and legacy stateless behavior remain to be tested. |
| P0-06 | Implemented observed error translation, unverified | REST is unchanged; MCP catalogue validation and error translation give actionable not_found without exposing the known driver error. Audit remaining upstream error paths. |
| P1-01 | Implemented, unverified | Scope breakdown orders traffic before truncation, optional empty and hourly rows, known inventory total. |
| P1-02 | Implemented, unverified | Explicit ask_user opt-in, signed stateless receipt binds tool, original validated arguments and exactly the offered candidate IDs. Receipts expire after ten minutes and on process restart; no extra fuzzy lookup on accepted selection. Incomplete candidate sets do not auto-resolve. Isolated signer tests pass; full MCP integration, wire flow and named options remain unverified. |
| P1-03 | Partial | HTTP retryAfterSeconds, normalized errors, effective request/concurrency limits and domain reasons. Full error classification and retry interoperability audit remains. |
| P1-04 | Partial | Channel schema matches filters; effective raw-operation limits; precedence, route mode restrictions and global scope-detail limitations documented/validated. Remaining cross-parameter and format constraints. |
| P1-05 | Partial | Effective query metadata on primary lists, raw operations, stats, route evidence and observer directory. Backfill/route lookahead distinguished from public limit. Audit remaining methods and server-implied defaults. |
| P1-06 | Partial | Expanded envelope and targeted schemas for nodes, observers, packets, overview and series. Other tool-specific schemas and actual schema validation tests remain. |
| P1-07 | Implemented core compact modes, unverified | Field projection, summaryOnly, includeSeries=false, daily UTC buckets and optional scope hourly detail. Tokenizer measurements and broader per-metric projection remain. |
| P1-08 | Partial | Normal tool timestamps ISO 8601 UTC, including detailed/candidates; raw operations retain epoch-ms. Weighted SNR/RSSI from nested hourly values. Unit, radio and MeshMapper conventions remain. |
| P1-09 | Partial | Accent-insensitive area search, explicit STO country/continent fallback with provenance. Additional aliases and deployment-specific region metadata remain. |
| P1-10 | Implemented bounded suggestions/facets, unverified | Exact scope spellings preserved; verified case-fold alternatives offered only after an empty result if exact global scope absent. Optional observer-type facets sample up to 50 matching rows without the type filter; completeness is explicit. |
| P1-11 | Partial | Returned counts, known totals only where justified, saved-route keyset pagination including timestamp ties, and candidate truncation. All primary MCP continuations bind tool and filters and pin explicit relative times; previous cursors must be restarted. Raw REST cursors are unchanged. Observation continuation and database-wide counts remain outside the scope of this PR. |
| P1-12 | Partial | Temporal coverage, sample-weighted averages, observer-hours, observations per observer-hour, historical hearing vs placement, unknown position counts. More diagnostic context, freshness and measurement-source metadata remain. |
| P1-13 | Implemented cache hints, unverified | Private discovery/list 300s, private embedded skill resource reads, live resources uncached. Test wire revisions and cache behavior. Existing public skill manifests contain static public documentation only. |
| P1-14 | Implemented opt-in progress, unverified | Completed-read progress when token present, SSE only when configured. Test live client/proxy support, cancellation and notifications. |
| P1-15 | Implemented, unverified | Reject equivalent IATA membership sets (including region aliases), same canonical node/observer and overlapping crossing sides. |

## Compatibility and operational limits

- New optional MCP config key: `progress: true` under `mcp`. Default false retains JSON-only responses. Enabling switches streamable HTTP to SSE.
- Default ambiguity handling returns candidates. Interactive clients can use `onAmbiguous: "ask_user"`. Clients must echo the signed requestState and original arguments. A receipt is valid for ten minutes on the issuing process; after a restart or if routed to another instance, repeat the original call.
- Normal tool timestamps are ISO 8601 UTC even in detailed mode. The raw `beacon_call_operation` fallback keeps epoch-ms.
- Scope breakdown defaults to active scopes; `includeEmpty: true` restores inventory rows and `includeHourly: true` includes hourly detail.
- Physical node search means the last advertised coordinates are inside configured borders, not independent GPS verification. Unknown positions are excluded and counted, never classified as outside. The existing read budget is retained; larger border unions must be split. Reuse the original filters and time arguments across pages; MCP pins explicit relative cutoffs to the first call.
- Saved routes use a timestamp + row-ID cursor bound to area/hop filters. Live data may change between pages. Route segment searches are still bounded rather than paginated.
- Packet backfill accepts an externally obtained observation ID, not a hash or commit time. `afterObservationId: 0` starts with retained history. The upstream does not expose observation IDs in rows, so there is no usable next checkpoint or reliable deduplication by observation ID in MCP.
- Daily activity sums complete hourly buckets. Observer-hours are not distinct daily observers; missing/partial hours are never silently zero activity.
- No production configuration changes, write tools, deployment or merge are included.

## Before merge

- Run repository Go version (go.mod: 1.26.12), gofmt and normal generation/test procedures.
- Run `go test ./internal/mcp ./internal/borders ./internal/config ./db ./internal/api/handlers` and full CI. Run the existing PostgreSQL packet-summary regression with its test DSN.
- Run actual MCP wire tests for subscriptions (enabled and legacy included), MRTR, cache hints, progress/cancellation and older clients. Database-backed safe backfill is a separate upstream task.
- Finish remaining items above or explicitly split them into follow-up PRs. Consider scalable SQL-backed physical searches and area-local sorting separately rather than presenting a bounded scan as full database coverage.

## Third-pass validation

- Ran standalone standard-library Go tests under Go 1.23.2 for the exact choice_state.go and choice_state_test.go files. Accepted offered candidates; rejected changed tool/arguments, unoffered IDs, expired, tampered and unsigned receipts and receipts signed by a different key. Also passed with the race detector.
- Ran an isolated helper harness against the actual agent_contracts.go and result.go source with mocked service/REST transport and caller argument helpers. The earlier draft reported tests of area validation, backfill, rollups, timestamp/cursor and overflow helpers. The current MCP-only revision differs from that draft; rerun its tests before claiming these results.
- Ran gofmt on these four source/test files and checked Git blob hashes against the branch. This does not establish that all changed Go files are formatted.
- Added a repository test for applying a signed choice via SDK request types, but it has not been run in the full repository.

Validation limitation: this environment still cannot resolve GitHub for cloning and only has Go 1.23.2. The GitHub integration was used to read and update source. The isolated tests are not a full Beacon build or integration test. Full-repository gofmt, Go tests and protocol checks remain required. This PR must remain draft until validated.

## MCP-only review follow-up

- Bound primary-tool cursors to their tool and original filters; explicit relative timestamps are anchored to the first request. Presentation and page size can change. Invalid or missing continuation keys fail explicitly rather than silently ending the search. This is not a snapshot or authorization mechanism.
- Normalized scope timestamps in normal tools, canonicalized validated area queries, handled empty physical regions and missing borders, rejected mutually exclusive/out-of-range channel filters before REST, corrected reverse-route effective query metadata, and rejected malformed entity IDs.
- Added regression tests; not run against the full repository. No REST, database, generated SQL, migrations or non-MCP configuration changes.

- Message backfill now looks ahead by one row and returns `scope.nextAfterId` for the last returned message ID; malformed or non-increasing IDs fail closed. This is not a commit-safe replay guarantee. Updated existing MCP test fixtures for catalogue reads and added regressions.

## External review follow-up

- Fixed stale `chosen` test and opt-in elicitation tests. Incomplete candidate sets no longer trigger interactive forced choice. Signer methods were already nil-safe; explicit guards document the fallback.
- Physical and hearing-filtered searches now disclose incomplete candidate scans in summary and scope. Complete-set-only local sorting remains bounded, not a sampled global ranking. Each physical call reads up to four distinct borders; scalable search remains an upstream concern.
- Packet observation backfill is explicitly single-batch/non-pageable. Existing REST accepts zero via integer parsing; no observation checkpoint is fabricated. Message catch-up is separate.
- Validated overview window span; summaryOnly already suppresses data for every supported breakdown mode through the shared projection path.

## Deep-review remediation

- Pin the resolved UUID in node-packet and observer-advert continuations; retain original caller filters after an interactive choice. Existing entity-specific cursor chains without a pinned UUID must restart. Cursor digests still are not authorization tokens or immutable snapshots.
- Preserve signed selections across successive elicitation rounds; validate decline/cancel receipts as well as accepted receipts. Comparisons expose resolved arguments on incomplete choices and validate both sides before fetching expensive details.
- Validate overview resource areas, projection syntax and raw message channel filters before dispatch. Packet-prefix candidates explicitly disclose incomplete pages; raw-operation documentation describes the sanitized representation rather than promising byte-for-byte REST data.
- Report overlapping area memberships. Daily statistics reject malformed, duplicate or non-contiguous hours, preserve maximum path entries, and report whether a bucket covers a full UTC day. Overview with no complete hours no longer claims that every hour is missing.
- Share cursor encode/decode length limits. Add regression tests, including structured-content/text equality and successive interactive comparison choices.
- CI now prints formatting diffs without relaxing the formatting gate. Full tests and protocol checks must pass before this draft can be approved.

Remaining upstream work: durable observation IDs/checkpoints, commit-order-safe message replay, synchronized rollup revisions, database-side physical searches, and stable pagination over mutable datasets. Process-local signed receipts still require a single instance or affinity. The SDK was upgraded from v1.9.0 to v1.9.1 in the PR; this is a dependency change. Compact output is applied after REST reads and cannot bypass upstream read size limits.
