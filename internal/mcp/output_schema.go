// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import "maps"

// envelopeSchema is the output schema every tool shares. It is kept small because clients send every
// tool definition with each model request; the fields are described once, in the server instructions.
var envelopeSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"status":     map[string]any{"type": "string"},
		"summary":    map[string]any{"type": "string"},
		"data":       map[string]any{"type": []string{"object", "array", "string", "number", "boolean"}},
		"error":      map[string]any{"type": "object", "required": []string{"code", "message"}, "properties": map[string]any{"code": map[string]any{"type": "string"}, "message": map[string]any{"type": "string"}}},
		"candidates": map[string]any{"type": "array", "minItems": 1, "items": map[string]any{"type": "object"}},
	},
	"required": []string{"status"},
}

// Each status has a distinct contract. Successful data omission is explicit
// and is only allowed on tools which advertise summaryOnly.
func statusBranch(status string, required ...string) map[string]any {
	return map[string]any{"properties": map[string]any{"status": map[string]any{"const": status}}, "required": required}
}

// Keep the shared envelope and specialize only stable fields. Optional fields
// can be omitted by projection, compact output, or absent upstream values.
func outputSchema(name string) map[string]any {
	schema := maps.Clone(envelopeSchema)
	properties := maps.Clone(envelopeSchema["properties"].(map[string]any))
	schema["properties"] = properties
	branches := []any{
		statusBranch("ok", "data"),
		statusBranch("not_found", "summary"),
		statusBranch("ambiguous", "summary", "candidates"),
		statusBranch("error", "error"),
	}
	declined := statusBranch("ambiguous", "summary", "reason")
	declined["properties"].(map[string]any)["reason"] = map[string]any{"const": "CHOICE_DECLINED"}
	branches = append(branches, declined)
	switch name {
	case "beacon_search_nodes", "beacon_search_observers", "beacon_search_packets", "beacon_get_network_breakdown":
		properties["dataOmitted"] = map[string]any{"const": true}
		branches = append(branches, statusBranch("ok", "summary", "dataOmitted"))
	}
	schema["anyOf"] = branches
	str := func(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }
	integer := func(desc string) map[string]any { return map[string]any{"type": "integer", "description": desc} }
	obj := func(props map[string]any) map[string]any {
		return map[string]any{"type": "object", "properties": props}
	}
	list := func(props map[string]any) map[string]any { return map[string]any{"type": "array", "items": obj(props)} }
	switch name {
	case "beacon_get_server_info", "beacon_list_areas", "beacon_find_entity",
		"beacon_get_node_activity", "beacon_get_node_telemetry", "beacon_get_polling_status",
		"beacon_get_observer_activity", "beacon_get_observer_telemetry",
		"beacon_diagnose_node", "beacon_compare_nodes", "beacon_compare_areas",
		"beacon_compare_observers", "beacon_get_reception_stats", "beacon_get_route_evidence",
		"beacon_list_area_carriers", "beacon_analyze_crossings", "beacon_repeater_reach", "beacon_get_trace":
		properties["data"] = map[string]any{"type": "object"}
	case "beacon_get_rankings", "beacon_get_network_breakdown", "beacon_list_node_packets",
		"beacon_list_latest_telemetry", "beacon_list_observer_directory", "beacon_list_observer_adverts",
		"beacon_list_brokers", "beacon_list_channels", "beacon_search_traces":
		properties["data"] = map[string]any{"type": "array"}
	case "beacon_get_observer":
		properties["data"] = obj(map[string]any{"id": str("Observer UUID")})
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
	// Stable identity fields are mandatory; descriptive fields are optional.
	var identity string
	switch name {
	case "beacon_get_node", "beacon_get_observer", "beacon_search_nodes", "beacon_search_observers", "beacon_search_messages":
		identity = "id"
	case "beacon_get_packet", "beacon_search_packets":
		identity = "packetHash"
	}
	if identity != "" {
		data := properties["data"].(map[string]any)
		if items, ok := data["items"].(map[string]any); ok {
			data = items
		}
		data["required"] = []string{identity}
	}
	return schema
}
