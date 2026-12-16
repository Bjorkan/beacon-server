// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import "encoding/json"

// Each tool declares its own public input contract. Pointers distinguish omission
// from false or zero. The SDK infers schemas and validates these types.
type serverInfoInput struct {
	Detail string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
}

func (a *serverInfoInput) normalize() error {
	trimStrings(&a.Detail)
	return nil
}

type listAreasInput struct {
	Country string `json:"country,omitempty" jsonschema:"Only IATA codes in this country: ISO 3166-1 two-letter code, e.g. CA or US."`
	Search  string `json:"search,omitempty" jsonschema:"Only IATA codes or regions whose code, slug or name contains this text."`
	Detail  string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
}

func (a *listAreasInput) normalize() error {
	trimStrings(&a.Country, &a.Search, &a.Detail)
	return nil
}

type getNetworkOverviewInput struct {
	IATA   string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region string `json:"region,omitempty" jsonschema:"Region slug."`
	Detail string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
}

func (a *getNetworkOverviewInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.Detail)
	return nil
}

type getRankingsInput struct {
	IATA   string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region string `json:"region,omitempty" jsonschema:"Region slug."`
	Metric string `json:"metric" jsonschema:"nodes: by advert hearings (default last 7d). observers: by observations (24h). talkers: by decrypted channel messages (24h). advertisers_flood / advertisers_direct: by advert packets sent (24h). clock_drift: repeaters and room servers whose clock is off, worst first; no since filter."`
	Since  string `json:"since,omitempty" jsonschema:"Start time or age."`
	Limit  *int   `json:"limit,omitempty" jsonschema:"Rows, 1-50."`
	Detail string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
}

func (a *getRankingsInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.Metric, &a.Since, &a.Detail)
	if a.Metric == "" {
		return errInvalid("metric must not be empty.")
	}
	return nil
}

type getStatsSeriesInput struct {
	IATA          string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region        string `json:"region,omitempty" jsonschema:"Region slug."`
	Since         string `json:"since,omitempty" jsonschema:"Start time or age."`
	Until         string `json:"until,omitempty" jsonschema:"End time or age."`
	Detail        string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
	Interval      string `json:"interval,omitempty" jsonschema:"Hourly (default) or UTC calendar-day buckets. Daily packet totals sum hourly distinct hashes; observer-hours are not distinct observers."`
	IncludeSeries *bool  `json:"includeSeries,omitempty" jsonschema:"False returns only window summary and completeness metadata, without time buckets. Default true."`
}

func (a *getStatsSeriesInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.Since, &a.Until, &a.Detail, &a.Interval)
	return nil
}

type getReceptionStatsInput struct {
	IATA   string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region string `json:"region,omitempty" jsonschema:"Region slug."`
	Kind   string `json:"kind" jsonschema:"signal or paths."`
	Since  string `json:"since,omitempty" jsonschema:"Start time or age."`
	Until  string `json:"until,omitempty" jsonschema:"End time or age."`
	Detail string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
}

func (a *getReceptionStatsInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.Kind, &a.Since, &a.Until, &a.Detail)
	if a.Kind == "" {
		return errInvalid("kind must not be empty.")
	}
	return nil
}

type getNetworkBreakdownInput struct {
	IATA          string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region        string `json:"region,omitempty" jsonschema:"Region slug."`
	By            string `json:"by" jsonschema:"What to split by. node_type and radio_preset do not accept since."`
	Since         string `json:"since,omitempty" jsonschema:"Start time or age."`
	Limit         *int   `json:"limit,omitempty" jsonschema:"Rows, 1-50."`
	Detail        string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
	IncludeEmpty  *bool  `json:"includeEmpty,omitempty" jsonschema:"Scope breakdown only: include scopes with no packets (default false)."`
	IncludeHourly *bool  `json:"includeHourly,omitempty" jsonschema:"Scope breakdown only: include hourly buckets (default false)."`
	Sort          string `json:"sort,omitempty" jsonschema:"Scope breakdown only: descending packet count (default) or name."`
	SummaryOnly   *bool  `json:"summaryOnly,omitempty" jsonschema:"Omit rows, not a total count."`
}

func (a *getNetworkBreakdownInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.By, &a.Since, &a.Detail, &a.Sort)
	if a.By == "" {
		return errInvalid("by must not be empty.")
	}
	return nil
}

type compareObserversInput struct {
	IATA        string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region      string `json:"region,omitempty" jsonschema:"Region slug."`
	ObserverA   string `json:"observerA" jsonschema:"First observer: UUID or display name."`
	ObserverB   string `json:"observerB" jsonschema:"Second observer: UUID or display name."`
	Since       string `json:"since,omitempty" jsonschema:"Start time or age."`
	Until       string `json:"until,omitempty" jsonschema:"End time or age."`
	Detail      string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
	OnAmbiguous string `json:"onAmbiguous,omitempty" jsonschema:"Candidates or ask user."`
}

func (a *compareObserversInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.ObserverA, &a.ObserverB, &a.Since, &a.Until, &a.Detail, &a.OnAmbiguous)
	if a.ObserverA == "" {
		return errInvalid("observerA must not be empty.")
	}
	if a.ObserverB == "" {
		return errInvalid("observerB must not be empty.")
	}
	return nil
}

type findEntityInput struct {
	IATA   string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region string `json:"region,omitempty" jsonschema:"Region slug."`
	Query  string `json:"query" jsonschema:"Name (partial is fine), UUID, or public key or key prefix of at least 6 hex characters. Area filters narrow name/key lookup; UUID lookup is global."`
	Kind   string `json:"kind,omitempty" jsonschema:"What to look for. Default any."`
}

func (a *findEntityInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.Query, &a.Kind)
	if a.Query == "" {
		return errInvalid("query must not be empty.")
	}
	return nil
}

type searchNodesInput struct {
	IATA        string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region      string `json:"region,omitempty" jsonschema:"Region slug."`
	AreaMatch   string `json:"areaMatch,omitempty" jsonschema:"heard_in: historical hearing (default); located_in: advert coordinates inside borders, sparse pages. Requires area."`
	HeardSince  string `json:"heardSince,omitempty" jsonschema:"heard_in only: last hearing within the selected area at or after this age or ISO timestamp."`
	Name        string `json:"name,omitempty" jsonschema:"Partial, case-insensitive name."`
	Type        string `json:"type,omitempty" jsonschema:"Node type."`
	Scope       string `json:"scope,omitempty" jsonschema:"Exact scope name, e.g. #bc."`
	Poller      *bool  `json:"poller,omitempty" jsonschema:"true for nodes that poll others, false for the rest."`
	Sort        string `json:"sort,omitempty" jsonschema:"Default lastSeen. lastHeardInArea requires area and at most 50 candidates."`
	Order       string `json:"order,omitempty" jsonschema:"Direction."`
	Limit       *int   `json:"limit,omitempty" jsonschema:"Rows, 1-50."`
	Cursor      string `json:"cursor,omitempty" jsonschema:"page.nextCursor; same filters."`
	Detail      string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
	Fields      string `json:"fields,omitempty" jsonschema:"Comma-separated fields; identity retained."`
	SummaryOnly *bool  `json:"summaryOnly,omitempty" jsonschema:"Omit rows, not a total count."`
}

func (a *searchNodesInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.AreaMatch, &a.HeardSince, &a.Name, &a.Type, &a.Scope, &a.Sort, &a.Order, &a.Cursor, &a.Detail, &a.Fields)
	return nil
}

type getNodeInput struct {
	IATA          string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region        string `json:"region,omitempty" jsonschema:"Region slug."`
	Node          string `json:"node" jsonschema:"Node UUID/name/key."`
	Detail        string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
	NeighborLimit *int   `json:"neighborLimit,omitempty" jsonschema:"Neighbors to include, 0-50. Default 10."`
	OnAmbiguous   string `json:"onAmbiguous,omitempty" jsonschema:"Candidates or ask user."`
}

func (a *getNodeInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.Node, &a.Detail, &a.OnAmbiguous)
	if a.Node == "" {
		return errInvalid("node must not be empty.")
	}
	return nil
}

type getNodeActivityInput struct {
	IATA        string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region      string `json:"region,omitempty" jsonschema:"Region slug."`
	Node        string `json:"node" jsonschema:"Node UUID/name/key."`
	Detail      string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
	Range       string `json:"range,omitempty" jsonschema:"Trailing window from 1h to 720h, e.g. 24h or 168h. Default 24h."`
	OnAmbiguous string `json:"onAmbiguous,omitempty" jsonschema:"Candidates or ask user."`
}

func (a *getNodeActivityInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.Node, &a.Detail, &a.Range, &a.OnAmbiguous)
	if a.Node == "" {
		return errInvalid("node must not be empty.")
	}
	return nil
}

type getNodeTelemetryInput struct {
	IATA             string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region           string `json:"region,omitempty" jsonschema:"Region slug."`
	Node             string `json:"node" jsonschema:"Node UUID/name/key."`
	Detail           string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
	Range            string `json:"range,omitempty" jsonschema:"Window. Default 168h."`
	Interval         string `json:"interval,omitempty" jsonschema:"Bucket size. Defaults to fit the range."`
	IncludeUntrusted *bool  `json:"includeUntrusted,omitempty" jsonschema:"Also include readings from observers with no advert evidence for the node."`
	Metric           string `json:"metric,omitempty" jsonschema:"Return only this field, e.g. batteryMv, temperatureC or a sensor field such as humidityPct."`
	SensorChannel    *int   `json:"sensorChannel,omitempty" jsonschema:"Return only this sensor channel."`
	OnAmbiguous      string `json:"onAmbiguous,omitempty" jsonschema:"Candidates or ask user."`
}

func (a *getNodeTelemetryInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.Node, &a.Detail, &a.Range, &a.Interval, &a.Metric, &a.OnAmbiguous)
	if a.Node == "" {
		return errInvalid("node must not be empty.")
	}
	return nil
}

type listNodePacketsInput struct {
	IATA        string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region      string `json:"region,omitempty" jsonschema:"Region slug."`
	Node        string `json:"node" jsonschema:"Node UUID/name/key."`
	Detail      string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
	Limit       *int   `json:"limit,omitempty" jsonschema:"Rows, 1-50."`
	Cursor      string `json:"cursor,omitempty" jsonschema:"page.nextCursor; same filters."`
	OnAmbiguous string `json:"onAmbiguous,omitempty" jsonschema:"Candidates or ask user."`
}

func (a *listNodePacketsInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.Node, &a.Detail, &a.Cursor, &a.OnAmbiguous)
	if a.Node == "" {
		return errInvalid("node must not be empty.")
	}
	return nil
}

type getPollingStatusInput struct {
	IATA        string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region      string `json:"region,omitempty" jsonschema:"Region slug."`
	Node        string `json:"node" jsonschema:"Node UUID/name/key."`
	Detail      string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
	OnAmbiguous string `json:"onAmbiguous,omitempty" jsonschema:"Candidates or ask user."`
}

func (a *getPollingStatusInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.Node, &a.Detail, &a.OnAmbiguous)
	if a.Node == "" {
		return errInvalid("node must not be empty.")
	}
	return nil
}

type listLatestTelemetryInput struct {
	IATA   string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region string `json:"region,omitempty" jsonschema:"Region slug."`
	Limit  *int   `json:"limit,omitempty" jsonschema:"Rows, 1-50."`
	Detail string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
}

func (a *listLatestTelemetryInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.Detail)
	return nil
}

type searchObserversInput struct {
	IATA              string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region            string `json:"region,omitempty" jsonschema:"Region slug."`
	Name              string `json:"name,omitempty" jsonschema:"Partial, case-insensitive display name."`
	Status            string `json:"status,omitempty" jsonschema:"Reported status."`
	Type              string `json:"type,omitempty" jsonschema:"Exact observer software type, e.g. meshcoretomqtt. Types are open-ended."`
	IncludeTypeFacets *bool  `json:"includeTypeFacets,omitempty" jsonschema:"Sample observer software types within the other filters (up to 50 rows, without type or cursor). Not a global count."`
	Broker            string `json:"broker,omitempty" jsonschema:"MQTT broker name."`
	Scope             string `json:"scope,omitempty" jsonschema:"Exact scope name, e.g. #bc."`
	Limit             *int   `json:"limit,omitempty" jsonschema:"Rows, 1-50."`
	Cursor            string `json:"cursor,omitempty" jsonschema:"page.nextCursor; same filters."`
	Detail            string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
	Fields            string `json:"fields,omitempty" jsonschema:"Comma-separated fields; identity retained."`
	SummaryOnly       *bool  `json:"summaryOnly,omitempty" jsonschema:"Omit rows, not a total count."`
}

func (a *searchObserversInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.Name, &a.Status, &a.Type, &a.Broker, &a.Scope, &a.Cursor, &a.Detail, &a.Fields)
	return nil
}

type getObserverInput struct {
	IATA        string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region      string `json:"region,omitempty" jsonschema:"Region slug."`
	Observer    string `json:"observer" jsonschema:"Observer UUID/name."`
	Detail      string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
	OnAmbiguous string `json:"onAmbiguous,omitempty" jsonschema:"Candidates or ask user."`
}

func (a *getObserverInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.Observer, &a.Detail, &a.OnAmbiguous)
	if a.Observer == "" {
		return errInvalid("observer must not be empty.")
	}
	return nil
}

type getObserverActivityInput struct {
	IATA        string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region      string `json:"region,omitempty" jsonschema:"Region slug."`
	Observer    string `json:"observer" jsonschema:"Observer UUID/name."`
	Detail      string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
	Range       string `json:"range,omitempty" jsonschema:"Trailing window up to 720h, e.g. 24h. Default 24h. At most 48h when interval is under 1h."`
	Interval    string `json:"interval,omitempty" jsonschema:"Bucket size. Default 15m."`
	Until       string `json:"until,omitempty" jsonschema:"End time or age."`
	OnAmbiguous string `json:"onAmbiguous,omitempty" jsonschema:"Candidates or ask user."`
}

func (a *getObserverActivityInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.Observer, &a.Detail, &a.Range, &a.Interval, &a.Until, &a.OnAmbiguous)
	if a.Observer == "" {
		return errInvalid("observer must not be empty.")
	}
	return nil
}

type getObserverTelemetryInput struct {
	IATA        string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region      string `json:"region,omitempty" jsonschema:"Region slug."`
	Observer    string `json:"observer" jsonschema:"Observer UUID/name."`
	Detail      string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
	Range       string `json:"range,omitempty" jsonschema:"Trailing window, e.g. 24h or 168h. Default 24h."`
	Interval    string `json:"interval,omitempty" jsonschema:"1h (default) returns stored snapshots; 6h and 24h return buckets."`
	OnAmbiguous string `json:"onAmbiguous,omitempty" jsonschema:"Candidates or ask user."`
}

func (a *getObserverTelemetryInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.Observer, &a.Detail, &a.Range, &a.Interval, &a.OnAmbiguous)
	if a.Observer == "" {
		return errInvalid("observer must not be empty.")
	}
	return nil
}

type diagnoseNodeInput struct {
	IATA        string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region      string `json:"region,omitempty" jsonschema:"Region slug."`
	Node        string `json:"node" jsonschema:"Node UUID/name/key."`
	Range       string `json:"range,omitempty" jsonschema:"Activity window. Default 24h."`
	OnAmbiguous string `json:"onAmbiguous,omitempty" jsonschema:"Candidates or ask user."`
}

func (a *diagnoseNodeInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.Node, &a.Range, &a.OnAmbiguous)
	if a.Node == "" {
		return errInvalid("node must not be empty.")
	}
	return nil
}

type searchPacketsInput struct {
	IATA               string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region             string `json:"region,omitempty" jsonschema:"Region slug."`
	PayloadType        string `json:"payloadType,omitempty" jsonschema:"Payload type; grp_txt is channel text, txt_msg direct text."`
	RouteType          string `json:"routeType,omitempty" jsonschema:"Route type."`
	Scope              string `json:"scope,omitempty" jsonschema:"Exact scope name, e.g. #bc."`
	HashPrefix         string `json:"hashPrefix,omitempty" jsonschema:"Start of a packet hash, 4-16 hex characters."`
	AfterObservationId *int   `json:"afterObservationId,omitempty" jsonschema:"External observation ID (0 oldest). No next ID/cursor. Excludes since, until, hashPrefix, cursor."`
	Since              string `json:"since,omitempty" jsonschema:"Start time or age."`
	Until              string `json:"until,omitempty" jsonschema:"End time or age."`
	Limit              *int   `json:"limit,omitempty" jsonschema:"Rows, 1-50."`
	Cursor             string `json:"cursor,omitempty" jsonschema:"page.nextCursor; same filters."`
	Detail             string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
	SummaryOnly        *bool  `json:"summaryOnly,omitempty" jsonschema:"Omit rows, not a total count."`
}

func (a *searchPacketsInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.PayloadType, &a.RouteType, &a.Scope, &a.HashPrefix, &a.Since, &a.Until, &a.Cursor, &a.Detail)
	return nil
}

type getPacketInput struct {
	Hash             string `json:"hash" jsonschema:"Packet hash in hex. The first 4 or more characters work when they match one packet."`
	ObservationLimit *int   `json:"observationLimit,omitempty" jsonschema:"Observations to include, 0-100. Default 20."`
	Detail           string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
}

func (a *getPacketInput) normalize() error {
	trimStrings(&a.Hash, &a.Detail)
	if a.Hash == "" {
		return errInvalid("hash must not be empty.")
	}
	return nil
}

type listChannelsInput struct {
	IATA        string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Decryptable *bool  `json:"decryptable,omitempty" jsonschema:"true for channels this server can decrypt, false for the rest."`
	Hash        string `json:"hash,omitempty" jsonschema:"Single-byte channel hash in hex, e.g. 1a."`
	Limit       *int   `json:"limit,omitempty" jsonschema:"Rows, 1-50."`
	Cursor      string `json:"cursor,omitempty" jsonschema:"page.nextCursor; same filters."`
	Detail      string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
}

func (a *listChannelsInput) normalize() error {
	trimStrings(&a.IATA, &a.Hash, &a.Cursor, &a.Detail)
	return nil
}

type searchMessagesInput struct {
	IATA        string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region      string `json:"region,omitempty" jsonschema:"Region slug."`
	ChannelId   *int   `json:"channelId,omitempty" jsonschema:"Channel ID from beacon_list_channels."`
	ChannelHash string `json:"channelHash,omitempty" jsonschema:"Single-byte channel hash in hex. Not together with channelId."`
	Scope       string `json:"scope,omitempty" jsonschema:"Exact scope name, e.g. #bc."`
	AfterId     *int   `json:"afterId,omitempty" jsonschema:"Catch up after ID (0 oldest), area/scope only. Resume with scope.nextAfterId; same filters."`
	Since       string `json:"since,omitempty" jsonschema:"Start time or age."`
	Limit       *int   `json:"limit,omitempty" jsonschema:"Rows, 1-50."`
	Cursor      string `json:"cursor,omitempty" jsonschema:"page.nextCursor; same filters."`
	Detail      string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
}

func (a *searchMessagesInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.ChannelHash, &a.Scope, &a.Since, &a.Cursor, &a.Detail)
	return nil
}

type searchRoutesInput struct {
	IATA      string `json:"iata" jsonschema:"IATA code, or several separated by commas. Cross-area search needs at least two."`
	From      string `json:"from,omitempty" jsonschema:"Source hop hash prefix, 1-4 bytes in hex (2-8 characters)."`
	To        string `json:"to,omitempty" jsonschema:"Destination hop hash prefix, 1-4 bytes in hex."`
	CrossArea *bool  `json:"crossArea,omitempty" jsonschema:"With from and to: search routes that cross between the given IATA areas."`
	Direction string `json:"direction,omitempty" jsonschema:"With from and to: out (default) is from to to, in is the reverse, either searches both."`
	HopCount  *int   `json:"hopCount,omitempty" jsonschema:"Listing only: exact number of hops."`
	Limit     *int   `json:"limit,omitempty" jsonschema:"Rows, 1-50."`
	Cursor    string `json:"cursor,omitempty" jsonschema:"page.nextCursor; same filters."`
	Detail    string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
}

func (a *searchRoutesInput) normalize() error {
	trimStrings(&a.IATA, &a.From, &a.To, &a.Direction, &a.Cursor, &a.Detail)
	if a.IATA == "" {
		return errInvalid("iata must not be empty.")
	}
	return nil
}

type listAreaCarriersInput struct {
	From  string `json:"from" jsonschema:"IATA code the traffic comes from, or up to 10 with commas."`
	To    string `json:"to" jsonschema:"IATA code whose observers heard it, or up to 10."`
	Hours *int   `json:"hours,omitempty" jsonschema:"Hours back, 1-72. Default 24."`
	Limit *int   `json:"limit,omitempty" jsonschema:"Relays to return, 1-30. Default 15."`
}

func (a *listAreaCarriersInput) normalize() error {
	trimStrings(&a.From, &a.To)
	if a.From == "" {
		return errInvalid("from must not be empty.")
	}
	if a.To == "" {
		return errInvalid("to must not be empty.")
	}
	return nil
}

type analyzeCrossingsInput struct {
	SideA string `json:"sideA" jsonschema:"IATA codes on one side, with commas, up to 20."`
	SideB string `json:"sideB" jsonschema:"IATA codes on the other side, up to 20."`
	Hours *int   `json:"hours,omitempty" jsonschema:"Hours back, 1-72. Default 24."`
	Map   *bool  `json:"map,omitempty" jsonschema:"Also return map data: straight links between adjacent matched hops, with numbered nodes. Default false."`
}

func (a *analyzeCrossingsInput) normalize() error {
	trimStrings(&a.SideA, &a.SideB)
	if a.SideA == "" {
		return errInvalid("sideA must not be empty.")
	}
	if a.SideB == "" {
		return errInvalid("sideB must not be empty.")
	}
	return nil
}

type repeaterReachInput struct {
	IATA        string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region      string `json:"region,omitempty" jsonschema:"Region slug."`
	Node        string `json:"node" jsonschema:"Node UUID/name/key."`
	Detail      string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
	Hours       *int   `json:"hours,omitempty" jsonschema:"Hours back, 1-72. Default 24."`
	MaxHops     *int   `json:"maxHops,omitempty" jsonschema:"Only count hearings at up to this many hops, e.g. 3."`
	Map         *bool  `json:"map,omitempty" jsonschema:"Also return every placed observer that heard one, with position and minimum hops. Default false."`
	OnAmbiguous string `json:"onAmbiguous,omitempty" jsonschema:"Candidates or ask user."`
}

func (a *repeaterReachInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.Node, &a.Detail, &a.OnAmbiguous)
	if a.Node == "" {
		return errInvalid("node must not be empty.")
	}
	return nil
}

type getRouteEvidenceInput struct {
	IATA    string `json:"iata" jsonschema:"The route's IATA code."`
	PathKey string `json:"pathKey" jsonschema:"The route's pathKey (32 hex characters)."`
	Range   string `json:"range,omitempty" jsonschema:"Trailing window up to 720h, e.g. 24h (default). Not together with since and until."`
	Since   string `json:"since,omitempty" jsonschema:"Start time or age."`
	Until   string `json:"until,omitempty" jsonschema:"End time or age."`
	Limit   *int   `json:"limit,omitempty" jsonschema:"Rows, 1-50."`
	Cursor  string `json:"cursor,omitempty" jsonschema:"page.nextCursor; same filters."`
	Detail  string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
}

func (a *getRouteEvidenceInput) normalize() error {
	trimStrings(&a.IATA, &a.PathKey, &a.Range, &a.Since, &a.Until, &a.Cursor, &a.Detail)
	if a.IATA == "" {
		return errInvalid("iata must not be empty.")
	}
	if a.PathKey == "" {
		return errInvalid("pathKey must not be empty.")
	}
	return nil
}

type searchTracesInput struct {
	IATA   string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region string `json:"region,omitempty" jsonschema:"Region slug."`
	Type   string `json:"type,omitempty" jsonschema:"TRACE (multi-hop) or PING. Default both."`
	Scope  string `json:"scope,omitempty" jsonschema:"Exact scope name, e.g. #bc."`
	Since  string `json:"since,omitempty" jsonschema:"Start time or age."`
	Until  string `json:"until,omitempty" jsonschema:"End time or age."`
	Limit  *int   `json:"limit,omitempty" jsonschema:"Rows, 1-50."`
	Detail string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
}

func (a *searchTracesInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.Type, &a.Scope, &a.Since, &a.Until, &a.Detail)
	return nil
}

type getTraceInput struct {
	Tag    string `json:"tag" jsonschema:"The traceTag from beacon_search_traces (hex)."`
	Detail string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
}

func (a *getTraceInput) normalize() error {
	trimStrings(&a.Tag, &a.Detail)
	if a.Tag == "" {
		return errInvalid("tag must not be empty.")
	}
	return nil
}

type compareAreasInput struct {
	AreaA  string `json:"areaA" jsonschema:"First area: IATA code or region slug."`
	AreaB  string `json:"areaB" jsonschema:"Second area: IATA code or region slug."`
	Detail string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
}

func (a *compareAreasInput) normalize() error {
	trimStrings(&a.AreaA, &a.AreaB, &a.Detail)
	if a.AreaA == "" {
		return errInvalid("areaA must not be empty.")
	}
	if a.AreaB == "" {
		return errInvalid("areaB must not be empty.")
	}
	return nil
}

type compareNodesInput struct {
	NodeA       string `json:"nodeA" jsonschema:"First node: UUID, name or public key."`
	NodeB       string `json:"nodeB" jsonschema:"Second node: UUID, name or public key."`
	Range       string `json:"range,omitempty" jsonschema:"Activity window. Default 24h."`
	OnAmbiguous string `json:"onAmbiguous,omitempty" jsonschema:"Candidates or ask user."`
}

func (a *compareNodesInput) normalize() error {
	trimStrings(&a.NodeA, &a.NodeB, &a.Range, &a.OnAmbiguous)
	if a.NodeA == "" {
		return errInvalid("nodeA must not be empty.")
	}
	if a.NodeB == "" {
		return errInvalid("nodeB must not be empty.")
	}
	return nil
}

type listObserverDirectoryInput struct {
	IATA   string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region string `json:"region,omitempty" jsonschema:"Region slug."`
	Name   string `json:"name,omitempty" jsonschema:"Partial, case-insensitive display name."`
	Status string `json:"status,omitempty" jsonschema:"Reported status."`
	Type   string `json:"type,omitempty" jsonschema:"Observer software type."`
	Broker string `json:"broker,omitempty" jsonschema:"MQTT broker name."`
	Scope  string `json:"scope,omitempty" jsonschema:"Exact scope name, e.g. #bc."`
	Sort   string `json:"sort,omitempty" jsonschema:"Order. Default traffic."`
	Since  string `json:"since,omitempty" jsonschema:"Start time or age."`
	Until  string `json:"until,omitempty" jsonschema:"End time or age."`
	Limit  *int   `json:"limit,omitempty" jsonschema:"Rows, 1-50."`
	Cursor string `json:"cursor,omitempty" jsonschema:"page.nextCursor; same filters."`
	Detail string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
}

func (a *listObserverDirectoryInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.Name, &a.Status, &a.Type, &a.Broker, &a.Scope, &a.Sort, &a.Since, &a.Until, &a.Cursor, &a.Detail)
	return nil
}

type listObserverAdvertsInput struct {
	IATA        string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region      string `json:"region,omitempty" jsonschema:"Region slug."`
	Observer    string `json:"observer" jsonschema:"Observer UUID/name."`
	Detail      string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
	Limit       *int   `json:"limit,omitempty" jsonschema:"Rows, 1-50."`
	Cursor      string `json:"cursor,omitempty" jsonschema:"page.nextCursor; same filters."`
	OnAmbiguous string `json:"onAmbiguous,omitempty" jsonschema:"Candidates or ask user."`
}

func (a *listObserverAdvertsInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.Observer, &a.Detail, &a.Cursor, &a.OnAmbiguous)
	if a.Observer == "" {
		return errInvalid("observer must not be empty.")
	}
	return nil
}

type listBrokersInput struct {
	Kind  string `json:"kind,omitempty" jsonschema:"connections or sources."`
	Limit *int   `json:"limit,omitempty" jsonschema:"Rows, 1-50."`
}

func (a *listBrokersInput) normalize() error {
	trimStrings(&a.Kind)
	return nil
}

type listScopesInput struct {
	IATA   string `json:"iata,omitempty" jsonschema:"Comma-separated IATAs."`
	Region string `json:"region,omitempty" jsonschema:"Region slug."`
	Name   string `json:"name,omitempty" jsonschema:"A scope name, e.g. #bc, to get its details."`
	Limit  *int   `json:"limit,omitempty" jsonschema:"Rows, 1-50."`
	Detail string `json:"detail,omitempty" jsonschema:"Concise or detailed."`
}

func (a *listScopesInput) normalize() error {
	trimStrings(&a.IATA, &a.Region, &a.Name, &a.Detail)
	return nil
}

type listOperationsInput struct {
	Group     string `json:"group,omitempty" jsonschema:"Only operations in this group, e.g. nodes, stats or routes."`
	Operation string `json:"operation,omitempty" jsonschema:"An operation ID, to see its parameters. Takes precedence over group when both are given."`
}

func (a *listOperationsInput) normalize() error {
	trimStrings(&a.Group, &a.Operation)
	return nil
}

type callOperationInput struct {
	Operation  string          `json:"operation" jsonschema:"Operation ID from beacon_list_operations, e.g. nodes.neighbors."`
	Parameters json.RawMessage `json:"parameters,omitempty" jsonschema:"The operation's path and query parameters by name."`
}

func (a *callOperationInput) normalize() error {
	trimStrings(&a.Operation)
	if a.Operation == "" {
		return errInvalid("operation must not be empty.")
	}
	return nil
}
