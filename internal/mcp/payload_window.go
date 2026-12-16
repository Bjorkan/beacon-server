// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"encoding/json"
	"net/url"
	"strconv"
	"time"
)

// pinPayloadWindow uses the actual overview bounds, in either shaped timestamp
// format. A missing or malformed bound must not fall back to another window.
func pinPayloadWindow(q url.Values, overview map[string]any) error {
	parse := func(value any) (int64, bool) {
		switch v := value.(type) {
		case json.Number:
			ms, err := v.Int64()
			return ms, err == nil
		case string:
			t, err := time.Parse(time.RFC3339Nano, v)
			return t.UnixMilli(), err == nil && t.Nanosecond() == 0
		default:
			return 0, false
		}
	}
	since, startOK := parse(overview["since"])
	until, endOK := parse(overview["until"])
	hour := int64(time.Hour / time.Millisecond)
	if !startOK || !endOK || since >= until || since%hour != 0 || until%hour != 0 {
		return &callError{Code: codeInternal, Message: "The overview did not supply valid UTC hour boundaries; the payload breakdown cannot be aligned."}
	}
	q.Set("since", strconv.FormatInt(since, 10))
	q.Set("until", strconv.FormatInt(until, 10))
	return nil
}
