// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

// These partial typed models describe stable parts of the public MCP result.
// Additional REST fields remain available; the models deliberately do not
// copy the entire REST API. Times in the shaped tools are ISO 8601 UTC.
type entityOutput struct {
	ID   string  `json:"id"`
	Name *string `json:"name,omitempty"`
}

type nodeOutput struct {
	ID              string  `json:"id"`
	Name            *string `json:"name,omitempty"`
	LastSeen        string  `json:"lastSeen,omitempty"`
	LastHeardInArea *string `json:"lastHeardInArea,omitempty"`
	LocationMatch   string  `json:"locationMatch,omitempty"`
}

type observerOutput struct {
	ID           string `json:"id"`
	ObserverType string `json:"observerType,omitempty"`
}

type packetOutput struct {
	PacketHash       string `json:"packetHash"`
	ObservationCount *int64 `json:"observationCount,omitempty"`
}

type messageOutput struct {
	ID      int64   `json:"id"`
	Content *string `json:"content,omitempty"`
}

type areaOutput struct {
	IATA string `json:"iata"`
}

type regionOutput struct {
	ID    int64    `json:"id"`
	Slug  string   `json:"slug"`
	IATAs []string `json:"iatas"`
}

type areaListOutput struct {
	IATAs   []areaOutput   `json:"iatas"`
	Regions []regionOutput `json:"regions"`
}

type operationListEntry struct {
	ID      string `json:"id"`
	Summary string `json:"summary"`
}

type serverInfoOutput struct {
	Server map[string]any `json:"server"`
	MCP    mcpInfoOutput  `json:"mcp"`
}

type mcpInfoOutput struct {
	Access                 string   `json:"access"`
	DefaultLimit           int      `json:"defaultLimit"`
	MaxLimit               int      `json:"maxLimit"`
	LookupsPerCall         int      `json:"lookupsPerCall"`
	CallTimeoutSecs        int      `json:"callTimeoutSecs"`
	RequestsPerMinute      int      `json:"requestsPerMinute"`
	MaxConcurrent          int      `json:"maxConcurrent"`
	MaxConcurrentPerClient int      `json:"maxConcurrentPerClient"`
	ProgressEnabled        bool     `json:"progressEnabled"`
	RateLimitUnit          string   `json:"rateLimitUnit"`
	Operations             int      `json:"operations"`
	Tools                  []string `json:"tools"`
	LiveSubscription       bool     `json:"liveSubscription"`
}

type countOutput struct {
	Count int64 `json:"count"`
}

type overviewMetricsOutput struct {
	Since             string `json:"since"`
	Until             string `json:"until"`
	TotalPackets      int64  `json:"totalPackets"`
	TotalObservations int64  `json:"totalObservations"`
	WindowHours       int    `json:"windowHours"`
}

type overviewQualityOutput struct {
	Status          string `json:"status"`
	PacketCountType string `json:"packetCountType"`
}

type overviewOutput struct {
	Overview     overviewMetricsOutput `json:"overview"`
	NodeTypes    []countOutput         `json:"nodeTypes"`
	PayloadTypes []countOutput         `json:"payloadTypes"`
	Quality      overviewQualityOutput `json:"quality"`
}

type seriesCountsOutput struct {
	Observations  int64 `json:"observations"`
	UniquePackets int64 `json:"uniquePackets"`
}

type seriesCoverageOutput struct {
	Status        string `json:"status"`
	CompleteHours int    `json:"completeHours"`
	PartialHours  int    `json:"partialHours"`
	MissingHours  int    `json:"missingHours"`
}

type seriesOutput struct {
	Since    string               `json:"since"`
	Until    string               `json:"until"`
	Coverage seriesCoverageOutput `json:"coverage"`
	Summary  seriesCountsOutput   `json:"summary"`
}

type activityOutput struct {
	Summary map[string]any   `json:"summary"`
	Points  []map[string]any `json:"points"`
}

type telemetryOutput struct {
	Range  string           `json:"range"`
	Points []map[string]any `json:"points"`
}

type pollingOutput struct {
	PolledBy map[string]any `json:"polledBy"`
	Polls    map[string]any `json:"polls"`
}

type traceOutput struct {
	TraceTag string           `json:"traceTag"`
	Packets  []map[string]any `json:"packets"`
}

// Continuation is reported in page, not in data.
type routeEvidenceOutput struct {
	Route map[string]any   `json:"route"`
	Items []map[string]any `json:"items"`
}

type carriersOutput struct {
	Packets  int64            `json:"packets"`
	Carriers []map[string]any `json:"carriers"`
}

type crossingsOutput struct {
	CrossingPackets int64            `json:"crossingPackets"`
	Repeaters       []map[string]any `json:"repeaters"`
}

type reachOutput struct {
	Packets    int64            `json:"packets"`
	Areas      []map[string]any `json:"areas"`
	Directions []map[string]any `json:"directions"`
}

type observerComparisonOutput struct {
	Both         int64 `json:"both"`
	OnlyA        int64 `json:"onlyA"`
	OnlyB        int64 `json:"onlyB"`
	TotalPackets int64 `json:"totalPackets"`
}
