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

// Resolve an advertised schema for catalogue contract tests.
func resolveSchema(schema map[string]any) (*jsonschema.Resolved, error) {
	body, err := json.Marshal(schema)
	if err != nil {
		return nil, err
	}
	var parsed jsonschema.Schema
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	return parsed.Resolve(nil)
}

func validateStructuredResult(validator *jsonschema.Resolved, result *sdk.CallToolResult) error {
	if validator == nil || result == nil {
		return fmt.Errorf("missing result or schema")
	}
	body, ok := result.StructuredContent.(json.RawMessage)
	if !ok {
		return fmt.Errorf("missing structured JSON result")
	}
	var value any
	if err := json.Unmarshal(body, &value); err != nil {
		return err
	}
	return validator.Validate(&value)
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
