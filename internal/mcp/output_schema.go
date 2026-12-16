// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"fmt"
	"slices"

	"github.com/google/jsonschema-go/jsonschema"
)

// Infer stable field types and required properties using the same library as
// the MCP SDK. These are open, partial REST projections, not new REST DTOs.
func resultModel[T any]() *jsonschema.Schema {
	schema, err := jsonschema.For[T](nil)
	if err != nil {
		panic(fmt.Errorf("MCP output model: %w", err))
	}
	openResultModel(schema)
	return schema
}

func openResultModel(s *jsonschema.Schema) {
	if s == nil {
		return
	}
	if s.Properties != nil {
		s.AdditionalProperties = nil
		for _, name := range []string{"id", "packetHash", "traceTag", "iata", "slug"} {
			if p := s.Properties[name]; p != nil && p.Type == "string" {
				p.MinLength = ptr(1)
			}
		}
	}
	if len(s.Types) == 2 && slices.Contains(s.Types, "null") && slices.Contains(s.Types, "array") {
		s.Type, s.Types = "array", nil
	}
	for _, property := range s.Properties {
		openResultModel(property)
	}
	openResultModel(s.Items)
}

func nonemptyText() map[string]any {
	return map[string]any{"type": "string", "minLength": 1}
}

func objectResult() map[string]any {
	return map[string]any{"type": "object", "minProperties": 1}
}

func arrayResult(item any) map[string]any {
	return map[string]any{"type": "array", "items": item}
}

func eitherResult(variants ...any) map[string]any {
	return map[string]any{"anyOf": variants}
}

func requireObjectFields(names ...string) map[string]any {
	p := map[string]any{}
	for _, name := range names {
		p[name] = objectResult()
	}
	return map[string]any{"type": "object", "required": names, "properties": p}
}

// Each of the 40 tools has a success data shape. Only tools whose public
// operation is deliberately polymorphic use a union. The REST read boundary
// additionally validates variant-specific identities/counts before shaping.
func resultDataSchema(name string) any {
	rows := arrayResult(objectResult())
	switch name {
	case "beacon_get_server_info":
		return resultModel[serverInfoOutput]()
	case "beacon_list_areas":
		return resultModel[areaListOutput]()
	case "beacon_find_entity":
		list := arrayResult(resultModel[entityOutput]())
		return map[string]any{"type": "object", "minProperties": 1,
			"properties": map[string]any{"nodes": list, "observers": list},
			"anyOf": []any{map[string]any{"required": []string{"nodes"}}, map[string]any{"required": []string{"observers"}}}}
	case "beacon_get_node":
		return resultModel[nodeOutput]()
	case "beacon_search_nodes":
		return arrayResult(resultModel[nodeOutput]())
	case "beacon_get_observer":
		return resultModel[observerOutput]()
	case "beacon_search_observers", "beacon_list_observer_directory":
		return arrayResult(resultModel[observerOutput]())
	case "beacon_get_packet":
		return resultModel[packetOutput]()
	case "beacon_search_packets":
		return arrayResult(resultModel[packetOutput]())
	case "beacon_search_messages":
		return arrayResult(resultModel[messageOutput]())
	case "beacon_get_network_overview":
		return resultModel[overviewOutput]()
	case "beacon_get_stats_series":
		return resultModel[seriesOutput]()
	case "beacon_get_node_activity":
		return resultModel[activityOutput]()
	case "beacon_get_node_telemetry", "beacon_get_observer_telemetry", "beacon_get_observer_activity":
		return resultModel[telemetryOutput]()
	case "beacon_get_polling_status":
		return resultModel[pollingOutput]()
	case "beacon_get_trace":
		return resultModel[traceOutput]()
	case "beacon_get_route_evidence":
		return resultModel[routeEvidenceOutput]()
	case "beacon_list_area_carriers":
		return resultModel[carriersOutput]()
	case "beacon_analyze_crossings":
		return resultModel[crossingsOutput]()
	case "beacon_repeater_reach":
		return resultModel[reachOutput]()
	case "beacon_compare_observers":
		return resultModel[observerComparisonOutput]()
	case "beacon_compare_nodes":
		return requireObjectFields("nodeA", "nodeB")
	case "beacon_compare_areas":
		return requireObjectFields("areaA", "areaB")
	case "beacon_diagnose_node":
		return requireObjectFields("node")
	case "beacon_get_reception_stats":
		return map[string]any{"type": "object", "required": []string{"since", "until", "receptions"},
			"properties": map[string]any{"since": nonemptyText(), "until": nonemptyText(), "receptions": map[string]any{"type": "integer", "minimum": 0}}}
	case "beacon_get_rankings", "beacon_get_network_breakdown", "beacon_list_node_packets",
		"beacon_list_latest_telemetry", "beacon_list_observer_adverts", "beacon_list_brokers",
		"beacon_list_channels", "beacon_search_traces":
		return rows
	case "beacon_search_routes":
		directional := map[string]any{"type": "object", "properties": map[string]any{"out": rows, "in": rows},
			"anyOf": []any{map[string]any{"required": []string{"out"}}, map[string]any{"required": []string{"in"}}}}
		return eitherResult(rows, directional)
	case "beacon_list_scopes":
		return eitherResult(arrayResult(nonemptyText()), map[string]any{"type": "object", "required": []string{"name"},
			"properties": map[string]any{"name": nonemptyText()}})
	case "beacon_list_operations":
		return eitherResult(arrayResult(resultModel[operationListEntry]()), resultModel[Operation]())
	case "beacon_call_operation":
		// The selected operation determines the shape, enforced by the read
		// contract before this deliberately polymorphic result is built.
		return eitherResult(objectResult(), map[string]any{"type": "array"})
	}
	panic(fmt.Sprintf("missing MCP output contract for %s", name))
}

func statusBranch(status string, required []string, forbidden ...string) map[string]any {
	properties := map[string]any{"status": map[string]any{"const": status}}
	for _, name := range forbidden {
		properties[name] = false
	}
	return map[string]any{"properties": properties, "required": required}
}

func resultPageSchema() map[string]any {
	return map[string]any{
		"allOf": []any{
			resultModel[pageInfo](),
			map[string]any{
				"if":   map[string]any{"properties": map[string]any{"hasMore": map[string]any{"const": true}}},
				"then": map[string]any{"required": []string{"nextCursor"}, "properties": map[string]any{"nextCursor": nonemptyText()}},
				"else": map[string]any{"properties": map[string]any{"nextCursor": false}},
			},
		},
	}
}

func allowsSummaryOnly(name string) bool {
	switch name {
	case "beacon_search_nodes", "beacon_search_observers", "beacon_search_packets", "beacon_get_network_breakdown":
		return true
	}
	return false
}

// Disjoint status branches reject success without data, contradictory success
// and error fields, and implicit omission. Keep wire names unchanged.
func outputSchema(name string) map[string]any {
	candidate := resultModel[entityOutput]()
	if name == "beacon_get_packet" {
		candidate = resultModel[packetOutput]()
	}
	properties := map[string]any{
		"status":     map[string]any{"type": "string"},
		"summary":    nonemptyText(),
		"reason":     nonemptyText(),
		"data":       resultDataSchema(name),
		"scope":      map[string]any{"type": "object"},
		"page":       resultPageSchema(),
		"notes":      arrayResult(map[string]any{"type": "string"}),
		"error":      map[string]any{"type": "object", "required": []string{"code", "message"}, "properties": map[string]any{"code": map[string]any{"enum": []string{codeInvalidArgument, codeNotFound, codeDeadlineExceeded, codeTooLarge, codeExhausted, codeUnavailable, codeInternal}}, "message": nonemptyText()}},
		"candidates": map[string]any{"type": "array", "minItems": 1, "items": candidate},
	}
	branches := []any{
		statusBranch("ok", []string{"data", "summary"}, "error", "candidates", "dataOmitted"),
		statusBranch("not_found", []string{"summary"}, "data", "error", "candidates", "dataOmitted"),
		statusBranch("ambiguous", []string{"summary", "candidates"}, "data", "error", "dataOmitted"),
		statusBranch("error", []string{"error"}, "data", "candidates", "dataOmitted"),
	}
	declined := statusBranch("ambiguous", []string{"summary", "reason"}, "data", "error", "candidates", "dataOmitted")
	declined["properties"].(map[string]any)["reason"] = map[string]any{"const": "CHOICE_DECLINED"}
	branches = append(branches, declined)
	if allowsSummaryOnly(name) {
		properties["dataOmitted"] = map[string]any{"const": true}
		branches = append(branches, statusBranch("ok", []string{"summary", "dataOmitted"}, "data", "error", "candidates"))
	}
	return map[string]any{"type": "object", "properties": properties, "required": []string{"status"}, "oneOf": branches}
}
