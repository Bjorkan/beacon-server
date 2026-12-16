// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"encoding/json"
	"fmt"
)

func messageBackfillResult(raw json.RawMessage, a args, scope map[string]any, watermark int64) (*envelope, error) {
	return replayResult(raw, a, scope, watermark, "afterId", "id", "nextAfterId", "message")
}

// Advance only through delivered rows, or through a settled unfiltered prefix
// when all matching rows have been delivered. Mutable filter membership and
// retention are outside the insertion-order guarantee.
func replayResult(raw json.RawMessage, a args, scope map[string]any, watermark int64, afterArg, idField, nextField, kind string) (*envelope, error) {
	sh, err := shape(raw, a.detailed())
	if err != nil {
		return nil, err
	}
	rows, ok := sh.value.([]any)
	if !ok || watermark < 0 || watermark > 1<<53-1 || len(rows) > a.limit()+1 {
		return nil, &callError{Code: codeInternal, Message: "Backfill returned an invalid result or watermark."}
	}
	previous := int64(a.integer(afterArg, 0))
	checkpoint := previous
	for i, value := range rows {
		row, _ := value.(map[string]any)
		number, _ := row[idField].(json.Number)
		id, err := number.Int64()
		if err != nil || id <= previous || id > watermark {
			return nil, &callError{Code: codeInternal, Message: "Backfill returned an invalid, non-increasing or unsettled ID; no checkpoint was advanced."}
		}
		previous = id
		if i < a.limit() {
			checkpoint = id
		}
	}
	more := len(rows) > a.limit()
	if more {
		rows = rows[:a.limit()]
	}
	filtered := a.has("iata") || a.has("region") || a.has("scope") || a.has("payloadType") || a.has("routeType")
	if !more && !filtered && watermark > checkpoint {
		checkpoint = watermark
	}
	n := len(rows)
	scope[nextField] = checkpoint
	scope["commitSafeThroughId"] = watermark
	scope["checkpointSafety"] = "settled_insertion_ids"
	scope["additionalRowsExist"] = more
	scope["continuationAvailable"] = true
	scope["mode"] = kind + "_id_backfill"
	scope["requestedLimit"] = a.limit()
	scope["effectiveUpstreamLimit"] = a.limit() + 1
	env := &envelope{
		Data: rows, Scope: scope,
		Page:    &pageInfo{Truncated: more, ReturnedCount: &n},
		Summary: fmt.Sprintf("%d %s row(s), oldest ID first.", n, kind),
		Notes:   []string{"Resume with scope." + nextField + " as " + afterArg + " and unchanged filters. The watermark covers settled insertion IDs, not retention or out-of-band ID changes. Deduplicate by " + idField + "."},
	}
	if filtered {
		env.Notes = append(env.Notes, "Filters use current membership; rows that become eligible later may be missed. Rescan when filter or region membership changes.")
	}
	if sh.userText {
		env.Notes = append(env.Notes, untrustedNote)
	}
	return env, nil
}
