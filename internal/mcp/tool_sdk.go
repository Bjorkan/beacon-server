// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/MeshCore-Beacon/beacon-server/internal/metrics"
)

// typedRegistration carries the schema inferred from a Go struct and the
// generic registration closure. It lets tools migrate without rewriting
// the remaining Beacon domain handlers or introducing a second registry.
type typedRegistration struct {
	schema   map[string]any
	err      error
	register func(*service, *tool, *sdk.Tool)
}

func typedTool[In any](t *tool, convert func(In) args, constraints ...arg) *tool {
	schema, err := jsonschema.For[In](nil)
	reg := &typedRegistration{err: err}
	t.typed = reg
	if err != nil {
		return t
	}
	// The SDK's inference supports types, required fields and descriptions.
	// Retain the existing public string bounds and routing annotations.
	for name, property := range schema.Properties {
		// Optional pointers track presence; the public schema still rejects null.
		if len(property.Types) == 2 && property.Types[0] == "null" {
			property.Type, property.Types = property.Types[1], nil
		}
		if property.Type != "string" {
			continue
		}
		if name == "detail" {
			property.Enum = []any{"concise", "detailed"}
		} else {
			max := (arg{name: name}).maxLen()
			property.MaxLength = &max
		}
		switch name {
		case "iata":
			property.Extra = map[string]any{"x-mcp-header": "Iata"}
		case "region":
			property.Extra = map[string]any{"x-mcp-header": "Region"}
		case "operation":
			property.Extra = map[string]any{"x-mcp-header": "Operation"}
		}
	}
	for _, constraint := range constraints {
		property := schema.Properties[constraint.name]
		if property == nil {
			reg.err = errors.New("constraint references a missing input field: " + constraint.name)
			return t
		}
		if len(constraint.enum) != 0 {
			property.Enum = make([]any, len(constraint.enum))
			for i, value := range constraint.enum {
				property.Enum[i] = value
			}
			property.MaxLength = nil
		}
		if constraint.min != 0 || constraint.max != 0 {
			minimum := float64(constraint.min)
			property.Minimum = &minimum
			if constraint.max != 0 {
				maximum := float64(constraint.max)
				property.Maximum = &maximum
			}
		}
	}
	body, err := json.Marshal(schema)
	if err == nil {
		err = json.Unmarshal(body, &reg.schema)
	}
	reg.err = err
	reg.register = func(s *service, t *tool, definition *sdk.Tool) {
		registerSDK(s, t, definition, convert)
	}
	return t
}

func registerSDK[In any](s *service, t *tool, definition *sdk.Tool, convert func(In) args) {
	sdk.AddTool(s.server, definition, func(ctx context.Context, req *sdk.CallToolRequest, in In) (*sdk.CallToolResult, any, error) {
		var normalized args
		if convert != nil {
			normalized = convert(in)
			// Empty optional strings are absent, matching the existing tools.
			for key, value := range normalized {
				switch v := value.(type) {
				case string:
					if text := strings.TrimSpace(v); text == "" {
						delete(normalized, key)
					} else {
						normalized[key] = text
					}
				case *int:
					if v == nil {
						delete(normalized, key)
					} else {
						normalized[key] = *v
					}
				case *bool:
					if v == nil {
						delete(normalized, key)
					} else {
						normalized[key] = *v
					}
				}
			}
		}
		res := s.callTool(ctx, t, req, normalized)
		// The SDK handles input-required results and isError results without
		// validating a success output. Retain the explicit error envelope.
		if res.IsError || len(res.InputRequests) != 0 {
			return res, nil, nil
		}
		// Reuse the already bounded JSON rather than decoding numbers to
		// float64. SDK validates and serializes the final structured content.
		body := res.StructuredContent
		res.StructuredContent = nil
		if len(res.Content) == 1 {
			// SDK supplies the serialized text fallback automatically.
			res.Content = nil
		}
		return res, body, nil
	})
}

// toolCallMiddleware translates SDK validation failures to Beacon's existing
// public envelope and records the actual result after SDK validation.
func (s *service) toolCallMiddleware(ctx context.Context, method string, req sdk.Request, next sdk.MethodHandler) (sdk.Result, error) {
	start := time.Now()
	res, err := next(ctx, method, req)
	call, ok := req.(*sdk.CallToolRequest)
	if !ok || call.Params == nil {
		return res, err
	}
	if err != nil {
		var protocolErr *jsonrpc.Error
		if errors.As(err, &protocolErr) {
			return res, err
		}
		// SDK output validation errors can include arbitrary upstream values.
		// Do not return or log these values.
		slog.ErrorContext(ctx, "mcp: SDK tool result validation failed", "tool", call.Params.Name)
		res = toResult(&envelope{Status: "error", Error: &callError{Code: codeInternal, Message: "The server returned a result that did not match its advertised schema."}})
		err = nil
	}
	result, ok := res.(*sdk.CallToolResult)
	if !ok || result == nil {
		return res, err
	}
	if !result.IsError && len(result.InputRequests) == 0 {
		if body, ok := result.StructuredContent.(json.RawMessage); ok && len(body) > resultMaxBytes {
			result = toResult(&envelope{Status: "error", Error: &callError{Code: codeTooLarge, Message: "The result is too large to return. Lower the limit or narrow the filters."}})
		}
	}
	if result.IsError && result.StructuredContent == nil {
		// SDK rejects invalid arguments before calling the typed handler.
		// Do not echo arbitrary input values from its validation diagnostics.
		result = toResult(&envelope{Status: "error", Error: &callError{Code: codeInvalidArgument, Message: "Arguments do not match the advertised tool schema. Check the argument names, types and bounds."}})
	}
	outcome := "asked"
	if len(result.InputRequests) == 0 {
		outcome = codeInternal
		if body, ok := result.StructuredContent.(json.RawMessage); ok {
			var env struct {
				Status string     `json:"status"`
				Error  *callError `json:"error"`
			}
			if json.Unmarshal(body, &env) == nil {
				outcome = env.Status
				if env.Error != nil {
					outcome = env.Error.Code
				}
			}
		}
	}
	c := caller{name: "public"}
	if req.GetExtra() != nil {
		c = callerFrom(req.GetExtra().Header)
	}
	elapsed := time.Since(start)
	metrics.MCPToolCalls.WithLabelValues(call.Params.Name, outcome).Inc()
	metrics.MCPToolDuration.WithLabelValues(call.Params.Name).Observe(elapsed.Seconds())
	slog.InfoContext(ctx, "mcp: tool call", "component", "mcp", "tool", call.Params.Name, "caller", c.name, "outcome", outcome,
		"trace_id", traceFrom(ctx).id(), "duration_ms", float64(elapsed)/float64(time.Millisecond))
	return result, err
}
