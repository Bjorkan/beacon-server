// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/MeshCore-Beacon/beacon-server/internal/iatadb"
)

var countryCode = regexp.MustCompile(`^[A-Z]{2}$`)

func searchFold(v string) string {
	return strings.ToLower(strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, norm.NFD.String(strings.TrimSpace(v))))
}

// rowContains reports whether any of the named string fields contains text, ignoring case.
func rowContains(row map[string]any, text string, keys ...string) bool {
	for _, k := range keys {
		if v, _ := row[k].(string); v != "" && strings.Contains(searchFold(v), text) {
			return true
		}
	}
	return false
}

// maxAreas bounds the area list. A server that imports a full airport catalogue has several hundred.
const maxAreas = 1000

func networkTools() []*tool {
	return []*tool{
		{
			name: "beacon_get_server_info", title: "Server info",
			desc: "Server version, features, units and effective MCP limits.",
			args: []arg{argDetail},
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				raw, err := s.get(ctx, "/info", nil)
				if err != nil {
					return nil, err
				}
				sh, err := shape(raw, a.detailed())
				if err != nil {
					return nil, err
				}
				names := make([]string, 0, len(s.tools))
				for _, t := range s.tools {
					names = append(names, t.name)
				}
				return &envelope{Summary: "Beacon server " + s.version + ", read-only access.", Data: map[string]any{
					"server": sh.value,
					"mcp": map[string]any{
						"access":                 "read-only public data; no accounts, no writes",
						"defaultLimit":           defaultLimit,
						"maxLimit":               maxLimit,
						"lookupsPerCall":         callMaxReads,
						"callTimeoutSecs":        int(callDeadline / time.Second),
						"requestsPerMinute":      s.rpmFor(budgetFrom(ctx).caller),
						"maxConcurrent":          s.cfg.MaxConcurrent,
						"maxConcurrentPerClient": s.cfg.MaxConcurrentPerClient,
						"progressEnabled":        s.cfg.Progress,
						"rateLimitUnit":          "HTTP requests plus upstream reads",
						"operations":             len(s.ops),
						"tools":                  names,
						"liveSubscription":       s.subscriptionsOn(),
					},
				}}, nil
			},
		},
		{
			name: "beacon_list_areas", title: "List areas",
			desc: "Discover IATA codes, names, geography and regions; filter by country or search.",
			args: []arg{
				{name: "country", kind: "string", desc: "Only IATA codes in this country: ISO 3166-1 two-letter code, e.g. CA or US."},
				{name: "search", kind: "string", desc: "Only IATA codes or regions whose code, slug or name contains this text."},
				argDetail},
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				country, search := strings.ToUpper(a.str("country")), searchFold(a.str("search"))
				if country != "" && !countryCode.MatchString(country) {
					return nil, errInvalid("country must be a two-letter ISO code such as CA.")
				}
				scope := map[string]any{}
				if country != "" {
					scope["country"] = country
				}
				if search != "" {
					scope["search"] = search
				}
				out := map[string]any{}
				var notes []string
				for _, key := range []string{"iatas", "regions"} {
					raw, err := s.get(ctx, "/"+key, nil)
					if err != nil {
						return nil, err
					}
					sh, err := shape(raw, a.detailed())
					if err != nil {
						return nil, err
					}
					rows, _ := sh.value.([]any)
					kept := make([]any, 0, len(rows))
					for _, r := range rows {
						row, ok := r.(map[string]any)
						if !ok {
							continue
						}
						if key == "iatas" {
							code, _ := row["iata"].(string)
							// The airport table ships with the server; an unknown code just has no country.
							if e, ok := iatadb.Lookup(strings.ToUpper(code)); ok {
								row["country"], row["continent"] = e.Country, e.Continent
								row["geographySource"] = "airport_catalogue"
							} else if strings.EqualFold(code, "STO") {
								// Stockholm metropolitan code is not an individual airport.
								row["country"], row["continent"] = "SE", "EU"
								row["geographySource"] = "metropolitan_code"
							}
							if country != "" && row["country"] != country {
								continue
							}
						} else if country != "" {
							// Regions span codes and have no single country.
							continue
						}
						if search != "" && !rowContains(row, search, "iata", "displayName", "slug", "name") {
							continue
						}
						kept = append(kept, row)
					}
					list, page := truncateList(any(kept), maxAreas)
					if page != nil {
						notes = append(notes, "Only the first "+strconv.Itoa(maxAreas)+" of "+strconv.Itoa(len(kept))+" "+key+" are listed. Filter with country or search.")
					}
					out[key] = list
				}
				if count(out["iatas"])+count(out["regions"]) == 0 {
					return &envelope{Status: "not_found", Scope: scope, Summary: "No area matches. Call beacon_list_areas without filters to see them all."}, nil
				}
				return &envelope{Data: out, Scope: scope, Notes: notes,
					Summary: strconv.Itoa(count(out["iatas"])) + " IATA area(s) and " + strconv.Itoa(count(out["regions"])) + " region(s). country and continent describe the code's reference geography, not where traffic was heard."}, nil
			},
		},
		{
			name: "beacon_get_network_overview", title: "Network overview",
			desc: "24 rolled hours of activity, historical node types and payload mix in one snapshot.",
			args: with(areaArgs, argDetail),
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				q, scope := url.Values{}, map[string]any{}
				if err := area(a, q, scope); err != nil {
					return nil, err
				}
				if err := s.validateAreaQuery(ctx, q); err != nil {
					return nil, err
				}
				q.Set("includeBreakdown", "true")
				scope["effectiveQuery"] = q
				raw, err := s.get(ctx, "/stats/overview", q)
				if err != nil {
					return nil, err
				}
				sh, err := shape(raw, a.detailed())
				if err != nil {
					return nil, err
				}
				overview, ok := sh.value.(map[string]any)
				breakdown, _ := overview["breakdown"].(map[string]any)
				payload, payloadOK := breakdown["payloadTypes"].([]any)
				nodes, nodesOK := breakdown["nodeTypes"].([]any)
				revision, revisionOK := breakdown["revision"].(json.Number)
				if !ok || !payloadOK || !nodesOK || !revisionOK {
					return nil, &callError{Code: codeInternal, Message: "The server did not return a consistent overview snapshot."}
				}
				if err := pinPayloadStart(url.Values{}, overview); err != nil {
					return nil, err
				}
				delete(overview, "breakdown")
				out := map[string]any{"overview": overview, "payloadTypes": payload, "nodeTypes": nodes}
				addOverviewQuality(out)
				quality := out["quality"].(map[string]any)
				quality["sharedSnapshot"] = true
				quality["snapshotRevision"] = revision
				quality["windowAlignment"] = "same_complete_hours"
				quality["payloadWindow"] = map[string]any{"since": overview["since"], "until": overview["until"]}
				quality["payloadTotalComparison"] = "same_snapshot"
				summary := fmt.Sprintf("Last 24 requested rolled hours; %d hours included. Packet counts sum hourly distinct hashes; observations count each hearing. Node types use historical area associations.", int(jsonNum(overview["windowHours"])))
				notes := []string{"Overview and payload breakdown use the same complete hours and database snapshot. Node types have no time filter."}
				if quality["payloadTotalMatchesOverview"] == false {
					notes = append(notes, "Payload observation total differs from overview despite the shared snapshot; the underlying rollups may be inconsistent.")
				}
				return &envelope{Data: out, Scope: scope, Summary: summary, Notes: notes}, nil
			},
		},
		{
			name: "beacon_get_rankings", title: "Rankings",
			desc: "Rank nodes, observers, chat senders, advertisers or clock drift by metric.",
			args: with(areaArgs,
				arg{name: "metric", kind: "string", required: true,
					enum: []string{"nodes", "observers", "talkers", "advertisers_flood", "advertisers_direct", "clock_drift"},
					desc: "nodes: by advert hearings (default last 7d). observers: by observations (24h). talkers: by decrypted channel messages (24h). advertisers_flood / advertisers_direct: by advert packets sent (24h). clock_drift: repeaters and room servers whose clock is off, worst first; no since filter."},
				argSince, argLimit, argDetail),
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				q, scope := url.Values{"limit": {strconv.Itoa(a.limit())}}, map[string]any{"metric": a.str("metric")}
				if err := area(a, q, scope); err != nil {
					return nil, err
				}
				path := map[string]string{
					"nodes": "/stats/top-nodes", "observers": "/stats/top-observers", "talkers": "/stats/top-talkers",
					"advertisers_flood": "/stats/top-advertisers", "advertisers_direct": "/stats/top-advertisers",
					"clock_drift": "/stats/clock-drift",
				}[a.str("metric")]
				switch a.str("metric") {
				case "advertisers_flood":
					q.Set("sort", "flood")
				case "advertisers_direct":
					q.Set("sort", "direct")
				}
				if a.str("metric") != "clock_drift" {
					if err := window(a, q, scope, 0, false); err != nil {
						return nil, err
					}
				} else if a.has("since") {
					return nil, errInvalid("clock_drift takes no time window.")
				}
				if err := s.validateAreaQuery(ctx, q); err != nil {
					return nil, err
				}
				raw, err := s.get(ctx, path, q)
				if err != nil {
					return nil, err
				}
				return respondList(raw, a, scope, "row(s)")
			},
		},
		{
			name: "beacon_get_stats_series", title: "Activity over time",
			desc: "Hourly or UTC daily network activity; whole hours, roughly 90 days of retained rollups.",
			args: with(areaArgs, argSince, argUntil, argDetail,
				arg{name: "interval", kind: "string", enum: []string{"1h", "24h"}, desc: "Hourly (default) or UTC calendar-day buckets. Daily packet totals sum hourly distinct hashes; observer-hours are not distinct observers."},
				arg{name: "includeSeries", kind: "boolean", desc: "False returns only window summary and completeness metadata, without time buckets. Default true."}),
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				return statWindow(ctx, s, a, "/stats/series", "Hourly activity.")
			},
		},
		{
			name: "beacon_get_reception_stats", title: "Reception statistics",
			desc: "Signal: SNR/RSSI distributions and hourly trends. Paths: hop counts and hash widths.",
			args: with(areaArgs,
				arg{name: "kind", kind: "string", required: true, enum: []string{"signal", "paths"}, desc: "signal or paths."},
				argSince, argUntil, argDetail),
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				return statWindow(ctx, s, a, "/stats/"+a.str("kind"), "Reception statistics ("+a.str("kind")+").")
			},
		},
		{
			name: "beacon_get_network_breakdown", title: "Network breakdown",
			desc: "Counts by payload, node type, radio preset, scope or hourly IATA observations.",
			args: with(areaArgs,
				arg{name: "by", kind: "string", required: true,
					enum: []string{"payload_type", "node_type", "radio_preset", "scope", "hourly_observations"},
					desc: "What to split by. node_type and radio_preset do not accept since."},
				argSince, argLimit, argDetail,
				arg{name: "includeEmpty", kind: "boolean", desc: "Scope breakdown only: include scopes with no packets (default false)."},
				arg{name: "includeHourly", kind: "boolean", desc: "Scope breakdown only: include hourly buckets (default false)."},
				arg{name: "sort", kind: "string", enum: []string{"packetCount", "name"}, desc: "Scope breakdown only: descending packet count (default) or name."}),
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				q, scope := url.Values{}, map[string]any{"by": a.str("by")}
				if err := area(a, q, scope); err != nil {
					return nil, err
				}
				by := a.str("by")
				if by != "scope" && (a.has("includeEmpty") || a.has("includeHourly") || a.has("sort")) {
					return nil, errInvalid("includeEmpty, includeHourly and sort are for scope breakdown only.")
				}
				path := map[string]string{
					"payload_type": "/stats/payload-breakdown", "node_type": "/stats/node-types", "radio_preset": "/stats/radio-presets",
					"scope": "/stats/scopes", "hourly_observations": "/stats/observations",
				}[by]
				if by == "node_type" || by == "radio_preset" {
					if a.has("since") {
						return nil, errInvalid("%s takes no time window.", by)
					}
				} else if err := window(a, q, scope, 0, false); err != nil {
					return nil, err
				}
				if err := s.validateAreaQuery(ctx, q); err != nil {
					return nil, err
				}
				scope["effectiveQuery"] = q
				raw, err := s.get(ctx, path, q)
				if err != nil {
					return nil, err
				}
				if !a.has("limit") {
					a["limit"] = maxLimit
				}
				if by == "scope" {
					return scopeBreakdown(raw, a, scope)
				}
				return respondList(raw, a, scope, "row(s)")
			},
		},
		{
			name: "beacon_compare_observers", title: "Compare two observers",
			desc: "Compare flood packets heard by both observers, or missed by either, in the same window.",
			args: with(areaArgs,
				arg{name: "observerA", kind: "string", required: true, desc: "First observer: UUID or display name."},
				arg{name: "observerB", kind: "string", required: true, desc: "Second observer: UUID or display name."},
				argSince, argUntil, argDetail),
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				q, scope := url.Values{}, map[string]any{}
				if err := area(a, q, scope); err != nil {
					return nil, err
				}
				if err := window(a, q, scope, 24*time.Hour, true); err != nil {
					return nil, err
				}
				if err := s.validateAreaQuery(ctx, q); err != nil {
					return nil, err
				}
				for _, side := range []string{"observerA", "observerB"} {
					e, env, err := s.resolveObserver(ctx, a.str(side), nil)
					if e == nil {
						return choiceWithResolved(env, side, scope), err
					}
					q.Set(side, e.ID)
					scope[side] = e.ID
				}
				if scope["observerA"] == scope["observerB"] {
					return nil, errInvalid("observerA and observerB must be distinct.")
				}
				scope["effectiveQuery"] = q
				raw, err := s.get(ctx, "/stats/observer-comparison", q)
				if err != nil {
					return nil, err
				}
				return respondOne(raw, a, scope, "Observer comparison. A packet one side missed says nothing about why.")
			},
		},
	}
}

// statWindow answers the stats reads that need both ends of a time window; since defaults to 24h ago.
func cloneQuery(q url.Values) url.Values {
	copy := make(url.Values, len(q))
	for k, values := range q {
		copy[k] = append([]string(nil), values...)
	}
	return copy
}

func statWindow(ctx context.Context, s *service, a args, path, summary string) (*envelope, error) {
	q, scope := url.Values{}, map[string]any{}
	if err := area(a, q, scope); err != nil {
		return nil, err
	}
	if err := window(a, q, scope, 24*time.Hour, true); err != nil {
		return nil, err
	}
	if err := s.validateAreaQuery(ctx, q); err != nil {
		return nil, err
	}
	scope["effectiveQuery"] = q
	raw, err := s.get(ctx, path, q)
	if err != nil {
		return nil, err
	}
	env, err := respondOne(raw, a, scope, summary)
	if err != nil {
		return nil, err
	}
	if path == "/stats/series" {
		addSeriesCoverage(env)
		if err := compactStatsSeries(env, a); err != nil {
			return nil, err
		}
	}
	return env, nil
}

// scopeBreakdown prioritizes traffic before limiting the result; inventory mode can retain empty scopes.
func scopeBreakdown(raw []byte, a args, scope map[string]any) (*envelope, error) {
	sh, err := shape(raw, a.detailed())
	if err != nil {
		return nil, err
	}
	rows, ok := sh.value.([]any)
	if !ok {
		return nil, &callError{Code: codeInternal, Message: "Scope breakdown returned an invalid inventory."}
	}
	empty, _ := a.boolean("includeEmpty")
	hourly, _ := a.boolean("includeHourly")
	order := a.str("sort")
	if order == "" {
		order = "packetCount"
	}
	kept := make([]any, 0, len(rows))
	counts := map[string]int64{}
	for _, v := range rows {
		row, ok := v.(map[string]any)
		name, _ := row["name"].(string)
		number, _ := row["packetCount"].(json.Number)
		n, err := number.Int64()
		_, duplicate := counts[name]
		if !ok || name == "" || err != nil || n < 0 || duplicate {
			return nil, &callError{Code: codeInternal, Message: "Scope breakdown returned an invalid or duplicate scope row."}
		}
		counts[name] = n
		if !empty && n == 0 {
			continue
		}
		if !hourly {
			delete(row, "hourly")
		}
		kept = append(kept, row)
	}
	sort.SliceStable(kept, func(i, j int) bool {
		x, y := kept[i].(map[string]any), kept[j].(map[string]any)
		xn, _ := x["name"].(string)
		yn, _ := y["name"].(string)
		if order == "packetCount" && counts[xn] != counts[yn] {
			return counts[xn] > counts[yn]
		}
		return xn < yn
	})
	data, page := truncateList(kept, a.limit())
	n, total := count(data), len(kept)
	if page == nil {
		page = &pageInfo{ReturnedCount: &n}
	}
	// The scopes endpoint returns its whole matching inventory before our filter.
	page.TotalCount = &total
	scope["includeEmpty"], scope["includeHourly"], scope["sort"], scope["limit"] = empty, hourly, order, a.limit()
	env := &envelope{Data: data, Page: page, Scope: scope, Summary: fmt.Sprintf("%d scope(s) of %d matching scopes. Packet counts are observed traffic, not geographic coverage.", n, total)}
	if page.Truncated {
		env.Summary += " Result truncated; increase the limit or narrow the area."
	}
	if sh.userText {
		env.Notes = []string{untrustedNote}
	}
	return env, nil
}
