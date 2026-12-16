// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handlers

import (
	"errors"
	"strconv"
	"time"
)

// payloadBreakdownWindow preserves the legacy unbounded request when until is
// absent. Bounded requests use whole UTC hours and an exclusive upper bound.
func payloadBreakdownWindow(since time.Time, untilValue string) (time.Time, time.Time, error) {
	if untilValue == "" {
		return since, time.Time{}, nil
	}
	ms, err := strconv.ParseInt(untilValue, 10, 64)
	if err != nil {
		return time.Time{}, time.Time{}, errors.New("until must be epoch milliseconds")
	}
	until := time.UnixMilli(ms).UTC().Truncate(time.Hour)
	if until.IsZero() {
		return time.Time{}, time.Time{}, errors.New("until must not be the zero time")
	}
	if since.IsZero() {
		since = until.Add(-24 * time.Hour)
	} else {
		since = since.UTC().Truncate(time.Hour)
	}
	if !since.Before(until) {
		return time.Time{}, time.Time{}, errors.New("since must be earlier than until after rounding to UTC hours")
	}
	return since, until, nil
}
