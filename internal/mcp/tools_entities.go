// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// nodeFor resolves the node argument, optionally narrowed by the area arguments.
func nodeFor(ctx context.Context, s *service, a args) (*entity, *envelope, error) {
	q := url.Values{}
	if err := area(a, q, map[string]any{}); err != nil {
		return nil, nil, err
	}
	if err := s.validateAreaQuery(ctx, q); err != nil {
		return nil, nil, err
	}
	e, env, err := s.resolveNode(ctx, a.str("node"), q)
	return e, choice(env, "node"), err
}

func observerFor(ctx context.Context, s *service, a args) (*entity, *envelope, error) {
	q := url.Values{}
	if err := area(a, q, map[string]any{}); err != nil {
		return nil, nil, err
	}
	if err := s.validateAreaQuery(ctx, q); err != nil {
		return nil, nil, err
	}
	e, env, err := s.resolveObserver(ctx, a.str("observer"), q)
	return e, choice(env, "observer"), err
}

// choice records which argument an ambiguous answer belongs to.
func choice(env *envelope, argName string) *envelope {
	if env != nil && env.Status == "ambiguous" {
		env.choiceArg = argName
		if env.Scope == nil {
			env.Scope = map[string]any{}
		}
		env.Scope["choiceArgument"] = argName
	}
	return env
}

// A caller without interactive elicitation can retain the resolved side.
func choiceWithResolved(env *envelope, argName string, scope map[string]any) *envelope {
	env = choice(env, argName)
	if env == nil || env.Status != "ambiguous" {
		return env
	}
	resolved := map[string]string{}
	for _, key := range []string{"nodeA", "nodeB", "observerA", "observerB"} {
		value, _ := scope[key].(string)
		if value == "" {
			value, _ = scope[key+"Id"].(string)
		}
		if uuidSpec.MatchString(value) {
			resolved[key] = value
		}
	}
	if len(resolved) > 0 {
		env.Scope["resolvedChoices"] = resolved
	}
	return env
}

// Entity detail must describe the requested identity, not merely decode as JSON.
func entityDetail(v any, id string) (map[string]any, error) {
	row, ok := v.(map[string]any)
	returned, _ := row["id"].(string)
	if !ok || !uuidSpec.MatchString(returned) || !strings.EqualFold(returned, id) {
		return nil, &callError{Code: codeInternal, Message: "Entity detail returned an invalid or mismatched identity."}
	}
	return row, nil
}

func entityScope(kind string, e *entity) map[string]any {
	scope := map[string]any{kind + "Id": e.ID}
	if e.Name != "" {
		scope[kind+"Name"] = e.Name
	}
	return scope
}

func (s *service) nodeLinks(id string) map[string]any {
	links := map[string]any{"resource": "beacon://nodes/" + id}
	if s.webURL != "" {
		links["web"] = s.webURL + "/?node=" + url.QueryEscape(id)
	}
	return links
}

func (s *service) packetLinks(hash string) map[string]any {
	links := map[string]any{"resource": "beacon://packets/" + hash}
	if s.webURL != "" {
		links["web"] = s.webURL + "/?hash=" + url.QueryEscape(hash) + "&analyze=1"
	}
	return links
}

var nodeArgs = with(areaArgs, argNode, argDetail)
var observerArgs = with(areaArgs, argObserver, argDetail)

// Optional numeric and boolean fields use pointers to distinguish absence
// from explicit false or zero. typedTool removes null from their schemas.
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

func (in searchNodesInput) arguments() args {
	return args{
		"iata": in.IATA, "region": in.Region, "areaMatch": in.AreaMatch,
		"heardSince": in.HeardSince, "name": in.Name, "type": in.Type,
		"scope": in.Scope, "poller": in.Poller, "sort": in.Sort, "order": in.Order,
		"limit": in.Limit, "cursor": in.Cursor, "detail": in.Detail,
		"fields": in.Fields, "summaryOnly": in.SummaryOnly,
	}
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

func (in searchObserversInput) arguments() args {
	return args{
		"iata": in.IATA, "region": in.Region, "name": in.Name,
		"status": in.Status, "type": in.Type, "includeTypeFacets": in.IncludeTypeFacets,
		"broker": in.Broker, "scope": in.Scope, "limit": in.Limit,
		"cursor": in.Cursor, "detail": in.Detail, "fields": in.Fields,
		"summaryOnly": in.SummaryOnly,
	}
}

func entityTools() []*tool {
	return []*tool{
		{
			name: "beacon_find_entity", title: "Find a node or observer",
			desc: "Find nodes/observers by name, UUID or key; return up to five candidates per kind.",
			args: with(areaArgs,
				arg{name: "query", kind: "string", required: true, desc: "Name (partial is fine), UUID, or public key or key prefix of at least 6 hex characters. Area filters narrow name/key lookup; UUID lookup is global."},
				arg{name: "kind", kind: "string", enum: []string{"any", "node", "observer"}, desc: "What to look for. Default any."}),
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				q, scope := url.Values{}, map[string]any{"query": a.str("query")}
				if err := area(a, q, scope); err != nil {
					return nil, err
				}
				if err := s.validateAreaQuery(ctx, q); err != nil {
					return nil, err
				}
				scope["effectiveQuery"] = q
				kind := a.str("kind")
				out := map[string]any{}
				total := 0
				if id := a.str("query"); uuidSpec.MatchString(id) {
					// The other tools fetch a UUID and find out; this one has to check for itself.
					for label, path := range map[string]string{"nodes": "/nodes/", "observers": "/observers/"} {
						if kind != "any" && kind != "" && kind+"s" != label {
							continue
						}
						raw, err := s.get(ctx, path+strings.ToLower(id), nil)
						var ce *callError
						if errors.As(err, &ce) && ce.Code == codeNotFound {
							continue
						}
						if err != nil {
							return nil, err
						}
						sh, err := shape(raw, false)
						if err != nil {
							return nil, err
						}
						m, _ := sh.value.(map[string]any)
						out[label] = []map[string]any{keep(m, "id", "name", "displayName", "nodeTypeName", "iata", "status", "lastSeen")}
						total++
					}
					if total == 0 {
						return &envelope{Status: "not_found", Scope: scope, Summary: "Nothing has the ID " + quote(id) + "."}, nil
					}
					return &envelope{Data: out, Scope: scope, Notes: []string{untrustedNote}, Summary: strconv.Itoa(total) + " match(es)."}, nil
				}
				collect := func(label string, e *entity, env *envelope) {
					list := []map[string]any{}
					if e != nil {
						m := map[string]any{"id": e.ID}
						if e.Name != "" {
							m["name"] = e.Name
						}
						list = append(list, m)
					} else if env != nil {
						list = append(list, env.Candidates...)
						if env.Page != nil && env.Page.Truncated {
							scope[label+"CandidatesTruncated"] = true
						}
					}
					out[label] = list
					total += len(list)
				}
				if kind != "observer" {
					e, env, err := s.resolveNode(ctx, a.str("query"), q)
					if err != nil {
						return nil, err
					}
					collect("nodes", e, env)
				}
				if kind != "node" {
					e, env, err := s.resolveObserver(ctx, a.str("query"), q)
					if err != nil {
						return nil, err
					}
					collect("observers", e, env)
				}
				if total == 0 {
					return &envelope{Status: "not_found", Scope: scope, Summary: "Nothing matches " + quote(a.str("query")) + "."}, nil
				}
				return &envelope{Data: out, Scope: scope, Notes: []string{untrustedNote},
					Summary: strconv.Itoa(total) + " match(es). Pass an id to the other tools."}, nil
			},
		},
		typedTool(&tool{
			name: "beacon_search_nodes", title: "Search nodes",
			desc: "Browse nodes by area, type, name, scope or poller role; page counts are not totals.",
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				q, scope := url.Values{"limit": {strconv.Itoa(a.limit())}}, map[string]any{}
				if err := area(a, q, scope); err != nil {
					return nil, err
				}
				if err := applyCursor(a, q); err != nil {
					return nil, err
				}
				setStr(a, q, "name", "name")
				setStr(a, q, "type", "typeName")
				setStr(a, q, "scope", "scope")
				setStr(a, q, "sort", "sort")
				setStr(a, q, "order", "order")
				if v, ok := a.boolean("poller"); ok {
					q.Set("poller", strconv.FormatBool(v))
				}
				if err := s.validateAreaQuery(ctx, q); err != nil {
					return nil, err
				}
				return s.searchNodesWithArea(ctx, a, q, scope)
			},
		}, searchNodesInput.arguments,
			argLimit,
			arg{name: "areaMatch", enum: []string{"heard_in", "located_in"}},
			arg{name: "type", enum: []string{"companion", "repeater", "room_server", "sensor"}},
			arg{name: "sort", enum: []string{"lastSeen", "name", "type", "neighbors", "lastHeardInArea"}},
			arg{name: "order", enum: []string{"asc", "desc"}},),
		{
			name: "beacon_get_node", title: "Get a node",
			desc: "Node identity, type, advertised location, last seen, clock, neighbors and polling.",
			args: with(nodeArgs, arg{name: "neighborLimit", kind: "integer", min: 0, max: 50, desc: "Neighbors to include, 0-50. Default 10."}),
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				e, env, err := nodeFor(ctx, s, a)
				if e == nil {
					return env, err
				}
				raw, err := s.get(ctx, "/nodes/"+e.ID, nil)
				if err != nil {
					return nil, err
				}
				sh, err := shape(raw, a.detailed())
				if err != nil {
					return nil, err
				}
				node, err := entityDetail(sh.value, e.ID)
				if err != nil {
					return nil, err
				}
				notes := []string{untrustedNote}
				if list, ok := node["neighbors"].([]any); ok {
					if max := a.integer("neighborLimit", 10); len(list) > max {
						node["neighbors"] = list[:max]
						notes = append(notes, strconv.Itoa(len(list))+" neighbors are known; only the first "+strconv.Itoa(max)+" are shown.")
					}
				}
				if polling, err := s.get(ctx, "/nodes/"+e.ID+"/polling", nil); err == nil {
					if p, err := shape(polling, a.detailed()); err == nil && p.value != nil {
						node["polling"] = p.value
					} else {
						notes = append(notes, "Polling detail is unavailable; absence does not mean this node is not polled.")
					}
				} else {
					notes = append(notes, "Polling detail is unavailable; absence does not mean this node is not polled.")
				}
				name, _ := node["name"].(string)
				return &envelope{Data: node, Scope: entityScope("node", &entity{ID: e.ID, Name: name}),
					Links: s.nodeLinks(e.ID), Notes: notes, Summary: "Node " + quote(name) + "."}, nil
			},
		},
		{
			name: "beacon_get_node_activity", title: "Node activity history",
			desc: "Hourly hearings of packets originated by a node, over a trailing window.",
			args: with(nodeArgs, arg{name: "range", kind: "string", desc: "Trailing window from 1h to 720h, e.g. 24h or 168h. Default 24h."}),
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				e, env, err := nodeFor(ctx, s, a)
				if e == nil {
					return env, err
				}
				q := url.Values{}
				setStr(a, q, "range", "range")
				raw, err := s.get(ctx, "/nodes/"+e.ID+"/activity", q)
				if err != nil {
					return nil, err
				}
				return respondOne(raw, a, entityScope("node", e), "Hourly originated activity.")
			},
		},
		{
			name: "beacon_get_node_telemetry", title: "Node telemetry history",
			desc: "Battery, temperature, uptime and sensors for a polled node; missing is not zero.",
			args: with(nodeArgs,
				arg{name: "range", kind: "string", enum: []string{"24h", "72h", "168h", "720h"}, desc: "Window. Default 168h."},
				arg{name: "interval", kind: "string", enum: []string{"1h", "6h", "24h"}, desc: "Bucket size. Defaults to fit the range."},
				arg{name: "includeUntrusted", kind: "boolean", desc: "Also include readings from observers with no advert evidence for the node."},
				arg{name: "metric", kind: "string", desc: "Return only this field, e.g. batteryMv, temperatureC or a sensor field such as humidityPct."},
				arg{name: "sensorChannel", kind: "integer", min: 1, max: 255, desc: "Return only this sensor channel."}),
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				e, env, err := nodeFor(ctx, s, a)
				if e == nil {
					return env, err
				}
				q := url.Values{}
				setStr(a, q, "range", "range")
				setStr(a, q, "interval", "interval")
				if v, _ := a.boolean("includeUntrusted"); v {
					q.Set("include", "untrusted")
				}
				metric := a.str("metric")
				if metric != "" && !fieldName.MatchString(metric) {
					return nil, errInvalid("metric must be a field name such as batteryMv or humidityPct.")
				}
				raw, err := s.get(ctx, "/nodes/"+e.ID+"/telemetry", q)
				if err != nil {
					return nil, err
				}
				env, err = respondOne(raw, a, entityScope("node", e), "Telemetry history.")
				if err != nil || (metric == "" && !a.has("sensorChannel")) {
					return env, err
				}
				data, found := pickTelemetry(env.Data, metric, a.integer("sensorChannel", 0))
				env.Data = data
				if metric != "" {
					env.Scope["metric"] = metric
				}
				if a.has("sensorChannel") {
					env.Scope["sensorChannel"] = a.integer("sensorChannel", 0)
				}
				if !found {
					env.Notes = append(env.Notes, "No reading in this window carried that field or channel. That means not reported, not zero.")
				}
				return env, nil
			},
		},
		{
			name: "beacon_list_node_packets", title: "Packets from a node",
			desc: "Recent observations of packets originated by a node, newest first.",
			args: with(nodeArgs, argLimit, argCursor),
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				e, env, err := nodeFor(ctx, s, a)
				if e == nil {
					return env, err
				}
				q := url.Values{"limit": {strconv.Itoa(a.limit())}}
				if err := applyCursor(a, q); err != nil {
					return nil, err
				}
				raw, err := s.get(ctx, "/nodes/"+e.ID+"/observations", q)
				if err != nil {
					return nil, err
				}
				return respondList(raw, a, entityScope("node", e), "observation(s)")
			},
		},
		{
			name: "beacon_get_polling_status", title: "Polling status of a node",
			desc: "Assigned poller, standbys, foreign pollers and targets; read-only status.",
			args: nodeArgs,
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				e, env, err := nodeFor(ctx, s, a)
				if e == nil {
					return env, err
				}
				out := map[string]any{}
				for key, path := range map[string]string{"polledBy": "/polling", "polls": "/poller"} {
					raw, err := s.get(ctx, "/nodes/"+e.ID+path, nil)
					if err != nil {
						return nil, err
					}
					sh, err := shape(raw, a.detailed())
					if err != nil {
						return nil, err
					}
					out[key] = sh.value
				}
				return &envelope{Data: out, Scope: entityScope("node", e), Notes: []string{untrustedNote},
					Summary: "Polling status. polled=true means a reading was stored at some point, not that polling works now."}, nil
			},
		},
		{
			name: "beacon_list_latest_telemetry", title: "Latest telemetry of polled nodes",
			desc: "Latest battery and temperature readings of polled nodes in an area.",
			args: with(areaArgs, argLimit, argDetail),
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				q, scope := url.Values{}, map[string]any{}
				if err := area(a, q, scope); err != nil {
					return nil, err
				}
				if err := s.validateAreaQuery(ctx, q); err != nil {
					return nil, err
				}
				scope["effectiveQuery"] = q
				raw, err := s.get(ctx, "/nodes/telemetry/latest", q)
				if err != nil {
					return nil, err
				}
				sh, err := shape(raw, a.detailed())
				if err != nil {
					return nil, err
				}
				m, _ := sh.value.(map[string]any)
				items, page := truncateList(m["items"], a.limit())
				env := &envelope{Data: items, Page: page, Scope: scope, Notes: []string{untrustedNote},
					Summary: strconv.Itoa(count(items)) + " polled node(s)."}
				if page != nil {
					env.Summary = strconv.Itoa(count(m["items"])) + " polled node(s); showing the first " + strconv.Itoa(a.limit()) + ". Narrow the area to see the rest."
				}
				return env, nil
			},
		},
		typedTool(&tool{
			name: "beacon_search_observers", title: "Search observers",
			desc: "Browse observers by area, status, type, broker, name or scope; status is last reported.",
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				q, scope := url.Values{"limit": {strconv.Itoa(a.limit())}}, map[string]any{}
				if err := area(a, q, scope); err != nil {
					return nil, err
				}
				if err := applyCursor(a, q); err != nil {
					return nil, err
				}
				for _, n := range []string{"name", "status", "type", "broker", "scope"} {
					setStr(a, q, n, n)
				}
				if err := s.validateAreaQuery(ctx, q); err != nil {
					return nil, err
				}
				scope["effectiveQuery"] = q
				raw, err := s.get(ctx, "/observers", q)
				if err != nil {
					return nil, err
				}
				env, err := respondList(raw, a, scope, "observer(s)")
				if err != nil {
					return nil, err
				}
				if want, _ := a.boolean("includeTypeFacets"); want {
					s.addObserverTypeFacets(ctx, env, q)
				}
				return env, nil
			},
		}, searchObserversInput.arguments,
			argLimit,
			arg{name: "status", enum: []string{"online", "offline"}},),
		{
			name: "beacon_get_observer", title: "Get an observer",
			desc: "Observer identity, area, status, radio settings, firmware, brokers, battery and uptime.",
			args: observerArgs,
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				e, env, err := observerFor(ctx, s, a)
				if e == nil {
					return env, err
				}
				raw, err := s.get(ctx, "/observers/"+e.ID, nil)
				if err != nil {
					return nil, err
				}
				env, err = respondOne(raw, a, entityScope("observer", e), "Observer details. status is as last reported.")
				if err != nil {
					return nil, err
				}
				if _, err := entityDetail(env.Data, e.ID); err != nil {
					return nil, err
				}
				return env, nil
			},
		},
		{
			name: "beacon_get_observer_activity", title: "Observer activity history",
			desc: "Observer heard-activity history for a trailing window.",
			args: with(observerArgs,
				arg{name: "range", kind: "string", desc: "Trailing window up to 720h, e.g. 24h. Default 24h. At most 48h when interval is under 1h."},
				arg{name: "interval", kind: "string", enum: []string{"5m", "15m", "1h", "6h", "24h"}, desc: "Bucket size. Default 15m."},
				argUntil),
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				e, env, err := observerFor(ctx, s, a)
				if e == nil {
					return env, err
				}
				q := url.Values{}
				setStr(a, q, "range", "range")
				setStr(a, q, "interval", "interval")
				if v := a.str("until"); v != "" {
					ms, err := parseWhen("until", v, time.Now())
					if err != nil {
						return nil, err
					}
					q.Set("until", strconv.FormatInt(ms, 10))
				}
				raw, err := s.get(ctx, "/observers/"+e.ID+"/activity", q)
				if err != nil {
					return nil, err
				}
				return respondOne(raw, a, entityScope("observer", e), "Heard-activity history.")
			},
		},
		{
			name: "beacon_get_observer_telemetry", title: "Observer telemetry history",
			desc: "Observer battery, uptime, airtime and noise floor; readings can be stale or partial.",
			args: with(observerArgs,
				arg{name: "range", kind: "string", desc: "Trailing window, e.g. 24h or 168h. Default 24h."},
				arg{name: "interval", kind: "string", enum: []string{"1h", "6h", "24h"}, desc: "1h (default) returns stored snapshots; 6h and 24h return buckets."}),
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				e, env, err := observerFor(ctx, s, a)
				if e == nil {
					return env, err
				}
				q := url.Values{}
				setStr(a, q, "range", "range")
				setStr(a, q, "interval", "interval")
				raw, err := s.get(ctx, "/observers/"+e.ID+"/telemetry", q)
				if err != nil {
					return nil, err
				}
				sh, err := shape(raw, a.detailed())
				if err != nil {
					return nil, err
				}
				// Snapshots can run to thousands of rows; keep the newest.
				data := sh.value
				notes := []string{}
				if m, ok := data.(map[string]any); ok {
					for _, key := range []string{"points", "items"} {
						if list, ok := m[key].([]any); ok && len(list) > 200 {
							m[key] = list[len(list)-200:]
							notes = append(notes, "Only the newest 200 of "+strconv.Itoa(len(list))+" points are shown. Use a shorter range or a larger interval for the rest.")
						}
					}
				}
				return &envelope{Data: data, Scope: entityScope("observer", e), Notes: notes, Summary: "Telemetry history."}, nil
			},
		},
		{
			name: "beacon_diagnose_node", title: "Diagnose a node",
			desc: "Node details, activity (24h/7d), polling and latest hourly telemetry for diagnosis.",
			args: with(areaArgs, argNode, arg{name: "range", kind: "string", enum: []string{"24h", "168h"}, desc: "Activity window. Default 24h."}),
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				e, env, err := nodeFor(ctx, s, a)
				if e == nil {
					return env, err
				}
				out := map[string]any{}
				notes := []string{untrustedNote}
				rng := a.str("range")
				if rng == "" {
					rng = "24h"
				}
				parts := []struct {
					key, path string
					q         url.Values
					must      bool
				}{
					{"node", "", nil, true},
					{"activity", "/activity", url.Values{"range": {rng}}, false},
					{"polling", "/polling", nil, false},
					{"telemetry", "/telemetry", url.Values{"range": {"24h"}}, false},
				}
				for _, p := range parts {
					raw, err := s.get(ctx, "/nodes/"+e.ID+p.path, p.q)
					if err != nil {
						if p.must {
							return nil, err
						}
						notes = append(notes, p.key+" is unavailable; absence is not evidence of zero activity or no polling.")
						continue
					}
					sh, err := shape(raw, false)
					if err != nil {
						if p.must {
							return nil, err
						}
						notes = append(notes, p.key+" returned unreadable data and was omitted.")
						continue
					}
					if p.must {
						if _, err := entityDetail(sh.value, e.ID); err != nil {
							return nil, err
						}
					} else if sh.value == nil {
						notes = append(notes, p.key+" returned no data.")
						continue
					}
					out[p.key] = trimDiagnosis(p.key, sh.value)
				}
				node, _ := out["node"].(map[string]any)
				name, _ := node["name"].(string)
				return &envelope{Data: out, Scope: entityScope("node", &entity{ID: e.ID, Name: name}), Links: s.nodeLinks(e.ID), Notes: notes,
					Summary: "Health snapshot for " + quote(name) + ". Compare lastSeen and the activity summary with the current time to judge whether it is up."}, nil
			},
		},
	}
}

// trimDiagnosis keeps a composite answer small: summaries over series, a few neighbors, the latest telemetry hour.
func trimDiagnosis(key string, v any) any {
	m, ok := v.(map[string]any)
	if !ok {
		return v
	}
	switch key {
	case "node":
		if list, ok := m["neighbors"].([]any); ok && len(list) > 5 {
			m["neighbors"] = list[:5]
			m["neighborsShown"] = 5
		}
	case "activity":
		delete(m, "points")
	case "telemetry":
		if list, ok := m["points"].([]any); ok && len(list) > 0 {
			// Points are hourly buckets: averages over the hour, t is the hour's start.
			m["latestHour"] = list[len(list)-1]
			m["hoursWithReadings"] = len(list)
			delete(m, "points")
		}
	}
	return m
}

func setStr(a args, q url.Values, argName, param string) {
	if v := a.str(argName); v != "" {
		q.Set(param, v)
	}
}
