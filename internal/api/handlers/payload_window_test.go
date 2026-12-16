// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handlers

import (
	"strconv"
	"testing"
	"time"
)

func TestPayloadBreakdownWindow(t *testing.T) {
	end := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	start := end.Add(-24 * time.Hour)
	for _, tc := range []struct {
		name       string
		since      time.Time
		untilValue string
		wantStart  time.Time
		wantEnd    time.Time
		wantErr    bool
	}{
		{"legacy", start.Add(time.Minute), "", start.Add(time.Minute), time.Time{}, false},
		{"default start", time.Time{}, strconv.FormatInt(end.UnixMilli(), 10), start, end, false},
		{"round both", start.Add(time.Minute), strconv.FormatInt(end.Add(time.Minute).UnixMilli(), 10), start, end, false},
		{"epoch", time.Time{}, "0", time.UnixMilli(0).UTC().Add(-24 * time.Hour), time.UnixMilli(0).UTC(), false},
		{"invalid end", start, "bad", time.Time{}, time.Time{}, true},
		{"same hour", end, strconv.FormatInt(end.Add(time.Minute).UnixMilli(), 10), time.Time{}, time.Time{}, true},
		{"reversed", end.Add(time.Hour), strconv.FormatInt(end.UnixMilli(), 10), time.Time{}, time.Time{}, true},
		{"zero time", start, strconv.FormatInt((time.Time{}).UnixMilli(), 10), time.Time{}, time.Time{}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			since, until, err := payloadBreakdownWindow(tc.since, tc.untilValue)
			if tc.wantErr {
				if err == nil {
					t.Fatal("accepted invalid window")
				}
				return
			}
			if err != nil || !since.Equal(tc.wantStart) || !until.Equal(tc.wantEnd) {
				t.Fatalf("window %v to %v: %v", since, until, err)
			}
		})
	}
}
