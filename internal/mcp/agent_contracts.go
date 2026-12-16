// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// validateAreaQuery uses the deployment's own catalogue, not a global airport
// register. A configured area can legitimately have no observations.
func (s *service) validateAreaQuery(ctx context.Context, q url.Values) error {
	if codes := q.Get("iatas"); codes != "" {
		return s.validateAreaCodes(ctx, codes, false)
	}
	if region := q.Get("region"); region != "" {
		raw, err := s.get(ctx, "/regions", nil)
		if err != nil {
			return err
		}
		var rows []struct {
			Slug string `json:"slug"`
		}
		if err := json.Unmarshal(raw, &rows); err != nil {
			return err
		}
		for _, row := range rows {
			if strings.EqualFold(row.Slug, region) {
				q.Set("region", row.Slug)
				return nil
			}
		}
		return &callError{Code: codeNotFound, Message: "No region matches " + quote(region) + ". Use beacon_list_areas."}
	}
	return nil
}

func (s *service) validateAreaCodes(ctx context.Context, codes string, position bool) error {
	raw, err := s.get(ctx, "/iatas", nil)
	if err != nil {
		return err
	}
	var rows []struct {
		IATA string   `json:"iata"`
		Lat  *float64 `json:"lat"`
		Lon  *float64 `json:"lon"`
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		return err
	}
	for _, code := range strings.Split(codes, ",") {
		code = strings.ToUpper(strings.TrimSpace(code))
		found := false
		for _, row := range rows {
			if row.IATA != code {
				continue
			}
			found = true
			if position && (row.Lat == nil || row.Lon == nil) {
				return errInvalid("Area %q has no position on record.", code)
			}
			break
		}
		if !found {
			return &callError{Code: codeNotFound, Message: "No area matches " + quote(code) + ". Use beacon_list_areas."}
		}
	}
	return nil
}

func (s *service) validateAreaSides(ctx context.Context, a, b string, position bool) error {
	left := map[string]bool{}
	for _, code := range strings.Split(a, ",") {
		left[code] = true
	}
	for _, code := range strings.Split(b, ",") {
		if left[code] {
			return errInvalid("The two sides must be disjoint; %q occurs on both.", code)
		}
	}
	return s.validateAreaCodes(ctx, a+","+b, position)
}

// backfillResult keeps the checkpoint in observation-ID order. A hash can
// occur more than once. The ID is a continuation, not a committed high-water
// mark: clients still need replay/deduplication if inserts commit out of order.
func backfillResult(raw json.RawMessage, a args, scope map[string]any) (*envelope, error) {
	sh, err := shape(raw, a.detailed())
	if err != nil {
		return nil, err
	}
	rows, ok := sh.value.([]any)
	if !ok {
		return nil, &callError{Code: codeInternal, Message: "Backfill returned an unexpected result."}
	}
	limit := a.limit()
	more := len(rows) > limit
	if more {
		rows = rows[:limit]
	}
	checkpoint := int64(a.integer("afterObservationId", 0))
	for _, v := range rows {
		row, _ := v.(map[string]any)
		n, _ := row["observationId"].(json.Number)
		id, err := n.Int64()
		if err != nil || id <= checkpoint {
			return nil, &callError{Code: codeInternal, Message: "Backfill did not return increasing observation IDs."}
		}
		checkpoint = id
	}
	n := len(rows)
	env := &envelope{
		Data: rows, Scope: scope,
		Page: &pageInfo{HasMore: more, NextAfterObservationID: checkpoint, ReturnedCount: &n},
		Summary: fmt.Sprintf("%d observation row(s); the same packet hash can occur more than once. Continue with page.nextAfterObservationId.", n),
		Notes: []string{"Observation IDs are ordered by ID, not commit time. Concurrent inserts may require replay; deduplicate by observationId."},
	}
	if sh.userText {
		env.Notes = append(env.Notes, untrustedNote)
	}
	return env, nil
}

func addSeriesCoverage(env *envelope) {
	data, ok := env.Data.(map[string]any)
	if !ok {
		return
	}
	hours, ok := data["hours"].([]any)
	if !ok {
		return
	}
	complete, partial, missing := 0, 0, 0
	for _, v := range hours {
		row, _ := v.(map[string]any)
		switch row["status"] {
		case "complete":
			complete++
		case "partial":
			partial++
		default:
			missing++
		}
	}
	status := "complete"
	if len(hours) == 0 || missing == len(hours) {
		status = "missing"
	} else if partial+missing > 0 {
		status = "partial"
	}
	data["coverage"] = map[string]any{
		"status": status, "requestedHours": len(hours), "completeHours": complete,
		"partialHours": partial, "missingHours": missing,
	}
	env.Summary = fmt.Sprintf("Hourly activity: %d complete, %d partial and %d missing hours. Missing hours are not zero-traffic hours. Packet counts sum hourly distinct hashes.", complete, partial, missing)
}
