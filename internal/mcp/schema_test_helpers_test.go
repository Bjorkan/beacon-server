// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// outputCheck is a tool's full private output contract, as checkOutput applies it.
type outputCheck struct {
	name   string
	schema *jsonschema.Resolved
}

func resolveOutput(name string) (*outputCheck, error) {
	resolved, err := resolveOutputSchema(name)
	if err != nil {
		return nil, err
	}
	return &outputCheck{name: name, schema: resolved}, nil
}

func validateStructuredResult(check *outputCheck, result *sdk.CallToolResult) error {
	if check == nil || result == nil {
		return fmt.Errorf("missing result or schema")
	}
	body, ok := result.StructuredContent.(json.RawMessage)
	if !ok {
		return fmt.Errorf("missing structured JSON result")
	}
	return checkOutput(check.name, check.schema, body)
}

func testTool(t *testing.T, name string) *tool {
	t.Helper()
	for _, candidate := range allTools() {
		if candidate.name == name {
			return candidate
		}
	}
	t.Fatalf("missing tool %s", name)
	return nil
}

func testWire(t *testing.T, input any) wireArgs {
	t.Helper()
	state, err := canonicalInput(input)
	if err != nil {
		t.Fatal(err)
	}
	return state
}
