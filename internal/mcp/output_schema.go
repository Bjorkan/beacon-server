// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"encoding/json"
	"errors"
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
			"anyOf":      []any{map[string]any{"required": []string{"nodes"}}, map[string]any{"required": []string{"observers"}}}}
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

func allowsSummaryOnly(name string) bool {
	switch name {
	case "beacon_search_nodes", "beacon_search_observers", "beacon_search_packets", "beacon_get_network_breakdown":
		return true
	}
	return false
}

var resultErrorCodes = []string{codeInvalidArgument, codeNotFound, codeDeadlineExceeded, codeTooLarge, codeExhausted, codeUnavailable, codeInternal}

// envelopeSchema is the output schema every tool advertises. It is kept small
// because clients send every tool definition with each model request; the
// fields are described once, in the server instructions. The full per-tool
// contract below is enforced on every result by checkOutput instead.
var envelopeSchema = map[string]any{
	"type":       "object",
	"properties": map[string]any{"status": map[string]any{"type": "string", "enum": []string{"ok", "not_found", "ambiguous", "error"}}},
	"required":   []string{"status"},
}

// outputSchema is a tool's private output contract: the envelope fields and
// the tool's success data model. Cross-field status rules are in
// checkResultContract.
func outputSchema(name string) map[string]any {
	properties := map[string]any{
		"status":     map[string]any{"enum": []string{"ok", "not_found", "ambiguous", "error"}},
		"summary":    nonemptyText(),
		"reason":     nonemptyText(),
		"data":       resultDataSchema(name),
		"scope":      map[string]any{"type": "object"},
		"page":       resultModel[pageInfo](),
		"links":      map[string]any{"type": "object"},
		"notes":      arrayResult(map[string]any{"type": "string"}),
		"error":      map[string]any{"type": "object", "required": []string{"code", "message"}, "properties": map[string]any{"code": map[string]any{"enum": resultErrorCodes}, "message": nonemptyText()}},
		"candidates": map[string]any{"type": "array", "minItems": 1, "items": objectResult()},
	}
	if allowsSummaryOnly(name) {
		properties["dataOmitted"] = map[string]any{"const": true}
	}
	return map[string]any{"type": "object", "properties": properties, "required": []string{"status"}}
}

func resolveOutputSchema(name string) (*jsonschema.Resolved, error) {
	body, err := json.Marshal(outputSchema(name))
	if err != nil {
		return nil, err
	}
	var parsed jsonschema.Schema
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	return parsed.Resolve(nil)
}

// checkOutput applies a tool's full output contract to one result body.
// Errors carry only a schema path or rule name, never a result value.
func checkOutput(name string, schema *jsonschema.Resolved, body json.RawMessage) error {
	if schema == nil {
		return errors.New("missing output contract")
	}
	var value any
	if err := json.Unmarshal(body, &value); err != nil {
		return errors.New("result is not JSON")
	}
	if err := schema.Validate(&value); err != nil {
		return errors.New(schemaErrorPath(err))
	}
	return checkResultContract(name, body)
}

// checkResultContract enforces the status rules that the advertised schema
// leaves out. Messages name the violated rule only, never a result value.
func checkResultContract(name string, body json.RawMessage) error {
	var env struct {
		Status      string           `json:"status"`
		Summary     string           `json:"summary"`
		Reason      string           `json:"reason"`
		Data        json.RawMessage  `json:"data"`
		DataOmitted bool             `json:"dataOmitted"`
		Page        *pageInfo        `json:"page"`
		Candidates  []map[string]any `json:"candidates"`
		Error       *callError       `json:"error"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return errors.New("result is not a JSON object")
	}
	hasData := len(env.Data) != 0 && string(env.Data) != "null"
	if env.Status != "error" && env.Error != nil {
		return fmt.Errorf("status %q carries an error", env.Status)
	}
	if env.Status != "ambiguous" && len(env.Candidates) != 0 {
		return fmt.Errorf("status %q carries candidates", env.Status)
	}
	if env.Status != "ok" && (hasData || env.DataOmitted) {
		return fmt.Errorf("status %q carries data", env.Status)
	}
	switch env.Status {
	case "ok":
		switch {
		case env.Summary == "":
			return errors.New("ok result without summary")
		case env.DataOmitted && (hasData || !allowsSummaryOnly(name)):
			return errors.New("dataOmitted is not valid here")
		case !env.DataOmitted && !hasData:
			return errors.New("ok result without data")
		}
	case "not_found":
		if env.Summary == "" {
			return errors.New("not_found result without summary")
		}
	case "ambiguous":
		if env.Summary == "" {
			return errors.New("ambiguous result without summary")
		}
		if len(env.Candidates) == 0 && env.Reason != "CHOICE_DECLINED" {
			return errors.New("ambiguous result without candidates")
		}
		for _, c := range env.Candidates {
			id, _ := c["id"].(string)
			hash, _ := c["packetHash"].(string)
			if id == "" && hash == "" {
				return errors.New("candidate without identity")
			}
		}
	case "error":
		if env.Error == nil || env.Error.Message == "" || !slices.Contains(resultErrorCodes, env.Error.Code) {
			return errors.New("error result without a known code and message")
		}
	default:
		return errors.New("unknown status")
	}
	if p := env.Page; p != nil && p.HasMore != (p.NextCursor != "") {
		return errors.New("page.hasMore and page.nextCursor disagree")
	}
	return nil
}
