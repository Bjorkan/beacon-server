// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"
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

const maxCursorLen = 1280 // includes the MCP filter-binding prefix

// tool is one MCP tool: its arguments and the function that answers it.
type tool struct {
	name  string
	title string
	desc  string
	args  []arg
	run   func(ctx context.Context, s *service, a args) (*envelope, error)
	typed *typedRegistration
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

// Explicit projection may request fields normally omitted in concise mode.
// Projection itself removes unrequested fields before the response is sent.
func (a args) detailed() bool { return a.str("detail") == "detailed" || a.str("fields") != "" }

func (a args) limit() int { return a.integer("limit", defaultLimit) }

// Arguments shared by many tools.
var (
	argDetail = arg{name: "detail", kind: "string", enum: []string{"concise", "detailed"},
		desc: "Concise or detailed."}
	argLimit    = arg{name: "limit", kind: "integer", min: 1, max: maxLimit, desc: "Rows, 1-50."}
	argCursor   = arg{name: "cursor", kind: "string", desc: "page.nextCursor; same filters."}
	argIATA     = arg{name: "iata", kind: "string", desc: "Comma-separated IATAs."}
	argRegion   = arg{name: "region", kind: "string", desc: "Region slug."}
	argSince    = arg{name: "since", kind: "string", desc: "Start time or age."}
	argUntil    = arg{name: "until", kind: "string", desc: "End time or age."}
	argNode     = arg{name: "node", kind: "string", required: true, desc: "Node UUID/name/key."}
	argObserver = arg{name: "observer", kind: "string", required: true, desc: "Observer UUID/name."}
)

// regionId is left out: the slug does the same job and every argument costs each client tokens.
var areaArgs = []arg{argIATA, argRegion}

func with(base []arg, more ...arg) []arg {
	return append(append([]arg{}, base...), more...)
}

func (t *tool) hasArg(name string) bool {
	if t.typed != nil {
		properties, _ := t.typed.schema["properties"].(map[string]any)
		_, ok := properties[name]
		return ok
	}
	for _, spec := range t.args {
		if spec.name == name {
			return true
		}
	}
	return false
}

func (t *tool) inputSchema() map[string]any {
	if t.typed != nil {
		return t.typed.schema
	}
	props := map[string]any{}
	required := []string{}
	for _, a := range t.args {
		p := map[string]any{"type": a.kind, "description": a.desc}
		// Only public routing dimensions are eligible for HTTP headers. Never
		// expose entity names, messages, cursors or free-form parameters here.
		if a.kind == "string" {
			if len(a.enum) == 0 {
				p["maxLength"] = a.maxLen()
			}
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
			p["maxProperties"] = 40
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
// Decode without rounding JSON integers through float64 before validation.
func decodeArguments(raw []byte, out *map[string]any) error {
	if !json.Valid(raw) {
		return errors.New("invalid JSON")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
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
var decimalInteger = regexp.MustCompile(`^[+-]?[0-9]+(\.[0-9]+)?([eE][+-]?[0-9]{1,3})?$`)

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

// parse normalizes original wire arguments after SDK schema validation. Its
// callers are the registered tool handler and its trusted choice-retry path.
// Preserve exact integers and distinguish omission from false/zero.
func (t *tool) parse(raw json.RawMessage) (args, error) {
	in := map[string]any{}
	if len(raw) > 0 && string(raw) != "null" {
		if err := decodeArguments(raw, &in); err != nil {
			return nil, errInvalid("Arguments must be a JSON object.")
		}
	}
	out := args{}
	for _, spec := range t.args {
		v, exists := in[spec.name]
		if exists {
			switch x := v.(type) {
			case json.Number:
				n, ok := exactInteger(x)
				if !ok || int64(int(n)) != n {
					return nil, errInvalid("%s must be a whole number within the safe integer range.", spec.name)
				}
				out[spec.name] = int(n)
			case string:
				if text := strings.TrimSpace(x); text != "" {
					out[spec.name] = text
				}
			case bool, map[string]any:
				out[spec.name] = x
			default:
				return nil, errInvalid("%s has an unsupported value.", spec.name)
			}
		}
		if spec.required && !out.has(spec.name) {
			return nil, errInvalid("%s needs %q.", t.name, spec.name)
		}
	}
	return out, nil
}

func contains(list []string, s string) bool { return slices.Contains(list, s) }
