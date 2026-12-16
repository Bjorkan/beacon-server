// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// register adds the tool to the server with read-only annotations.
func (s *service) register(t *tool) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("mcp: registering %s: %v", t.name, p)
		}
	}()
	// AddTool panics for invalid static schemas. Keep that failure confined
	// to MCP initialization rather than taking down Beacon Core.
	if t.typed != nil && t.typed.err != nil {
		return fmt.Errorf("mcp: invalid input schema for %s: %w", t.name, t.typed.err)
	}
	closed := false
	definition := &sdk.Tool{
		Name: t.name, Title: t.title, Description: t.desc,
		InputSchema: t.inputSchema(), OutputSchema: outputSchema(t.name),
		Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: &closed},
	}
	if t.typed != nil {
		t.typed.register(s, t, definition)
	} else {
		registerSDK[json.RawMessage](s, t, definition, nil)
	}
	s.tools = append(s.tools, t)
	return nil
}

// callTool applies Beacon-specific policy after the SDK validates the wire
// input. Typed tools can pass normalized arguments directly; legacy tools
// still read the original JSON for exact integer and receipt semantics.
func (s *service) callTool(ctx context.Context, t *tool, req *sdk.CallToolRequest, typed args) *sdk.CallToolResult {
	if s.cfg.Progress {
		ctx = withToolProgress(ctx, req)
	}
	c := caller{name: "public"}
	if req.Extra != nil {
		c = callerFrom(req.Extra.Header)
	}
	ctx, cancel := withBudget(ctx, c)
	defer cancel()
	var env *envelope
	var err error
	if typed != nil && req.Params.RequestState == "" && len(req.Params.InputResponses) == 0 {
		env, err = s.runToolArgs(ctx, t, c, typed, typed)
	} else {
		var raw json.RawMessage
		raw, env, _, err = s.applyChoice(t, req)
		if err == nil && env == nil {
			env, err = s.runTool(ctx, t, c, raw, req.Params.Arguments)
		}
		if err == nil && raw != nil {
			if ask := s.askWhich(t, env, req, raw); ask != nil {
				return ask
			}
		}
	}
	if err != nil {
		var ce *callError
		if !errors.As(err, &ce) {
			ce = &callError{Code: codeInternal, Message: "The server could not answer this request."}
			if errors.Is(err, context.DeadlineExceeded) {
				ce = &callError{Code: codeDeadlineExceeded, Message: "This took too long. Ask for a shorter time range or a smaller area."}
			}
			slog.Error("mcp: tool failed", "component", "mcp", "tool", t.name, "error", err)
		}
		if ce.Code == codeNotFound {
			env = &envelope{Status: "not_found", Summary: ce.Message, Reason: ce.Reason}
		} else {
			env = &envelope{Status: "error", Error: ce}
		}
	}
	if env == nil {
		env = &envelope{Status: "error", Error: &callError{Code: codeInternal, Message: "The server returned no tool result."}}
	}
	return toResult(env)
}

func (s *service) runTool(ctx context.Context, t *tool, c caller, raw json.RawMessage, original ...json.RawMessage) (*envelope, error) {
	a, err := t.parse(raw)
	if err != nil {
		return nil, err
	}
	filterArgs := a
	if len(original) > 0 && !bytes.Equal(raw, original[0]) {
		filterArgs, err = t.parse(original[0])
		if err != nil {
			return nil, err
		}
	}
	return s.runToolArgs(ctx, t, c, a, filterArgs)
}

func (s *service) runToolArgs(ctx context.Context, t *tool, c caller, a, filterArgs args) (*envelope, error) {
	if _, err := projectionFields(a); err != nil {
		return nil, err
	}
	continuation, err := prepareContinuation(t, a, time.Now(), filterArgs)
	if err != nil {
		return nil, err
	}
	leave, ok := s.gate.enter(c.client)
	if !ok {
		return nil, &callError{Code: codeExhausted, Message: "Too many requests are running. Retry in a moment.", RetryAfter: 2}
	}
	defer leave()
	if budgetFrom(ctx) == nil {
		var cancel context.CancelFunc
		ctx, cancel = withBudget(ctx, c)
		defer cancel()
	}
	ctx = context.WithValue(ctx, continuationKey{}, &continuation)
	env, err := t.run(ctx, s, a)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, &callError{Code: codeDeadlineExceeded, Message: "This took too long. Ask for a shorter time range or a smaller area."}
		}
		return nil, err
	}
	if env == nil {
		return nil, &callError{Code: codeInternal, Message: "The server returned no tool result."}
	}
	if env.Status == "" {
		env.Status = "ok"
	}
	if t.name != "beacon_call_operation" {
		env.Data = normalizeToolTimes("", env.Data)
		normalizeToolTimes("", env.Candidates)
		normalizeToolTimes("", env.Scope)
	}
	if env.Status == "ok" {
		if a.str("scope") != "" && a.str("cursor") == "" && !a.has("afterObservationId") && !a.has("afterId") {
			s.suggestScope(ctx, env, a.str("scope"))
		}
		if err := projectRows(env, a); err != nil {
			return nil, err
		}
	}
	if err := continuation.finish(env); err != nil {
		return nil, err
	}
	return env, nil
}

// registerTools adds every tool in a fixed order, so the list is the same for every client.
func (s *service) registerTools() error {
	for _, t := range allTools() {
		if err := s.register(t); err != nil {
			return err
		}
	}
	return nil
}

func allTools() []*tool {
	var all []*tool
	for _, group := range [][]*tool{networkTools(), entityTools(), trafficTools(), moreTools(), apiTools()} {
		for _, t := range group {
			if t.typed != nil {
				all = append(all, t)
				continue
			}
			// Add optional arguments once, without mutating a slice during iteration.
			interactive := false
			for _, a := range t.args {
				switch a.name {
				case "node", "observer", "nodeA", "nodeB", "observerA", "observerB":
					interactive = true
				}
			}
			if interactive {
				t.args = append(t.args, arg{name: "onAmbiguous", kind: "string", enum: []string{"return_candidates", "ask_user"}, desc: "Candidates or ask user."})
			}
			switch t.name {
			case "beacon_search_nodes", "beacon_search_observers":
				t.args = append(t.args, arg{name: "fields", kind: "string", desc: "Comma-separated fields; identity retained."})
			}
			switch t.name {
			case "beacon_search_nodes", "beacon_search_observers", "beacon_search_packets", "beacon_get_network_breakdown":
				t.args = append(t.args, arg{name: "summaryOnly", kind: "boolean", desc: "Omit rows, not a total count."})
			}
			all = append(all, t)
		}
	}
	return all
}
