// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"encoding/json"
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
