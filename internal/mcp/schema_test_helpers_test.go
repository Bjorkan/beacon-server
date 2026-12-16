// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"encoding/json"
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Resolve the same schema the client receives once per tool registration.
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
