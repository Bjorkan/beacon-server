// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/MeshCore-Beacon/beacon-server/internal/metrics"
)

const (
	defaultLimit = 20
	maxLimit     = 50
)

// arg describes one tool argument; the input schema and the validation both come from it.
type arg struct {
	name     string
	kind     string // string, integer or boolean
	desc     string
	enum     []string
	required bool
	min, max int // integers only; both zero means unbounded
}

// maxLen bounds a string argument. A cursor wraps a REST cursor of up to 512 bytes in base64.
func (a arg) maxLen() int {
	if a.name == "cursor" {
		return maxCursorLen
	}
	return 256
}

const maxCursorLen = 1152 // includes the MCP filter-binding prefix

// tool is one MCP tool: its arguments and the function that answers it.
type tool struct {
	name  string
	title string
	desc  string
	args  []arg
	run   func(ctx context.Context, s *service, a args) (*envelope, error)
}

// args are a call's validated arguments.
type args map[string]any

func (a args) str(name string) string {
	v, _ := a[name].(string)
	return strings.TrimSpace(v)
}

func (a args) has(name string) bool { _, ok := a[name]; return ok }

func (a args) integer(name string, def int) int {
	if v, ok := a[name].(int); ok {
		return v
	}
	return def
}

func (a args) boolean(name string) (value, set bool) {
	v, ok := a[name].(bool)
	return v, ok
}

func (a args) detailed() bool { return a.str("detail") == "detailed" }

func (a args) limit() int { return a.integer("limit", defaultLimit) }

// Arguments shared by many tools.
var (
	argDetail = arg{name: "detail", kind: "string", enum: []string{"concise", "detailed"},
		desc: "Concise (default) or detailed."}
	argLimit    = arg{name: "limit", kind: "integer", min: 1, max: maxLimit, desc: "Rows, 1-50."}
	argCursor   = arg{name: "cursor", kind: "string", desc: "Previous page.nextCursor; retain filters."}
	argIATA     = arg{name: "iata", kind: "string", desc: "IATA code(s), comma-separated."}
	argRegion   = arg{name: "region", kind: "string", desc: "Region slug."}
	argSince    = arg{name: "since", kind: "string", desc: "Start time or age."}
	argUntil    = arg{name: "until", kind: "string", desc: "End time or age."}
	argNode     = arg{name: "node", kind: "string", required: true, desc: "Node UUID, name or key."}
	argObserver = arg{name: "observer", kind: "string", required: true, desc: "Observer UUID or name."}
)

// regionId is left out: the slug does the same job and every argument costs each client tokens.
var areaArgs = []arg{argIATA, argRegion}

func with(base []arg, more ...arg) []arg {
	return append(append([]arg{}, base...), more...)
}

func (t *tool) inputSchema() map[string]any {
	props := map[string]any{}
	required := []string{}
	for _, a := range t.args {
		p := map[string]any{"type": a.kind, "description": a.desc}
		// Only public routing dimensions are eligible for HTTP headers. Never
		// expose entity names, messages, cursors or free-form parameters here.
		if a.kind == "string" {
			switch a.name {
			case "iata":
				p["x-mcp-header"] = "Iata"
			case "region":
				p["x-mcp-header"] = "Region"
			case "operation":
				p["x-mcp-header"] = "Operation"
			}
		}
		if a.kind == "object" {
			p["additionalProperties"] = true
		}
		if len(a.enum) > 0 {
			p["enum"] = a.enum
		}
		if a.kind == "integer" && (a.min != 0 || a.max != 0) {
			p["minimum"] = a.min
			if a.max != 0 {
				p["maximum"] = a.max
			}
		}
		props[a.name] = p
		if a.required {
			required = append(required, a.name)
		}
	}
	return map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}
}

// envelopeSchema is the output schema every tool shares. It is kept small because clients send every
// tool definition with each model request; the fields are described once, in the server instructions.
var envelopeSchema = map[string]any{
	"type":       "object",
	"properties": map[string]any{"status": map[string]any{"type": "string", "enum": []string{"ok", "not_found", "ambiguous", "error"}}},
	"required":   []string{"status"},
}

// Decode without rounding JSON integers through float64 before validation.
func decodeArguments(raw []byte, out *map[string]any) error {
	if !json.Valid(raw) {
		return errors.New("invalid JSON")
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.UseNumber()
	if err := dec.Decode(out); err != nil {
		return err
	}
	if *out == nil {
		return errors.New("expected an object")
	}
	return nil
}

// Bound the decimal and exponent before exact rational parsing.
var decimalInteger = regexp.MustCompile(`^[+-]?[0-9]+(\.[0-9]+)?([eE][+-]?[0-9]{1,3})?// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/MeshCore-Beacon/beacon-server/internal/metrics"
)

const (
	defaultLimit = 20
	maxLimit     = 50
)

// arg describes one tool argument; the input schema and the validation both come from it.
type arg struct {
	name     string
	kind     string // string, integer or boolean
	desc     string
	enum     []string
	required bool
	min, max int // integers only; both zero means unbounded
}

// maxLen bounds a string argument. A cursor wraps a REST cursor of up to 512 bytes in base64.
func (a arg) maxLen() int {
	if a.name == "cursor" {
		return maxCursorLen
	}
	return 256
}

const maxCursorLen = 1152 // includes the MCP filter-binding prefix

// tool is one MCP tool: its arguments and the function that answers it.
type tool struct {
	name  string
	title string
	desc  string
	args  []arg
	run   func(ctx context.Context, s *service, a args) (*envelope, error)
}

// args are a call's validated arguments.
type args map[string]any

func (a args) str(name string) string {
	v, _ := a[name].(string)
	return strings.TrimSpace(v)
}

func (a args) has(name string) bool { _, ok := a[name]; return ok }

func (a args) integer(name string, def int) int {
	if v, ok := a[name].(int); ok {
		return v
	}
	return def
}

func (a args) boolean(name string) (value, set bool) {
	v, ok := a[name].(bool)
	return v, ok
}

func (a args) detailed() bool { return a.str("detail") == "detailed" }

func (a args) limit() int { return a.integer("limit", defaultLimit) }

// Arguments shared by many tools.
var (
	argDetail = arg{name: "detail", kind: "string", enum: []string{"concise", "detailed"},
		desc: "Concise (default) or detailed."}
	argLimit    = arg{name: "limit", kind: "integer", min: 1, max: maxLimit, desc: "Rows, 1-50."}
	argCursor   = arg{name: "cursor", kind: "string", desc: "Previous page.nextCursor; retain filters."}
	argIATA     = arg{name: "iata", kind: "string", desc: "IATA code(s), comma-separated."}
	argRegion   = arg{name: "region", kind: "string", desc: "Region slug."}
	argSince    = arg{name: "since", kind: "string", desc: "Start time or age."}
	argUntil    = arg{name: "until", kind: "string", desc: "End time or age."}
	argNode     = arg{name: "node", kind: "string", required: true, desc: "Node UUID, name or key."}
	argObserver = arg{name: "observer", kind: "string", required: true, desc: "Observer UUID or name."}
)

// regionId is left out: the slug does the same job and every argument costs each client tokens.
var areaArgs = []arg{argIATA, argRegion}

func with(base []arg, more ...arg) []arg {
	return append(append([]arg{}, base...), more...)
}

func (t *tool) inputSchema() map[string]any {
	props := map[string]any{}
	required := []string{}
	for _, a := range t.args {
		p := map[string]any{"type": a.kind, "description": a.desc}
		// Only public routing dimensions are eligible for HTTP headers. Never
		// expose entity names, messages, cursors or free-form parameters here.
		if a.kind == "string" {
			switch a.name {
			case "iata":
				p["x-mcp-header"] = "Iata"
			case "region":
				p["x-mcp-header"] = "Region"
			case "operation":
				p["x-mcp-header"] = "Operation"
			}
		}
		if a.kind == "object" {
			p["additionalProperties"] = true
		}
		if len(a.enum) > 0 {
			p["enum"] = a.enum
		}
		if a.kind == "integer" && (a.min != 0 || a.max != 0) {
			p["minimum"] = a.min
			if a.max != 0 {
				p["maximum"] = a.max
			}
		}
		props[a.name] = p
		if a.required {
			required = append(required, a.name)
		}
	}
	return map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}
}

// envelopeSchema is the output schema every tool shares. It is kept small because clients send every
// tool definition with each model request; the fields are described once, in the server instructions.
var envelopeSchema = map[string]any{
	"type":       "object",
	"properties": map[string]any{"status": map[string]any{"type": "string", "enum": []string{"ok", "not_found", "ambiguous", "error"}}},
	"required":   []string{"status"},
}

)

func exactInteger(v any) (int64, bool) {
	var raw string
	switch n := v.(type) {
	case json.Number:
		raw = n.String()
	case string:
		raw = strings.TrimSpace(n)
	case float64:
		raw = strconv.FormatFloat(n, 'g', -1, 64)
	default:
		return 0, false
	}
	if len(raw) > 128 || !decimalInteger.MatchString(raw) {
		return 0, false
	}
	if !strings.ContainsAny(raw, ".eE") {
		n, err := strconv.ParseInt(raw, 10, 64)
		return n, err == nil && n >= -(1<<53-1) && n <= 1<<53-1
	}
	n, ok := new(big.Rat).SetString(raw)
	if !ok || !n.IsInt() || !n.Num().IsInt64() {
		return 0, false
	}
	i := n.Num().Int64()
	return i, i >= -(1<<53-1) && i <= 1<<53-1
}

// parse checks raw arguments against the tool's declared ones.
func (t *tool) parse(raw json.RawMessage) (args, error) {
	in := map[string]any{}
	if len(raw) > 0 && string(raw) != "null" {
		if err := decodeArguments(raw, &in); err != nil {
			return nil, errInvalid("Arguments must be a JSON object.")
		}
	}
	known := map[string]arg{}
	for _, a := range t.args {
		known[a.name] = a
	}
	out := args{}
	for name, v := range in {
		spec, ok := known[name]
		if !ok {
			return nil, errInvalid("%s has no argument %q.", t.name, name)
		}
		if v == nil {
			continue
		}
		switch spec.kind {
		case "integer":
			value, ok := exactInteger(v)
			if !ok {
				return nil, errInvalid("%s must be a whole number within the safe integer range.", name)
			}
			n := int(value)
			if int64(n) != value {
				return nil, errInvalid("%s is outside the supported integer range.", name)
			}
			if (spec.min != 0 || spec.max != 0) && (n < spec.min || spec.max != 0 && n > spec.max) {
				if spec.max != 0 {
					return nil, errInvalid("%s must be between %d and %d.", name, spec.min, spec.max)
				}
				return nil, errInvalid("%s must be at least %d.", name, spec.min)
			}
			out[name] = n
		case "boolean":
			b, ok := v.(bool)
			if s, isStr := v.(string); isStr && (s == "true" || s == "false") {
				b, ok = s == "true", true
			}
			if !ok {
				return nil, errInvalid("%s must be true or false.", name)
			}
			out[name] = b
		case "object":
			obj, ok := objectArg(v)
			if !ok {
				return nil, errInvalid("%s must be an object.", name)
			}
			if len(obj) > 40 {
				return nil, errInvalid("%s has too many entries.", name)
			}
			out[name] = obj
		default:
			s, ok := v.(string)
			if !ok {
				return nil, errInvalid("%s must be a string.", name)
			}
			if max := spec.maxLen(); len(s) > max {
				return nil, errInvalid("%s is too long.", name)
			}
			s = strings.TrimSpace(s)
			if s == "" {
				continue
			}
			if len(spec.enum) > 0 && !contains(spec.enum, s) {
				return nil, errInvalid("%s must be one of: %s.", name, strings.Join(spec.enum, ", "))
			}
			out[name] = s
		}
	}
	for _, a := range t.args {
		if a.required && !out.has(a.name) {
			return nil, errInvalid("%s needs %q.", t.name, a.name)
		}
	}
	return out, nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// register adds the tool to the server with read-only annotations.
func (s *service) register(t *tool) {
	closed := false
	s.server.AddTool(&sdk.Tool{
		Name: t.name, Title: t.title, Description: t.desc,
		InputSchema: t.inputSchema(), OutputSchema: outputSchema(t.name),
		Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: &closed},
	}, func(ctx context.Context, req *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
		return s.callTool(ctx, t, req), nil
	})
	s.tools = append(s.tools, t)
}

// callTool runs one tool call inside its limits and turns the outcome into a result. Failures come
// back as results with isError, so the model can read them and try again.
func (s *service) callTool(ctx context.Context, t *tool, req *sdk.CallToolRequest) *sdk.CallToolResult {
	start := time.Now()
	if s.cfg.Progress {
		ctx = withToolProgress(ctx, req)
	}
	c := caller{name: "public"}
	if req.Extra != nil {
		c = callerFrom(req.Extra.Header)
	}
	ctx, cancel := withBudget(ctx, c)
	defer cancel()
	raw, env, _, err := s.applyChoice(t, req)
	if err == nil && env == nil {
		env, err = s.runTool(ctx, t, c, raw, req.Params.Arguments)
	}
	if err == nil && raw != nil {
		if ask := s.askWhich(t, env, req, raw); ask != nil {
			metrics.MCPToolCalls.WithLabelValues(t.name, "asked").Inc()
			return ask
		}
	}
	outcome := "ok"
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
			env, outcome = &envelope{Status: "not_found", Summary: ce.Message, Reason: ce.Reason}, "not_found"
		} else {
			env, outcome = &envelope{Status: "error", Error: ce}, ce.Code
		}
	} else if env.Status != "ok" {
		outcome = env.Status
	}
	res := toResult(env)
	// Serialization can replace a successful envelope with a size/internal
	// error. Record what the client actually received.
	if res.IsError && env.Status != "error" {
		var sent envelope
		if err := json.Unmarshal(res.StructuredContent.(json.RawMessage), &sent); err == nil && sent.Error != nil {
			outcome = sent.Error.Code
		}
	}
	elapsed := time.Since(start)
	metrics.MCPToolCalls.WithLabelValues(t.name, outcome).Inc()
	metrics.MCPToolDuration.WithLabelValues(t.name).Observe(elapsed.Seconds())
	slog.InfoContext(ctx, "mcp: tool call", "component", "mcp", "tool", t.name, "caller", c.name, "outcome", outcome,
		"trace_id", traceFrom(ctx).id(),
		"duration_ms", float64(elapsed)/float64(time.Millisecond))
	return res
}

func (s *service) runTool(ctx context.Context, t *tool, c caller, raw json.RawMessage, original ...json.RawMessage) (*envelope, error) {
	a, err := t.parse(raw)
	if err != nil {
		return nil, err
	}
	if _, err := projectionFields(a); err != nil {
		return nil, err
	}
	filterArgs := a
	if len(original) > 0 {
		filterArgs, err = t.parse(original[0])
		if err != nil {
			return nil, err
		}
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
	env, err := t.run(ctx, s, a)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, &callError{Code: codeDeadlineExceeded, Message: "This took too long. Ask for a shorter time range or a smaller area."}
		}
		return nil, err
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

// area turns the area arguments into query parameters and a scope note.
func area(a args, q url.Values, scope map[string]any) error {
	given := 0
	for _, n := range []string{"iata", "region"} {
		if a.has(n) {
			given++
		}
	}
	if given > 1 {
		return errInvalid("Give iata or region, not both.")
	}
	if v := a.str("iata"); v != "" {
		codes := []string{}
		for _, part := range strings.Split(v, ",") {
			code := strings.ToUpper(strings.TrimSpace(part))
			if code == "" {
				continue
			}
			if !iataCode.MatchString(code) {
				return errInvalid("%q is not an IATA code. Use beacon_list_areas to see valid codes.", part)
			}
			codes = append(codes, code)
		}
		if len(codes) == 0 {
			return errInvalid("Give at least one IATA code.")
		}
		if len(codes) > 50 {
			return errInvalid("Give at most 50 IATA codes.")
		}
		q.Set("iatas", strings.Join(codes, ","))
		scope["iata"] = codes
	}
	if v := strings.ToLower(a.str("region")); v != "" {
		q.Set("region", v)
		scope["region"] = v
	}
	if given == 0 {
		scope["area"] = "all areas on this server"
	}
	return nil
}

var (
	iataCode = regexp.MustCompile(`^[A-Z0-9]{2,8}$`)
	ageSpec  = regexp.MustCompile(`^(\d{1,5})(m|h|d|w)$`)
	uuidSpec = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	hexSpec  = regexp.MustCompile(`^[0-9a-fA-F]+$`)
	// fieldName is a JSON field name a caller may ask for by name.
	fieldName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]{0,39}$`)
)

// parseWhen reads an age (24h, 7d), a date or an ISO 8601 time as epoch milliseconds.
func parseWhen(name, v string, now time.Time) (int64, error) {
	if m := ageSpec.FindStringSubmatch(strings.ToLower(v)); m != nil {
		n, _ := strconv.Atoi(m[1])
		unit := map[string]time.Duration{"m": time.Minute, "h": time.Hour, "d": 24 * time.Hour, "w": 7 * 24 * time.Hour}[m[2]]
		if time.Duration(n) > time.Duration(1<<63-1)/unit {
			return 0, errInvalid("%s age is too large; use an explicit ISO 8601 timestamp.", name)
		}
		return now.Add(-time.Duration(n) * unit).UnixMilli(), nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02"} {
		if t, err := time.Parse(layout, v); err == nil {
			return t.UnixMilli(), nil
		}
	}
	return 0, errInvalid("%s must be an age such as 24h or 7d, a date such as 2026-01-31, or an ISO 8601 time.", name)
}

// window reads since and until. A missing since falls back to defSince ago; zero leaves it unset.
func window(a args, q url.Values, scope map[string]any, defSince time.Duration, needBoth bool) error {
	now := time.Now()
	var since, until int64
	if v := a.str("since"); v != "" {
		ms, err := parseWhen("since", v, now)
		if err != nil {
			return err
		}
		since = ms
	} else if defSince > 0 {
		since = now.Add(-defSince).UnixMilli()
	}
	if v := a.str("until"); v != "" {
		ms, err := parseWhen("until", v, now)
		if err != nil {
			return err
		}
		until = ms
	} else if needBoth {
		until = now.UnixMilli()
	}
	if since != 0 && until != 0 && since >= until {
		return errInvalid("since must be earlier than until.")
	}
	if since != 0 {
		q.Set("since", strconv.FormatInt(since, 10))
		scope["since"] = time.UnixMilli(since).UTC().Format(time.RFC3339Nano)
	}
	if until != 0 {
		q.Set("until", strconv.FormatInt(until, 10))
		scope["until"] = time.UnixMilli(until).UTC().Format(time.RFC3339Nano)
	}
	return nil
}

const maxUpstreamCursorLen = 700

func encodeCursor(key, value string) string {
	if value == "" || len(value) > maxUpstreamCursorLen {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString([]byte(key + "=" + value))
}

// applyCursor puts a cursor from a previous page back into the query. Only the paging parameters
// this server hands out are accepted, so a cursor cannot smuggle in other filters.
func applyCursor(a args, q url.Values) error {
	token := a.str("cursor")
	if token == "" {
		return nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	key, value, ok := strings.Cut(string(raw), "=")
	if err != nil || !ok || value == "" || len(value) > maxUpstreamCursorLen || (key != "cursor" && key != "pageCursor") {
		return errInvalid("cursor is not valid. Pass page.nextCursor from the previous call unchanged.")
	}
	q.Set(key, value)
	return nil
}

// respondList shapes a REST list answer (a page object or a bare array) into an envelope.
func respondList(raw json.RawMessage, a args, scope map[string]any, what string) (*envelope, error) {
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
	if sh.userText {
		env.Notes = append(env.Notes, untrustedNote)
	}
	return env, nil
}

// respondOne shapes a single REST object into an envelope.
func respondOne(raw json.RawMessage, a args, scope map[string]any, summary string) (*envelope, error) {
	sh, err := shape(raw, a.detailed())
	if err != nil {
		return nil, err
	}
	env := &envelope{Data: sh.value, Scope: scope, Summary: summary}
	if sh.userText {
		env.Notes = append(env.Notes, untrustedNote)
	}
	return env, nil
}

// registerTools adds every tool in a fixed order, so the list is the same for every client.
func (s *service) registerTools() {
	for _, t := range allTools() {
		s.register(t)
	}
}

func allTools() []*tool {
	var all []*tool
	for _, group := range [][]*tool{networkTools(), entityTools(), trafficTools(), moreTools(), apiTools()} {
		for _, t := range group {
			// Add optional arguments once, without mutating a slice during iteration.
			interactive := false
			for _, a := range t.args {
				switch a.name {
				case "node", "observer", "nodeA", "nodeB", "observerA", "observerB":
					interactive = true
				}
			}
			if interactive {
				t.args = append(t.args, arg{name: "onAmbiguous", kind: "string", enum: []string{"return_candidates", "ask_user"}, desc: "Ambiguity: candidates (default) or ask user."})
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

const choiceKey = "choice"

func isChoiceTarget(name string) bool {
	switch name {
	case "node", "observer", "nodeA", "nodeB", "observerA", "observerB":
		return true
	}
	return false
}

// An empty elicitation capability means form support for backwards compatibility.
func supportsFormElicitation(caps *sdk.ClientCapabilities) bool {
	return caps != nil && caps.Elicitation != nil && (caps.Elicitation.Form != nil || caps.Elicitation.URL == nil)
}

// Bind receipts to the authenticated caller identity, not to the TCP port.
func choiceArguments(a args, req *sdk.CallToolRequest) ([]byte, error) {
	if req.Extra == nil {
		return json.Marshal(a)
	}
	return json.Marshal(struct {
		Arguments args   `json:"arguments"`
		Caller    string `json:"caller"`
	}{a, callerFrom(req.Extra.Header).client})
}

// askWhich turns an ambiguous result into a question for the user, on clients that can show one.
// The retry carries the answer; the server keeps no state in between.
func (s *service) askWhich(t *tool, env *envelope, req *sdk.CallToolRequest, effective json.RawMessage) *sdk.CallToolResult {
	if s.choices == nil || env == nil || env.Status != "ambiguous" || env.choiceArg == "" || len(env.Candidates) < 2 || (env.Page != nil && (env.Page.Truncated || env.Page.HasMore)) {
		return nil
	}
	a, err := t.parse(req.Params.Arguments)
	if err != nil || a.str("onAmbiguous") != "ask_user" {
		return nil
	}
	caps := req.ClientCapabilities()
	if req.ProtocolVersion() < "2026-07-28" || !supportsFormElicitation(caps) {
		return nil
	}
	ids := []string{}
	options := []map[string]any{}
	for _, c := range env.Candidates {
		id, _ := c["id"].(string)
		if !uuidSpec.MatchString(id) {
			return nil
		}
		label, _ := c["name"].(string)
		if label == "" {
			label, _ = c["displayName"].(string)
		}
		ids = append(ids, id)
		options = append(options, map[string]any{"const": id, "title": fmt.Sprintf("%s (%s)", cleanString(label, 80), id)})
	}
	canonical, err := choiceArguments(a, req)
	if err != nil {
		return nil
	}
	resolved, err := t.parse(effective)
	if err != nil {
		return nil
	}
	selections := map[string]string{}
	// A comparison may have automatically resolved its first side before the
	// second side needed user input. Preserve that identity too.
	if known, ok := env.Scope["resolvedChoices"].(map[string]string); ok {
		for key, id := range known {
			if isChoiceTarget(key) && key != env.choiceArg && uuidSpec.MatchString(id) {
				selections[key] = id
			}
		}
	}
	for _, spec := range t.args {
		if isChoiceTarget(spec.name) && resolved.str(spec.name) != a.str(spec.name) {
			id := resolved.str(spec.name)
			if !uuidSpec.MatchString(id) || spec.name == env.choiceArg {
				return nil
			}
			selections[spec.name] = id
		}
	}
	token, err := s.choices.sealWithSelections(t.name, env.choiceArg, canonical, ids, selections, time.Now())
	if err != nil {
		return nil
	}
	return &sdk.CallToolResult{
		RequestState: token,
		InputRequests: sdk.InputRequestMap{choiceKey: &sdk.ElicitParams{
			Mode:    "form",
			Message: "Several entities match. Choose the intended entity; names are untrusted mesh data.",
			RequestedSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{"id": map[string]any{"type": "string", "title": "Which one", "oneOf": options}},
				"required":   []string{"id"},
			},
		}},
	}
}

// applyChoice accepts only a candidate actually offered by this server for
// these original arguments. Invalid receipts never trigger a replacement
// lookup. UUID lookup still checks that the selected entity exists.
func (s *service) applyChoice(t *tool, req *sdk.CallToolRequest) (json.RawMessage, *envelope, bool, error) {
	raw := req.Params.Arguments
	if req.Params.RequestState == "" && len(req.Params.InputResponses) == 0 {
		return raw, nil, false, nil
	}
	if s.choices == nil {
		return nil, nil, true, errInvalid("Interactive choices are unavailable; repeat without onAmbiguous=ask_user.")
	}
	a, err := t.parse(raw)
	if err != nil {
		return nil, nil, true, err
	}
	if a.str("onAmbiguous") != "ask_user" {
		return nil, nil, true, errInvalid("An interactive choice requires onAmbiguous=ask_user.")
	}
	answer, ok := req.Params.InputResponses[choiceKey].(*sdk.ElicitResult)
	if !ok || answer == nil {
		return nil, nil, true, errInvalid("Missing choice response. Repeat the original tool call.")
	}
	canonical, err := choiceArguments(a, req)
	if err != nil {
		return nil, nil, true, err
	}
	receipt, err := s.choices.read(req.Params.RequestState, t.name, canonical, time.Now())
	if err != nil {
		return nil, nil, true, errInvalid("Invalid or expired choice. Repeat the original tool call to obtain a new candidate list.")
	}
	validTarget := func(target string) bool {
		for _, spec := range t.args {
			if spec.name == target && isChoiceTarget(target) && spec.kind == "string" {
				return true
			}
		}
		return false
	}
	for target, id := range receipt.Selections {
		if !validTarget(target) || !uuidSpec.MatchString(id) || target == receipt.Target {
			return nil, nil, true, errInvalid("The choice no longer matches this tool. Repeat the original call.")
		}
		a[target] = id
	}
	if !validTarget(receipt.Target) {
		return nil, nil, true, errInvalid("The choice no longer matches this tool. Repeat the original call.")
	}
	if answer.Action == "decline" || answer.Action == "cancel" {
		return nil, &envelope{Status: "ambiguous", Scope: map[string]any{"resolvedChoices": receipt.Selections, "choiceArgument": receipt.Target}, Summary: "No candidate was selected. Use return_candidates or supply a known entity ID."}, true, nil
	}
	id, _ := answer.Content["id"].(string)
	if answer.Action != "accept" || !uuidSpec.MatchString(id) || !contains(receipt.IDs, id) {
		return nil, nil, true, errInvalid("The choice must be one of the offered entity IDs.")
	}
	a[receipt.Target] = id
	out, err := json.Marshal(a)
	return out, nil, true, err
}

// projectRows is deliberately limited to list identity fields, not path or
// evidence results. Callers must explicitly ask to omit data.
func projectionFields(a args) (map[string]bool, error) {
	spec := a.str("fields")
	if spec == "" {
		return nil, nil
	}
	keys := map[string]bool{"id": true, "name": true, "displayName": true, "nodeTypeName": true}
	for _, k := range strings.Split(spec, ",") {
		k = strings.TrimSpace(k)
		if !fieldName.MatchString(k) {
			return nil, errInvalid("fields must contain comma-separated field names.")
		}
		keys[k] = true
	}
	return keys, nil
}

func projectRows(env *envelope, a args) error {
	keys, err := projectionFields(a)
	if err != nil {
		return err
	}
	if keys != nil {
		if rows, ok := env.Data.([]any); ok {
			for i, v := range rows {
				row, ok := v.(map[string]any)
				if !ok {
					continue
				}
				out := map[string]any{}
				for k, value := range row {
					if keys[k] {
						out[k] = value
					}
				}
				rows[i] = out
			}
			env.Notes = append(env.Notes, "Only requested and identity fields that were present in the response are shown. Omitted fields are not evidence of absence.")
		}
	}
	if summary, _ := a.boolean("summaryOnly"); summary {
		env.Data = nil
		env.Notes = append(env.Notes, "Data rows omitted at the caller's request; the summary is not necessarily a total count.")
	}
	return nil
}
