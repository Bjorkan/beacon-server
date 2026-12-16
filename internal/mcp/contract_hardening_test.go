// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAdvertisedInputTypesAndLength(t *testing.T) {
	tool := &tool{name: "test", args: []arg{
		argLimit, argCursor,
		{name: "flag", kind: "boolean"},
		{name: "name", kind: "string"},
		{name: "parameters", kind: "object"},
	}}
	for _, raw := range []string{
		`{"limit":"2"}`,
		`{"flag":"true"}`,
		`{"parameters":"{}"}`,
		`{"name":null}`,
	} {
		if _, err := tool.parse(json.RawMessage(raw)); err == nil {
			t.Errorf("accepted schema-incompatible arguments: %s", raw)
		}
	}
	props := tool.inputSchema()["properties"].(map[string]any)
	if props["cursor"].(map[string]any)["maxLength"] != maxCursorLen {
		t.Fatal("cursor length not advertised")
	}
	name := strings.Repeat("å", 256)
	body, _ := json.Marshal(map[string]any{"name": name, "limit": 2, "flag": true, "parameters": map[string]any{}})
	if _, err := tool.parse(body); err != nil {
		t.Fatalf("valid unicode or typed input rejected: %v", err)
	}
}

func TestEntityResolutionRejectsMalformedPages(t *testing.T) {
	for _, raw := range []string{
		`{}`, `null`, `[]`, `{"items":{}}`,
		`{"items":[null]}`, `{"items":[{"id":"bad"}]}`,
		`{"items":[],"hasMore":"false"}`,
	} {
		if _, _, err := decodeEntityPage(json.RawMessage(raw)); err == nil {
			t.Errorf("accepted malformed entity page: %s", raw)
		}
	}
	for _, raw := range []string{`{"items":[]}`, `{"items":null,"hasMore":false}`} {
		if rows, more, err := decodeEntityPage(json.RawMessage(raw)); err != nil || more || len(rows) != 0 {
			t.Fatalf("valid empty page: %s: %v", raw, err)
		}
	}
}

func TestTimestampConversionAndUnknownSentinel(t *testing.T) {
	for _, detailed := range []bool{false, true} {
		sh, err := shape(json.RawMessage(`{"since":0,"lastAttempt":946684800000,"lastPacketAt":0,"customAt":1767225600000,"clockDriftSeconds":20}`), detailed)
		if err != nil {
			t.Fatal(err)
		}
		row := normalizeToolTimes("", sh.value).(map[string]any)
		if row["since"] != "1970-01-01T00:00:00Z" || row["lastAttempt"] != "2000-01-01T00:00:00Z" || row["lastPacketAt"] != nil || row["customAt"] != json.Number("1767225600000") || row["clockDriftSeconds"] != json.Number("20") {
			t.Fatalf("timestamp contract: %+v", row)
		}
	}
}

func TestDetailedMessageTextAndClippingNotice(t *testing.T) {
	raw := json.RawMessage(`[{"id":1,"content":"first\nsecond\tthird"}]`)
	env, err := respondList(raw, args{"detail": "detailed"}, nil, "messages")
	if err != nil || env.Data.([]any)[0].(map[string]any)["content"] != "first\nsecond\tthird" {
		t.Fatalf("detailed message lost formatting: %+v, %v", env, err)
	}
	body, _ := json.Marshal([]any{map[string]any{"content": strings.Repeat("x", detailedStringMax+1)}})
	env, err = respondList(body, args{"detail": "detailed"}, nil, "messages")
	if err != nil || !strings.Contains(strings.Join(env.Notes, " "), "clipped") {
		t.Fatalf("missing clipping notice: %+v, %v", env, err)
	}
}

func TestAllToolSchemasResolveAndRejectWrongOutput(t *testing.T) {
	for _, tool := range allTools() {
		if _, err := resolveSchema(tool.inputSchema()); err != nil {
			t.Errorf("%s input schema: %v", tool.name, err)
		}
		validator, err := resolveSchema(outputSchema(tool.name))
		if err != nil {
			t.Fatalf("%s output schema: %v", tool.name, err)
		}
		if err := validateStructuredResult(validator, toResult(&envelope{Status: "ok"})); err != nil {
			t.Errorf("%s valid result: %v", tool.name, err)
		}
		if err := validateStructuredResult(validator, toResult(&envelope{Status: "bogus"})); err == nil {
			t.Errorf("%s accepted an invalid output status", tool.name)
		}
	}
	validator, err := resolveSchema(outputSchema("beacon_search_nodes"))
	if err != nil {
		t.Fatal(err)
	}
	if err := validateStructuredResult(validator, toResult(&envelope{Status: "ok", Data: map[string]any{"unexpected": true}})); err == nil {
		t.Fatal("accepted object instead of node array")
	}
}

func TestMalformedOriginRejected(t *testing.T) {
	s := &service{}
	r := httptest.NewRequest("POST", "https://beacon.test/mcp", nil)
	for _, origin := range []string{"ftp://beacon.test", "https://user@beacon.test", "https://beacon.test/path", "https://beacon.test?x=1", "https://beacon.test#x"} {
		r.Header.Set("Origin", origin)
		if s.originAllowed(r) {
			t.Errorf("accepted malformed origin: %s", origin)
		}
	}
	r.Header.Set("Origin", "https://beacon.test")
	if !s.originAllowed(r) {
		t.Fatal("rejected same-host HTTPS origin")
	}
}

func TestPhysicalSearchFillsSparsePagesWithoutSkippingMatches(t *testing.T) {
	f := newFakeReads()
	f.json("/iatas", `[{"iata":"YOW"}]`)
	f.json("/iatas/YOW/border", `{"type":"Feature","properties":{},"geometry":{"type":"Polygon","coordinates":[[[-76,45],[-75,45],[-75,46],[-76,46],[-76,45]]]}}`)
	f.routes["/nodes"] = func(r *http.Request) (int, string) {
		q := r.URL.Query()
		switch q.Get("pageCursor") {
		case "":
			if q.Get("limit") != "2" {
				t.Errorf("initial limit: %s", q.Get("limit"))
			}
			return 200, `{"items":[{"id":"` + nodeA + `","lat":44,"lng":-75.5},{"id":"` + nodeB + `","lat":45.5,"lng":-75.5}],"hasMore":true,"nextPageCursor":"p2"}`
		case "p2":
			if q.Get("limit") != "1" {
				t.Errorf("continuation must request only remaining slots: %s", q.Get("limit"))
			}
			return 200, `{"items":[{"id":"00000000-0000-0000-0000-000000000003","lat":45.6,"lng":-75.5}],"hasMore":true,"nextPageCursor":"p3"}`
		case "p3":
			return 200, `{"items":[{"id":"00000000-0000-0000-0000-000000000004","lat":45.7,"lng":-75.5}],"hasMore":false}`
		default:
			t.Errorf("unexpected cursor: %s", q.Get("pageCursor"))
			return 500, "{}"
		}
	}
	cs := connect(t, newTestServer(t, testConfig(t, nil), f).URL, "")
	args := map[string]any{"iata": "YOW", "areaMatch": "located_in", "limit": 2}
	env, res := call(t, cs, "beacon_search_nodes", args)
	if res.IsError || count(env.Data) != 2 || env.Page == nil || !env.Page.HasMore || env.Page.NextCursor == "" || env.Scope["candidatePagesScanned"] != float64(2) {
		t.Fatalf("sparse page: %+v", env)
	}
	args["cursor"] = env.Page.NextCursor
	env, res = call(t, cs, "beacon_search_nodes", args)
	if res.IsError || count(env.Data) != 1 || env.Page == nil || env.Page.HasMore || env.Data.([]any)[0].(map[string]any)["id"] != "00000000-0000-0000-0000-000000000004" {
		t.Fatalf("next page lost or repeated matches: %+v", env)
	}
}
