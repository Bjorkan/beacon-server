// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMalformedListResponsesAreNotZeroResults(t *testing.T) {
	for _, raw := range []string{
		`{} {}`,
		`{"items":"wrong"}`,
		`{"items":[],"hasMore":"true"}`,
		`{"items":null,"hasMore":true}`,
		`{"unexpected":[]}`,
	} {
		if env, err := respondList(json.RawMessage(raw), args{}, nil, "row(s)"); err == nil {
			t.Errorf("malformed response accepted: %s: %+v", raw, env)
		}
	}
	for _, raw := range []string{`[]`, `null`, `{"items":null,"hasMore":false}`, `{"items":[],"hasMore":false}`} {
		env, err := respondList(json.RawMessage(raw), args{}, nil, "row(s)")
		if err != nil || count(env.Data) != 0 {
			t.Fatalf("valid empty response rejected: %s: %v", raw, err)
		}
	}
}

func TestAreaSearchRejectsMalformedPage(t *testing.T) {
	f := newFakeReads()
	f.json("/iatas", `[{"iata":"YOW"}]`)
	f.json("/nodes", `{"items":{},"hasMore":false}`)
	cs := connect(t, newTestServer(t, testConfig(t, nil), f).URL, "")
	env, res := call(t, cs, "beacon_search_nodes", map[string]any{"iata": "YOW"})
	if !res.IsError || env.Error == nil || env.Error.Code != codeInternal {
		t.Fatalf("malformed node page accepted: %+v", env)
	}
}

func TestProjectionCanRequestNormallyOmittedFields(t *testing.T) {
	f := newFakeReads()
	f.json("/nodes", `{"items":[{"id":"`+nodeA+`","name":"ridge","metadata":{"custom":7},"rawPayload":"hidden"}],"hasMore":false}`)
	cs := connect(t, newTestServer(t, testConfig(t, nil), f).URL, "")
	env, res := call(t, cs, "beacon_search_nodes", map[string]any{"fields": "metadata,missingField"})
	if res.IsError || count(env.Data) != 1 {
		t.Fatalf("projection: %+v", env)
	}
	row := env.Data.([]any)[0].(map[string]any)
	if row["metadata"] == nil || row["rawPayload"] != nil || row["id"] != nodeA || !strings.Contains(strings.Join(env.Notes, " "), "missingField") {
		t.Fatalf("projection lost data or diagnostics: %+v", env)
	}
	before := f.count()
	env, res = call(t, cs, "beacon_search_nodes", map[string]any{"fields": "metadata", "summaryOnly": true})
	if !res.IsError || env.Error == nil || env.Error.Code != codeInvalidArgument || f.count() != before {
		t.Fatalf("conflicting projection reached REST: %+v", env)
	}
}

func TestMalformedTrafficFiltersAreRejectedBeforeREST(t *testing.T) {
	f := newFakeReads()
	cs := connect(t, newTestServer(t, testConfig(t, nil), f).URL, "")
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"beacon_search_packets", map[string]any{"hashPrefix": "xyz"}},
		{"beacon_list_channels", map[string]any{"hash": "abcd"}},
		{"beacon_search_routes", map[string]any{"iata": "YOW", "from": "a", "to": "aa"}},
	} {
		env, res := call(t, cs, tc.tool, tc.args)
		if !res.IsError || env.Error == nil || env.Error.Code != codeInvalidArgument || f.count() != 0 {
			t.Fatalf("%s: %+v", tc.tool, env)
		}
	}
}
