# MCP P0/P1 implementation review

This PR is deliberately limited to MCP behavior, MCP configuration, the MCP SDK dependency, and MCP verification/documentation. The existing REST handlers, REST types, cache, shared geographic classifier, database schema, SQL, and ingest are unchanged relative to dev. Backend-dependent improvements are deferred rather than simulated or claimed as complete.

## Review matrix

| Item | Implementation status | Remaining verification or work |
|---|---|---|
| P0-01 | Implemented on primary tool and raw-operation paths, unverified | Configured-area catalogue validation, per-call reuse, UNKNOWN_AREA and AREA_POSITION_MISSING reasons. Check every resource route and edge case, valid empty areas, mixed invalid code lists. |
| P0-02 | Implemented with bounded search, unverified | Explicit heard_in/located_in, lastHeardInArea, heardSince, physical membership using configured GeoJSON and advertised coordinates. Physical mode scans global candidates a page at a time; sparse pages may require continuation. Up to four borders per call. Area-local sort requires a complete candidate set of at most 50; no misleading partial rank. Scalable database-side filtering/sorting remains. |
| P0-03 | Partial | MCP-only limit+1 lookahead and external observation ID (including zero). The existing REST response does not return observation IDs. No next checkpoint is invented. Reliable checkpoint/replay requires a separate upstream change and is outside this PR. |
| P0-04 | Partial | Effective series bounds, temporal coverage, observer-hours, weighted reception means, daily aggregation. Overview pins payload breakdown start and explicitly discloses unknown upper bound and independent snapshots. Atomic/synchronized payload and overview window still needs backend support. |
| P0-05 | Implemented disabled capability fix, unverified | Conditional subscription handlers and disabled/no-hub initialize regression. Modern enabled subscription notifications, filtering, disconnect and legacy stateless behavior remain to be tested. |
| P0-06 | Implemented observed error translation, unverified | REST is unchanged; MCP catalogue validation and error translation give actionable not_found without exposing the known driver error. Audit remaining upstream error paths. |
| P1-01 | Implemented, unverified | Scope breakdown orders traffic before truncation, optional empty and hourly rows, known inventory total. |
| P1-02 | Implemented, unverified | Explicit ask_user opt-in, signed stateless receipt binds tool, original validated arguments and exactly the offered candidate IDs. Receipts expire after ten minutes (or on restart without a shared key); no extra fuzzy lookup on accepted selection. Incomplete candidate sets do not auto-resolve. Isolated signer tests pass; full MCP integration, wire flow and named options remain unverified. |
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

- Normal tool timestamps use ISO 8601 UTC; raw operations preserve epoch-ms. Existing cursor chains must restart. Continuations bind tool and filters but do not provide a database snapshot or authorization.
- Physical placement uses advertised coordinates and configured borders, with bounded candidate scans. Unknown positions are excluded and counted. Role-independent classification uses the existing geometry predicate without modifying the shared classifier.
- Packet observation backfill accepts an external observation ID and indicates truncation. The existing REST rows do not expose observation IDs; no next checkpoint is invented. Message backfill uses limit+1 and the last delivered ID, not commit-safe replay.
- Overview and payload breakdown are separate REST reads with independent snapshot boundaries. Timestamp-only upstream paging can omit ties. Durable replay, consistent snapshot support and scalable SQL-side geography require separate backend PRs.
- Progress is off by default; subscription capabilities depend on configuration, hub and protocol version. Cache hints remain private. Optional BEACON_MCP_CHOICE_SIGNING_KEY is a 32-byte hex secret for compatible replicas; otherwise receipts are process-local. Receipts expire after ten minutes.

## Verification

Run the repository Go toolchain, formatting, vet, full CI, MCP race tests, catalogue-size gate, protocol compatibility tests and PostgreSQL regression checks. Historical CI runs on earlier commits are not verification of the final head. Keep this PR draft until the final CI passes and remaining review items are explicitly deferred or accepted.
