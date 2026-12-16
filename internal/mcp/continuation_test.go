// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"net/http"
	"testing"
	"time"
)

func TestContinuationBindsToolFiltersAndRelativeWindow(t *testing.T) {
	f := newFakeReads()
	f.json("/iatas", `[{"iata":"YOW"},{"iata":"YUL"}]`)
	var since string
	f.routes["/packets"] = func(r *http.Request) (int, string) {
		q := r.URL.Query()
		if since == "" {
			since = q.Get("since")
		} else if q.Get("since") != since {
			t.Errorf("relative cutoff moved: %v", q)
		}
		return 200, `{"items":[{"packetHash":"a"}],"hasMore":true,"nextPageCursor":"rest-page"}`
	}
	cs := connect(t, newTestServer(t, testConfig(t, nil), f).URL, "")
	env, res := call(t, cs, "beacon_search_packets", map[string]any{"iata":"YOW", "since":"24h"})
	if res.IsError || env.Page == nil || env.Page.NextCursor == "" {
		t.Fatalf("first page: %+v", env)
	}
	cursor := env.Page.NextCursor
	before := f.count()
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"beacon_search_packets", map[string]any{"iata":"YUL","since":"24h","cursor":cursor}},
		{"beacon_search_packets", map[string]any{"iata":"YOW","since":"48h","cursor":cursor}},
		{"beacon_search_nodes", map[string]any{"iata":"YOW","cursor":cursor}},
	} {
		env, res := call(t, cs, tc.name, tc.args)
		if !res.IsError || env.Error == nil || env.Error.Code != codeInvalidArgument {
			t.Fatalf("changed filters accepted: %+v", env)
		}
	}
	if f.count() != before {
		t.Fatal("invalid continuations reached REST")
	}
	env, res = call(t, cs, "beacon_search_packets", map[string]any{"iata":"YOW","since":"24h","limit":1,"detail":"detailed","cursor":cursor})
	if res.IsError || env.Page == nil || f.last(t).URL.Query().Get("pageCursor") != "rest-page" {
		t.Fatalf("valid continuation rejected: %+v", env)
	}
}

func TestContinuationAnchorDoesNotMove(t *testing.T) {
	tl := &tool{name: "test", args: []arg{argCursor, argSince}}
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	first := args{"since":"24h"}
	c, err := prepareContinuation(tl, first, now)
	if err != nil {
		t.Fatal(err)
	}
	env := &envelope{Page: &pageInfo{HasMore:true, NextCursor:"opaque"}}
	if err := c.finish(env); err != nil {
		t.Fatal(err)
	}
	next := args{"since":"24h","cursor":env.Page.NextCursor}
	if _, err := prepareContinuation(tl, next, now.Add(time.Hour)); err != nil || next.str("since") != first.str("since") || next.str("cursor") != "opaque" {
		t.Fatalf("unstable continuation: %v %v", next, err)
	}
	env = &envelope{Page: &pageInfo{HasMore:true}}
	if err := c.finish(env); err == nil {
		t.Fatal("accepted unusable continuation")
	}
}

func TestEmptyPhysicalRegionAndMissingBorder(t *testing.T) {
	f := newFakeReads()
	f.json("/regions", `[{"id":1,"slug":"empty","iatas":[]}]`)
	f.json("/iatas", `[{"iata":"YOW"}]`)
	f.fail("/iatas/YOW/border", http.StatusNoContent, "")
	cs := connect(t, newTestServer(t, testConfig(t, nil), f).URL, "")
	env, res := call(t, cs, "beacon_search_nodes", map[string]any{"region":"empty","areaMatch":"located_in"})
	if res.IsError || env.Status != "ok" || env.Page == nil || env.Page.HasMore || f.count() != 1 {
		t.Fatalf("empty region: %+v", env)
	}
	env, res = call(t, cs, "beacon_search_nodes", map[string]any{"iata":"YOW","areaMatch":"located_in"})
	if !res.IsError || env.Error == nil || env.Error.Reason != "AREA_BORDER_MISSING" {
		t.Fatalf("missing border: %+v", env)
	}
}

func TestChannelFiltersRejectedBeforeREST(t *testing.T) {
	f := newFakeReads()
	cs := connect(t, newTestServer(t, testConfig(t, nil), f).URL, "")
	for _, arguments := range []map[string]any{
		{"channelId":1,"channelHash":"ab"},
		{"channelId":2147483648},
	} {
		env, res := call(t, cs, "beacon_search_messages", arguments)
		if !res.IsError || env.Error == nil || env.Error.Code != codeInvalidArgument || f.count() != 0 {
			t.Fatalf("invalid channel filters: %+v", env)
		}
	}
}
