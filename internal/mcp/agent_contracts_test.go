// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUnknownAreasDoNotBecomeZeroTraffic(t *testing.T) {
	f := newFakeReads()
	f.json("/iatas", `[{"iata":"YOW","lat":45.3,"lon":-75.6}]`)
	f.json("/regions", `[{"slug":"east"}]`)
	cs := connect(t, newTestServer(t, testConfig(t, nil), f).URL, "")
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"beacon_get_network_overview", map[string]any{"iata":"YOW,XXX"}},
		{"beacon_get_network_overview", map[string]any{"region":"unknown"}},
		{"beacon_list_area_carriers", map[string]any{"from":"YOW","to":"XXX"}},
		{"beacon_analyze_crossings", map[string]any{"sideA":"YOW","sideB":"XXX"}},
	} {
		env, _ := call(t, cs, tc.tool, tc.args)
		if env.Status != "not_found" || !strings.Contains(env.Summary, "beacon_list_areas") {
			t.Errorf("%s: want actionable not_found, got %+v", tc.tool, env)
		}
	}
}

func TestScopeBreakdownSortsBeforeLimit(t *testing.T) {
	raw := json.RawMessage(`[{"name":"#a","packetCount":0},{"name":"#b","packetCount":0},{"name":"#z","packetCount":8,"hourly":[1]},{"name":"#y","packetCount":5}]`)
	env, err := scopeBreakdown(raw, args{"limit":1}, map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	rows := env.Data.([]any)
	row := rows[0].(map[string]any)
	if len(rows) != 1 || row["name"] != "#z" || row["hourly"] != nil || env.Page == nil || !env.Page.Truncated || env.Page.TotalCount == nil || *env.Page.TotalCount != 2 {
		t.Fatalf("scope output: %+v", env)
	}
	env, err = scopeBreakdown(raw, args{"limit":4,"includeEmpty":true,"includeHourly":true}, map[string]any{})
	if err != nil || count(env.Data) != 4 || env.Data.([]any)[0].(map[string]any)["hourly"] == nil {
		t.Fatalf("inventory output: %+v %v", env, err)
	}
}

func TestPacketBackfillUsesObservationCheckpoint(t *testing.T) {
	f := newFakeReads()
	f.routes["/packets/backfill"] = func(r *http.Request) (int,string) {
		q := r.URL.Query()
		if q.Get("limit") != "3" {
			t.Errorf("lookahead limit: %s", q.Get("limit"))
		}
		if q.Get("afterObservationId") == "10" {
			return 200, `[{"observationId":11,"packetHash":"a"},{"observationId":12,"packetHash":"a"},{"observationId":13,"packetHash":"b"}]`
		}
		if q.Get("afterObservationId") == "12" {
			return 200, `[{"observationId":13,"packetHash":"b"}]`
		}
		return 400, `{"error":{"message":"unexpected checkpoint"}}`
	}
	cs := connect(t, newTestServer(t, testConfig(t,nil), f).URL, "")
	env, _ := call(t, cs, "beacon_search_packets", map[string]any{"afterObservationId":10,"limit":2})
	if env.Status != "ok" || env.Page == nil || !env.Page.HasMore || (env.Page.NextAfterObservationID == nil || *env.Page.NextAfterObservationID != 12) || count(env.Data) != 2 {
		t.Fatalf("first page: %+v", env)
	}
	env, _ = call(t, cs, "beacon_search_packets", map[string]any{"afterObservationId":*env.Page.NextAfterObservationID,"limit":2})
	if env.Status != "ok" || env.Page == nil || env.Page.HasMore || (env.Page.NextAfterObservationID == nil || *env.Page.NextAfterObservationID != 13) || count(env.Data) != 1 {
		t.Fatalf("last page: %+v", env)
	}
}

func TestBackfillRejectsMissingObservationID(t *testing.T) {
	_, err := backfillResult(json.RawMessage(`[{"packetHash":"a"}]`),args{"afterObservationId":10},map[string]any{})
	if err == nil {
		t.Fatal("a missing observation ID must not create a false checkpoint")
	}
}

func TestCoverageAndSignalAverage(t *testing.T) {
	sh, err := shape(json.RawMessage(`{"hours":[{"status":"complete"},{"status":"missing"}],"summary":{"rssiSum":-200,"rssiSamples":2,"snrSamples":0,"snrSum":0}}`), false)
	if err != nil {
		t.Fatal(err)
	}
	env := &envelope{Data:sh.value}
	addSeriesCoverage(env)
	data := env.Data.(map[string]any)
	coverage := data["coverage"].(map[string]any)
	stats := data["summary"].(map[string]any)
	if coverage["status"] != "partial" || coverage["missingHours"] != 1 || stats["rssiAvg"] != float64(-100) || stats["snrAvg"] != nil {
		t.Fatalf("coverage: %+v stats: %+v",coverage,stats)
	}
}

func TestAreaMetadataIncludesStockholmAndAccentSearch(t *testing.T) {
	f := newFakeReads()
	f.json("/iatas", `[{"iata":"STO","displayName":"Stockholms län"},{"iata":"JKG","displayName":"Jönköpings län"}]`)
	f.json("/regions", `[]`)
	cs := connect(t,newTestServer(t,testConfig(t,nil),f).URL,"")
	env,_ := call(t,cs,"beacon_list_areas",map[string]any{"search":"STO","country":"SE"})
	if env.Status != "ok" {
		t.Fatalf("STO country lookup: %+v",env)
	}
	env,_ = call(t,cs,"beacon_list_areas",map[string]any{"search":"Jonkoping"})
	if env.Status != "ok" {
		t.Fatalf("accent-insensitive lookup: %+v",env)
	}
}

func TestHTTPRetryBodyMatchesHeader(t *testing.T) {
	w := httptest.NewRecorder()
	w.Header().Set("Retry-After","18")
	httpError(w,http.StatusTooManyRequests,"rate_limited","Retry later.")
	var body struct{ Error struct{ RetryAfter int `json:"retryAfterSeconds"` } `json:"error"` }
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body.Error.RetryAfter != 18 {
		t.Fatalf("retry body %s: %v",w.Body.String(),err)
	}
}

func TestProgressCountsOnlyCompletedReadsBeforeCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var progress []int
	ctx = context.WithValue(ctx,toolProgressKey{},&toolProgress{notify:func(_ context.Context,n int){progress=append(progress,n)}})
	reportReadProgress(ctx)
	reportReadProgress(ctx)
	cancel()
	reportReadProgress(ctx)
	if len(progress) != 2 || progress[0] != 1 || progress[1] != 2 {
		t.Fatalf("progress: %v",progress)
	}
}

func TestCompareSameCanonicalNode(t *testing.T) {
	f := newFakeReads()
	f.json("/nodes/"+nodeA,`{"id":"`+nodeA+`"}`)
	f.json("/nodes/"+nodeA+"/activity",`{}`)
	cs := connect(t,newTestServer(t,testConfig(t,nil),f).URL,"")
	env,res := call(t,cs,"beacon_compare_nodes",map[string]any{"nodeA":nodeA,"nodeB":strings.ToUpper(nodeA)})
	if !res.IsError || env.Error == nil || env.Error.Code != codeInvalidArgument {
		t.Fatalf("self comparison: %+v",env)
	}
}


func TestNodeAreaSearchSeparatesHearingAndLocation(t *testing.T) {
	f := newFakeReads()
	f.json("/iatas", `[{"iata":"YOW","lat":45.3,"lon":-75.6}]`)
	f.json("/iatas/YOW/border", `{"type":"Feature","properties":{},"geometry":{"type":"Polygon","coordinates":[[[-76,45],[-75,45],[-75,46],[-76,46],[-76,45]]]}}`)
	f.routes["/nodes"] = func(r *http.Request) (int,string) {
		outside := `{"id":"`+nodeA+`","name":"heard outside","lat":44,"lng":-75.5,"iatas":[{"iata":"YOW","lastHeard":1767225600000}]}`
		inside := `{"id":"`+nodeB+`","name":"inside","lat":45.5,"lng":-75.5,"iatas":[{"iata":"YUL","lastHeard":1767225600000}]}`
		if r.URL.Query().Get("iatas") == "YOW" {
			return 200, `{"items":[`+outside+`],"hasMore":false}`
		}
		if r.URL.Query().Has("iatas") {
			t.Errorf("physical search must not apply historical hearing prefilter: %v",r.URL.Query())
		}
		return 200, `{"items":[`+outside+`,`+inside+`,{"id":"unknown"}],"hasMore":false}`
	}
	cs := connect(t,newTestServer(t,testConfig(t,nil),f).URL,"")
	env,_ := call(t,cs,"beacon_search_nodes",map[string]any{"iata":"YOW"})
	if env.Status != "ok" || count(env.Data) != 1 || env.Data.([]any)[0].(map[string]any)["id"] != nodeA {
		t.Fatalf("heard result: %+v",env)
	}
	env,_ = call(t,cs,"beacon_search_nodes",map[string]any{"iata":"YOW","areaMatch":"located_in"})
	if env.Status != "ok" || count(env.Data) != 1 || env.Data.([]any)[0].(map[string]any)["id"] != nodeB || env.Scope["unknownPositionRows"] != float64(1) {
		t.Fatalf("physical result: %+v",env)
	}
	env,_ = call(t,cs,"beacon_search_nodes",map[string]any{"iata":"YOW","heardSince":"2026-01-02"})
	if env.Status != "ok" || count(env.Data) != 0 {
		t.Fatalf("hearing cutoff result: %+v",env)
	}
}

func TestAreaLocalSortRefusesIncompleteCandidateSet(t *testing.T) {
	f := newFakeReads()
	f.json("/iatas", `[{"iata":"YOW"}]`)
	f.json("/nodes", `{"items":[{"id":"`+nodeA+`","iatas":[{"iata":"YOW","lastHeard":1767225600000}]}],"hasMore":true,"nextPageCursor":"more"}`)
	cs := connect(t,newTestServer(t,testConfig(t,nil),f).URL,"")
	env,res := call(t,cs,"beacon_search_nodes",map[string]any{"iata":"YOW","sort":"lastHeardInArea","limit":1})
	if !res.IsError || env.Error == nil || env.Error.Code != codeInvalidArgument {
		t.Fatalf("must not claim global area-local rank from one page: %+v",env)
	}
}

func TestBackfillEmptyInitialCheckpointIsZero(t *testing.T) {
	env, err := backfillResult(json.RawMessage(`[]`),args{"afterObservationId":0},map[string]any{})
	if err != nil || env.Page == nil || env.Page.NextAfterObservationID == nil || *env.Page.NextAfterObservationID != 0 || env.Page.HasMore {
		t.Fatalf("initial checkpoint: %+v, %v",env,err)
	}
}

func TestAreaComparisonRejectsEquivalentMembership(t *testing.T) {
	f := newFakeReads()
	f.json("/iatas", `[{"iata":"YOW"}]`)
	f.json("/regions", `[{"id":1,"slug":"east","iatas":["YOW"]}]`)
	f.json("/stats/overview", `{"windowHours":24}`)
	f.json("/stats/node-types", `[]`)
	cs := connect(t,newTestServer(t,testConfig(t,nil),f).URL,"")
	env,res := call(t,cs,"beacon_compare_areas",map[string]any{"areaA":"YOW","areaB":"EAST"})
	if !res.IsError || env.Error == nil || env.Error.Code != codeInvalidArgument {
		t.Fatalf("equivalent area comparison: %+v",env)
	}
}

func TestRawUnknownAreaAndMissingPosition(t *testing.T) {
	f := newFakeReads()
	f.json("/iatas", `[{"iata":"YOW","lat":45.3,"lon":-75.6},{"iata":"YUL"}]`)
	cs := connect(t,newTestServer(t,testConfig(t,nil),f).URL,"")
	env,_ := call(t,cs,"beacon_call_operation",map[string]any{"operation":"stats.overview","parameters":map[string]any{"iatas":"YOW,XXX"}})
	if env.Status != "not_found" || env.Reason != "UNKNOWN_AREA" {
		t.Fatalf("raw unknown area: %+v",env)
	}
	env,res := call(t,cs,"beacon_list_area_carriers",map[string]any{"from":"YOW","to":"YUL"})
	if !res.IsError || env.Error == nil || env.Error.Reason != "AREA_POSITION_MISSING" {
		t.Fatalf("missing position: %+v",env)
	}
}
