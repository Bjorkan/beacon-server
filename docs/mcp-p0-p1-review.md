# MCP P0/P1 implementation review

This draft tracks all 21 P0/P1 items in the December 2026 Beacon MCP usability review. The second implementation pass extends the first draft. **Code present is not equivalent to a passing build or test.** No item is marked verified.

| Item | Implementation status | Remaining verification or work |
|---|---|---|
| P0-01 | Implemented on primary tool and raw-operation paths, unverified | Configured-area catalogue validation, per-call reuse, UNKNOWN_AREA and AREA_POSITION_MISSING reasons. Check every resource route and edge case, valid empty areas, mixed invalid code lists. |
| P0-02 | Implemented with bounded search, unverified | Explicit heard_in/located_in, lastHeardInArea, heardSince, physical membership using configured GeoJSON and advertised coordinates. Physical mode scans global candidates a page at a time; sparse pages may require continuation. Up to four borders per call. Area-local sort requires a complete candidate set of at most 50; no misleading partial rank. Scalable database-side filtering/sorting remains. |
| P0-03 | Partial | Observation IDs in REST and MCP backfill, limit+1 lookahead, explicit checkpoint (including zero), retained-history start, repeated-hash PostgreSQL fixture. No commit-order high-water guarantee: late concurrent inserts need a safe replay/stream strategy. Regenerate sqlc and test concurrency. |
| P0-04 | Partial | Effective series bounds, temporal coverage, observer-hours, weighted reception means, daily aggregation. Overview pins payload breakdown start and explicitly discloses unknown upper bound and independent snapshots. Atomic/synchronized payload and overview window still needs backend support. |
| P0-05 | Implemented disabled capability fix, unverified | Conditional subscription handlers and disabled/no-hub initialize regression. Modern enabled subscription notifications, filtering, disconnect and legacy stateless behavior remain to be tested. |
| P0-06 | Implemented observed error translation, unverified | Region REST filters preserve HTTP 400 without driver details; MCP catalogue validation gives actionable not_found. Audit remaining upstream error paths. |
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
| P1-11 | Partial | Returned counts, known totals only where justified, observation continuation, saved-route keyset pagination including timestamp ties and area/hop filter binding, candidate truncation. Database-wide counts and binding all other cursors remain. |
| P1-12 | Partial | Temporal coverage, sample-weighted averages, observer-hours, observations per observer-hour, historical hearing vs placement, unknown position counts. More diagnostic context, freshness and measurement-source metadata remain. |
| P1-13 | Implemented cache hints, unverified | Private discovery/list 300s, private embedded skill resource reads, live resources uncached. Test wire revisions and cache behavior. Existing public skill manifests contain static public documentation only. |
| P1-14 | Implemented opt-in progress, unverified | Completed-read progress when token present, SSE only when configured. Test live client/proxy support, cancellation and notifications. |
| P1-15 | Implemented, unverified | Reject equivalent IATA membership sets (including region aliases), same canonical node/observer and overlapping crossing sides. |

## Compatibility and operational limits

- New optional MCP config key: `progress: true` under `mcp`. Default false retains JSON-only responses. Enabling switches streamable HTTP to SSE.
- Default ambiguity handling returns candidates. Interactive clients can use `onAmbiguous: "ask_user"`. Clients must echo the signed requestState and original arguments. A receipt is valid for ten minutes on the issuing process; after a restart or if routed to another instance, repeat the original call.
- Normal tool timestamps are ISO 8601 UTC even in detailed mode. The raw `beacon_call_operation` fallback keeps epoch-ms.
- Scope breakdown defaults to active scopes; `includeEmpty: true` restores inventory rows and `includeHourly: true` includes hourly detail.
- Physical node search means the last advertised coordinates are inside configured borders, not independent GPS verification. Unknown positions are excluded and counted, never classified as outside. The existing read budget is retained; larger border unions must be split. For relative hearing cutoffs across pages, pass a fixed ISO timestamp and reuse all filters.
- Saved routes use a timestamp + row-ID cursor bound to area/hop filters. Live data may change between pages. Route segment searches are still bounded rather than paginated.
- Backfill uses observation ID, not hash or commit time. `afterObservationId: 0` starts with retained history. Deduplicate by observation ID; no transactionally safe watermark is promised.
- Daily activity sums complete hourly buckets. Observer-hours are not distinct daily observers; missing/partial hours are never silently zero activity.
- No production configuration changes, write tools, deployment or merge are included.

## Before merge

- Run repository Go version (go.mod: 1.26.12), gofmt and normal generation/test procedures.
- Regenerate sqlc from the amended query and compare generated output. Generated query/scan fields were updated manually; generator was not run.
- Run `go test ./internal/mcp ./internal/borders ./internal/config ./db ./internal/api/handlers` and full CI. Run the existing PostgreSQL packet-summary regression with its test DSN.
- Run database-backed backfill concurrency tests and actual MCP wire tests for subscriptions (enabled and legacy included), MRTR, cache hints, progress/cancellation and older clients.
- Finish remaining items above or explicitly split them into follow-up PRs. Consider scalable SQL-backed physical searches and area-local sorting separately rather than presenting a bounded scan as full database coverage.

## Third-pass validation

- Ran standalone standard-library Go tests under Go 1.23.2 for the exact choice_state.go and choice_state_test.go files. Accepted offered candidates; rejected changed tool/arguments, unoffered IDs, expired, tampered and unsigned receipts and receipts signed by a different key. Also passed with the race detector.
- Ran an isolated helper harness against the actual agent_contracts.go and result.go source with mocked service/REST transport and caller argument helpers. Area validation and per-call catalogue reuse, backfill lookahead/empty/malformed/out-of-order pages, daily rollups, weighted signal averages, observer-hours, timestamps/cursors and relative-age overflow checks passed with the race detector.
- Ran gofmt on these four source/test files and checked Git blob hashes against the branch. This does not establish that all changed Go files are formatted.
- Added a repository test for applying a signed choice via SDK request types, but it has not been run in the full repository.

Validation limitation: this environment still cannot resolve GitHub for cloning and only has Go 1.23.2. The GitHub integration was used to read and update source. The isolated tests are not a full Beacon build or integration test. Full-repository gofmt, sqlc generation, Go tests, PostgreSQL and protocol checks remain required. This PR must remain draft until validated.
