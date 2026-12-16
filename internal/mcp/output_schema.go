// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"encoding/json"
	"fmt"
	"maps"

	"github.com/google/jsonschema-go/jsonschema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Keep the shared envelope and specialize only stable fields. Optional fields
// can be omitted by projection, compact output, or absent upstream values.
func outputSchema(name string) map[string]any {
	schema := maps.Clone(envelopeSchema)
	properties := maps.Clone(envelopeSchema["properties"].(map[string]any))
	schema["properties"] = properties
	str := func(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }
	integer := func(desc string) map[string]any { return map[string]any{"type": "integer", "description": desc} }
	obj := func(props map[string]any) map[string]any {
		return map[string]any{"type": "object", "properties": props}
	}
	list := func(props map[string]any) map[string]any { return map[string]any{"type": "array", "items": obj(props)} }
	switch name {
	case "beacon_get_node":
		properties["data"] = obj(map[string]any{
			"id":   str("Node UUID"),
			"name": str("Untrusted mesh-advertised name"),
		})
	case "beacon_get_packet":
		properties["data"] = obj(map[string]any{
			"packetHash": str("Packet identity"),
		})
	case "beacon_search_nodes":
		properties["data"] = list(map[string]any{
			"id":              str("Node UUID"),
			"lastSeen":        str("Global last seen, ISO 8601 UTC"),
			"lastHeardInArea": map[string]any{"type": []string{"string", "null"}, "description": "Latest hearing in the selected area; unknown if none reported."},
			"locationMatch":   str("Membership based on advertised coordinates and configured border, not hearing history"),
		})
	case "beacon_search_observers":
		properties["data"] = list(map[string]any{
			"id":           str("Observer UUID"),
			"observerType": str("Open-ended observer software type"),
		})
	case "beacon_search_messages":
		properties["scope"] = obj(map[string]any{
			"nextAfterId":           integer("Last delivered message ID; not a commit-safe replay checkpoint"),
			"additionalRowsExist":   map[string]any{"type": "boolean"},
			"continuationAvailable": map[string]any{"type": "boolean"},
		})
		properties["data"] = list(map[string]any{
			"id": integer("Message ID"),
		})
	case "beacon_search_packets":
		properties["scope"] = obj(map[string]any{
			"continuationAvailable": map[string]any{"type": "boolean"},
			"additionalRowsExist":   map[string]any{"type": "boolean"},
		})
		properties["data"] = list(map[string]any{
			"packetHash":       str("Packet identity; may repeat across observation backfill rows"),
			"observationCount": integer("Stored hearings for this packet, not number of returned rows"),
		})
	case "beacon_get_network_overview":
		properties["data"] = obj(map[string]any{
			"overview": obj(map[string]any{
				"totalPackets":      integer("Sum of distinct packet hashes per complete hour, not globally distinct"),
				"totalObservations": integer("Number of hearings"),
				"windowHours":       integer("Complete hours contributing to totals"),
			}),
			"quality": obj(map[string]any{
				"status":          str("Temporal rollup completeness, not radio coverage"),
				"packetCountType": str("Deduplication semantics"),
			}),
		})
	case "beacon_get_stats_series":
		properties["data"] = obj(map[string]any{
			"since": str("Effective UTC window start"),
			"until": str("Effective UTC exclusive window end"),
			"coverage": obj(map[string]any{
				"completeHours": integer("Hours contributing values"),
				"partialHours":  integer("Incomplete rollups"),
				"missingHours":  integer("Missing hours; not zero activity"),
			}),
			"summary": obj(map[string]any{
				"observations":  integer("Hearings in complete hours"),
				"uniquePackets": integer("Sum of per-hour distinct hashes"),
			}),
		})
	}
	return schema
}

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
	return validator.Validate(value)
}
