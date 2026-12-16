// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"encoding/json"
	"fmt"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// toResult renders the envelope as structured content plus the same JSON as text, for clients that
// read only text. An oversized answer is replaced by an error that says how to ask for less.
func toResult(env *envelope) *sdk.CallToolResult {
	body, err := json.Marshal(env)
	if err != nil {
		env = &envelope{Status: "error", Error: &callError{Code: codeInternal, Message: "The server could not encode this result."}}
		body, _ = json.Marshal(env)
	} else if len(body) > resultMaxBytes {
		env = &envelope{Status: "error", Error: &callError{Code: codeTooLarge,
			Message: "The result is too large to return. Lower the limit, narrow the area or time range, or use detail=concise."}}
		body, _ = json.Marshal(env)
	}
	content := []sdk.Content{&sdk.TextContent{Text: string(body)}}
	if env.Status == "ok" {
		if uri, ok := env.Links["resource"].(string); ok {
			for _, route := range resourceRoutes {
				if route.pattern.MatchString(uri) {
					content = append(content, &sdk.ResourceLink{URI: uri, Name: route.name, Title: route.title, Description: route.desc, MIMEType: jsonT})
					break
				}
			}
		}
	}
	return &sdk.CallToolResult{
		Content:           content,
		StructuredContent: json.RawMessage(body),
		IsError:           env.Status == "error",
	}
}
// respondList shapes a REST list answer (a page object or a bare array) into an envelope.
func respondList(raw json.RawMessage, a listOptions, scope map[string]any, what string) (*envelope, error) {
	if len(strings.TrimSpace(string(raw))) == 0 {
		return nil, &callError{Code: codeInternal, Message: "The server returned an empty body instead of a list."}
	}
	sh, err := shape(raw, a.detailed())
	if err != nil {
		return nil, err
	}
	rows, page, err := checkedList(sh.value, false)
	if err != nil {
		return nil, err
	}
	var items any = rows
	if page == nil {
		items, page = truncateList(rows, a.limit())
	}
	env := &envelope{Data: items, Page: page, Scope: scope}
	n := count(items)
	env.Summary = fmt.Sprintf("%d %s", n, what)
	switch {
	case page != nil && page.HasMore:
		env.Summary += "; more are available with page.nextCursor"
	case page != nil && page.Truncated:
		env.Summary += "; the list was cut at the limit, so narrow the filters to see the rest"
	}
	env.Notes = sh.appendNotes(env.Notes)
	return env, nil
}

// respondOne shapes a single REST object into an envelope.
func respondOne(raw json.RawMessage, detailed bool, scope map[string]any, summary string) (*envelope, error) {
	sh, err := shape(raw, detailed)
	if err != nil {
		return nil, err
	}
	data, ok := sh.value.(map[string]any)
	if !ok || len(data) == 0 {
		return nil, &callError{Code: codeInternal, Message: "The server returned a missing or malformed object."}
	}
	env := &envelope{Data: data, Scope: scope, Summary: summary}
	env.Notes = sh.appendNotes(env.Notes)
	return env, nil
}
