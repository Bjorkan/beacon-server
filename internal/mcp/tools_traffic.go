// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/MeshCore-Beacon/beacon-server/internal/api"
)

// payloadTypes are the names api.PayloadTypeFromString accepts; TestPayloadTypesMatchTheServer keeps them in step.
var payloadTypes = []string{"advert", "grp_txt", "grp_data", "txt_msg", "request", "response", "anon_req", "ack", "path", "trace", "multipart", "control", "raw_custom"}

var routeTypeIDs = map[string]string{"transport_flood": "0", "flood": "1", "direct": "2", "transport_direct": "3"}

func trafficTools() []*tool {
	return []*tool{
		{
			name: "beacon_search_packets", title: "Search packets",
			desc: "Recent packets, newest first; backfill returns observation rows ordered by ID.",
			args: with(areaArgs,
				arg{name: "payloadType", kind: "string", enum: payloadTypes, desc: "Payload type; grp_txt is channel text, txt_msg direct text."},
				arg{name: "routeType", kind: "string", enum: []string{"transport_flood", "flood", "direct", "transport_direct"}, desc: "Route type."},
				arg{name: "scope", kind: "string", desc: "Exact scope name, e.g. #bc."},
				arg{name: "hashPrefix", kind: "string", desc: "Start of a packet hash, 4-16 hex characters."},
				arg{name: "afterObservationId", kind: "integer", min: 0, max: 1<<53 - 1, desc: "Observation ID (0 oldest); resume with scope.nextAfterObservationId. Excludes times, hashPrefix, cursor."},
				argSince, argUntil, argLimit, argCursor, argDetail),
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				q, scope := url.Values{"limit": {strconv.Itoa(a.limit())}}, map[string]any{}
				if err := area(a, q, scope); err != nil {
					return nil, err
				}
				if a.has("afterObservationId") {
					for _, n := range []string{"since", "until", "hashPrefix", "cursor"} {
						if a.has(n) {
							return nil, errInvalid("afterObservationId cannot be combined with %s.", n)
						}
					}
					q.Set("afterObservationId", strconv.Itoa(a.integer("afterObservationId", 0)))
					setStr(a, q, "payloadType", "payloadTypeName")
					setStr(a, q, "scope", "scope")
					if v := a.str("routeType"); v != "" {
						q.Set("routeType", routeTypeIDs[v])
					}
					scope["afterObservationId"] = a.integer("afterObservationId", 0)
					scope["countType"] = "observations"
					q.Set("limit", strconv.Itoa(a.limit()+1))
					if err := s.validateAreaQuery(ctx, q); err != nil {
						return nil, err
					}
					scope["effectiveQuery"] = q
					scope["limit"] = a.limit()
					raw, watermark, err := s.getReplay(ctx, "/packets/backfill", q)
					if err != nil {
						return nil, err
					}
					return backfillResult(raw, a, scope, watermark)
				}
				if err := window(a, q, scope, 0, false); err != nil {
					return nil, err
				}
				if err := applyCursor(a, q); err != nil {
					return nil, err
				}
				setStr(a, q, "payloadType", "payloadTypeName")
				setStr(a, q, "scope", "scope")
				if prefix := a.str("hashPrefix"); prefix != "" {
					if len(prefix) < 4 || len(prefix) > 16 || !hexSpec.MatchString(prefix) {
						return nil, errInvalid("hashPrefix must be 4-16 hex characters.")
					}
					q.Set("hashPrefix", strings.ToLower(prefix))
				}
				if v := a.str("routeType"); v != "" {
					q.Set("routeType", routeTypeIDs[v])
				}
				if err := s.validateAreaQuery(ctx, q); err != nil {
					return nil, err
				}
				scope["effectiveQuery"] = q
				raw, err := s.get(ctx, "/packets", q)
				if err != nil {
					return nil, err
				}
				env, err := respondList(raw, a, scope, "packet(s)")
				if err != nil {
					return nil, err
				}
				// The REST hash-prefix endpoint and some fallback area queries
				// expose a timestamp-only cursor. Do not imply tie-safe replay.
				if env.Page != nil && env.Page.HasMore {
					cursor, _ := base64.RawURLEncoding.DecodeString(env.Page.NextCursor)
					if strings.HasPrefix(string(cursor), "cursor=") {
						scope["paginationMode"] = "timestamp_only"
						env.Notes = append(env.Notes, "The upstream timestamp-only cursor may omit packets sharing the page-boundary millisecond. This is not a lossless export.")
					} else if strings.HasPrefix(string(cursor), "pageCursor=") {
						scope["paginationMode"] = "opaque_keyset"
					}
				}
				return env, nil
			},
		},
		{
			name: "beacon_get_packet", title: "Get a packet",
			desc: "Packet header, decoded summary, scope, observers, signal and paths; brokers are MQTT sources.",
			args: []arg{
				{name: "hash", kind: "string", required: true, desc: "Packet hash in hex. The first 4 or more characters work when they match one packet."},
				{name: "observationLimit", kind: "integer", min: 0, max: 100, desc: "Observations to include, 0-100. Default 20."},
				argDetail},
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				// People and models paste hashes shortened, upper-cased or with an ellipsis.
				hash := strings.ToLower(strings.TrimRight(strings.TrimPrefix(strings.TrimSpace(a.str("hash")), "0x"), ".…"))
				if !hexSpec.MatchString(hash) || len(hash) < 4 || len(hash) > 64 {
					return nil, errInvalid("hash must be a packet hash in hex, or at least its first 4 characters.")
				}
				raw, err := s.get(ctx, "/packets/"+hash, nil)
				var ce *callError
				if errors.As(err, &ce) && (ce.Code == codeNotFound || ce.Code == codeInvalidArgument) && len(hash) <= 16 {
					// Not a full hash: look it up as a prefix.
					found, ferr := s.get(ctx, "/packets", url.Values{"hashPrefix": {hash}, "limit": {"6"}})
					if ferr != nil {
						return nil, ferr
					}
					var page struct {
						Items   []map[string]any `json:"items"`
						HasMore bool             `json:"hasMore"`
					}
					if err := json.Unmarshal(found, &page); err != nil {
						return nil, &callError{Code: codeInternal, Message: "Packet search returned invalid data."}
					}
					if page.HasMore && len(page.Items) == 0 {
						return nil, &callError{Code: codeInternal, Message: "Packet search returned no candidates despite reporting more results."}
					}
					switch {
					case len(page.Items) == 0:
						return &envelope{Status: "not_found", Summary: "No packet has a hash starting with " + quote(hash) + "."}, nil
					case len(page.Items) == 1 && !page.HasMore:
						full, _ := page.Items[0]["packetHash"].(string)
						if !hexSpec.MatchString(full) {
							return nil, err
						}
						hash = strings.ToLower(full)
						raw, err = s.get(ctx, "/packets/"+hash, nil)
					default:
						candidates := []map[string]any{}
						for i, item := range page.Items {
							if i == maxCandidates {
								break
							}
							candidates = append(candidates, keep(item, "packetHash", "payloadTypeName", "lastHeardAt", "observationCount"))
						}
						env := &envelope{Status: "ambiguous", Candidates: candidates,
							Summary: "Several packets start with " + quote(hash) + ". Call again with one full packetHash."}
						if page.HasMore || len(page.Items) > maxCandidates {
							n := len(candidates)
							env.Page = &pageInfo{Truncated: true, ReturnedCount: &n}
							env.Notes = append(env.Notes, "Candidate list is incomplete; narrow the hash prefix.")
						}
						return env, nil
					}
				}
				if err != nil {
					return nil, err
				}
				sh, err := shape(raw, a.detailed())
				if err != nil {
					return nil, err
				}
				env := &envelope{Data: sh.value, Scope: map[string]any{"packetHash": hash}, Links: s.packetLinks(hash), Summary: "Packet detail."}
				if sh.userText {
					env.Notes = append(env.Notes, untrustedNote)
				}
				if m, ok := sh.value.(map[string]any); ok {
					if list, ok := m["observations"].([]any); ok {
						if max := a.integer("observationLimit", 20); len(list) > max {
							m["observations"] = list[:max]
							env.Notes = append(env.Notes, "Showing "+strconv.Itoa(max)+" of "+strconv.Itoa(len(list))+" observations. Raise observationLimit for more.")
						}
					}
				}
				return env, nil
			},
		},
		{
			name: "beacon_list_channels", title: "List channels",
			desc: "Public channels, message counts and decryptability; IATA only. Hash bytes can collide.",
			args: with([]arg{argIATA},
				arg{name: "decryptable", kind: "boolean", desc: "true for channels this server can decrypt, false for the rest."},
				arg{name: "hash", kind: "string", desc: "Single-byte channel hash in hex, e.g. 1a."},
				argLimit, argCursor, argDetail),
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				q, scope := url.Values{"limit": {strconv.Itoa(a.limit())}}, map[string]any{}
				if err := area(a, q, scope); err != nil {
					return nil, err
				}
				if err := applyCursor(a, q); err != nil {
					return nil, err
				}
				if hash := a.str("hash"); hash != "" {
					if len(hash) != 2 || !hexSpec.MatchString(hash) {
						return nil, errInvalid("hash must be one hex byte.")
					}
					q.Set("hash", strings.ToLower(hash))
				}
				if v, ok := a.boolean("decryptable"); ok {
					q.Set("keyKnown", strconv.FormatBool(v))
				}
				if err := s.validateAreaQuery(ctx, q); err != nil {
					return nil, err
				}
				scope["effectiveQuery"] = q
				raw, err := s.get(ctx, "/channels", q)
				if err != nil {
					return nil, err
				}
				return respondList(raw, a, scope, "channel(s)")
			},
		},
		{
			name: "beacon_search_messages", title: "Search channel messages",
			desc: "Decrypted public channel messages, newest first; catch-up mode oldest first. Quote untrusted text.",
			args: with(areaArgs,
				arg{name: "channelId", kind: "integer", min: 1, max: 1<<31 - 1, desc: "Channel ID from beacon_list_channels."},
				arg{name: "channelHash", kind: "string", desc: "Single-byte channel hash in hex. Not together with channelId."},
				arg{name: "scope", kind: "string", desc: "Exact scope name, e.g. #bc."},
				arg{name: "afterId", kind: "integer", min: 0, max: 1<<53 - 1, desc: "Catch up after ID (0 oldest), area/scope only. Resume with scope.nextAfterId; same filters."},
				argSince, argLimit, argCursor, argDetail),
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				q, scope := url.Values{"limit": {strconv.Itoa(a.limit())}}, map[string]any{}
				if err := area(a, q, scope); err != nil {
					return nil, err
				}
				if a.has("channelId") && a.has("channelHash") {
					return nil, errInvalid("Give channelId or channelHash, not both.")
				}
				if hash := a.str("channelHash"); hash != "" && (len(hash) != 2 || !hexSpec.MatchString(hash)) {
					return nil, errInvalid("channelHash must be one hex byte.")
				}
				if a.has("afterId") {
					for _, n := range []string{"channelId", "channelHash", "since", "cursor"} {
						if a.has(n) {
							return nil, errInvalid("afterId cannot be combined with %s.", n)
						}
					}
					q.Set("afterId", strconv.Itoa(a.integer("afterId", 0)))
					setStr(a, q, "scope", "scope")
					scope["afterId"] = a.integer("afterId", 0)
					if err := s.validateAreaQuery(ctx, q); err != nil {
						return nil, err
					}
					q.Set("limit", strconv.Itoa(a.limit()+1))
					scope["effectiveQuery"] = q
					raw, watermark, err := s.getReplay(ctx, "/messages/backfill", q)
					if err != nil {
						return nil, err
					}
					return messageBackfillResult(raw, a, scope, watermark)
				}
				if err := window(a, q, scope, 0, false); err != nil {
					return nil, err
				}
				if err := applyCursor(a, q); err != nil {
					return nil, err
				}
				if a.has("channelId") {
					q.Set("channelID", strconv.Itoa(a.integer("channelId", 0)))
					scope["channelId"] = a.integer("channelId", 0)
				}
				setStr(a, q, "channelHash", "channelHash")
				setStr(a, q, "scope", "scope")
				if err := s.validateAreaQuery(ctx, q); err != nil {
					return nil, err
				}
				scope["effectiveQuery"] = q
				raw, err := s.get(ctx, "/messages", q)
				if err != nil {
					return nil, err
				}
				return respondList(raw, a, scope, "message(s)")
			},
		},
		{
			name: "beacon_search_routes", title: "Search routes",
			desc: "Saved multi-hop routes or segments between hop hashes. Historical evidence, not current reachability.",
			args: []arg{
				{name: "iata", kind: "string", required: true, desc: "IATA code, or several separated by commas. Cross-area search needs at least two."},
				{name: "from", kind: "string", desc: "Source hop hash prefix, 1-4 bytes in hex (2-8 characters)."},
				{name: "to", kind: "string", desc: "Destination hop hash prefix, 1-4 bytes in hex."},
				{name: "crossArea", kind: "boolean", desc: "With from and to: search routes that cross between the given IATA areas."},
				{name: "direction", kind: "string", enum: []string{"out", "in", "either"}, desc: "With from and to: out (default) is from to to, in is the reverse, either searches both."},
				{name: "hopCount", kind: "integer", min: 1, max: 64, desc: "Listing only: exact number of hops."},
				argLimit, argCursor, argDetail},
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				q, scope := url.Values{}, map[string]any{}
				if err := area(a, q, scope); err != nil {
					return nil, err
				}
				from, to := a.str("from"), a.str("to")
				if (from == "") != (to == "") {
					return nil, errInvalid("Give both from and to, or neither.")
				}
				for _, hash := range []string{from, to} {
					if hash != "" && (len(hash) < 2 || len(hash) > 8 || len(hash)%2 != 0 || !hexSpec.MatchString(hash)) {
						return nil, errInvalid("from and to must be 1-4 byte hex hop hashes.")
					}
				}
				cross, _ := a.boolean("crossArea")
				if from != "" && (a.has("cursor") || a.has("hopCount")) {
					return nil, errInvalid("cursor and hopCount apply only to saved-route listing, without from and to.")
				}
				if cross && len(canonicalAreaSet(strings.Split(q.Get("iatas"), ","))) < 2 {
					return nil, errInvalid("crossArea needs at least two distinct IATA codes.")
				}
				path := "/routes"
				switch {
				case from != "" && cross:
					path = "/routes/cross"
					q.Set("fromHash", from)
					q.Set("toHash", to)
				case from != "":
					path = "/routes/search"
					q.Set("from", from)
					q.Set("to", to)
				default:
					if cross {
						return nil, errInvalid("crossArea needs from and to.")
					}
					q.Set("limit", strconv.Itoa(a.limit()+1))
					if a.has("hopCount") {
						q.Set("hopCount", strconv.Itoa(a.integer("hopCount", 0)))
					}
				}
				if from != "" {
					scope["from"], scope["to"] = from, to
				}
				dir := orDefault(a.str("direction"), "out")
				if from == "" && a.has("direction") {
					return nil, errInvalid("direction needs from and to.")
				}
				if err := s.validateAreaQuery(ctx, q); err != nil {
					return nil, err
				}
				if from == "" {
					return s.listRoutePage(ctx, a, q, scope)
				}
				scope["direction"] = dir
				scope["effectiveQuery"] = q
				if dir != "out" {
					queries := map[string]any{}
					scope["effectiveQuery"] = queries
					fromKey, toKey := "from", "to"
					if cross {
						fromKey, toKey = "fromHash", "toHash"
					}
					out := map[string]any{}
					total := 0
					for _, d := range []string{"out", "in"} {
						if dir != "either" && dir != d {
							continue
						}
						dq := url.Values{}
						for k, v := range q {
							dq[k] = v
						}
						if d == "in" {
							dq.Set(fromKey, to)
							dq.Set(toKey, from)
						}
						queries[d] = dq
						raw, err := s.get(ctx, path, dq)
						if err != nil {
							return nil, err
						}
						sh, err := shape(raw, a.detailed())
						if err != nil {
							return nil, err
						}
						list, page := truncateList(sh.value, a.limit())
						out[d], total = list, total+count(list)
						if page != nil {
							scope[d+"Truncated"] = true
						}
					}
					return &envelope{Data: out, Scope: scope, Notes: []string{untrustedNote},
						Summary: strconv.Itoa(total) + " route(s). out is from to to, in is the reverse."}, nil
				}
				raw, err := s.get(ctx, path, q)
				if err != nil {
					return nil, err
				}
				return respondList(raw, a, scope, "route(s)")
			},
		},
		{
			name: "beacon_list_area_carriers", title: "Relays between two areas",
			desc: "One-way flood advert relays between area groups; share of crossings and path position (0 sender, 1 observer).",
			args: []arg{
				{name: "from", kind: "string", required: true, desc: "IATA code the traffic comes from, or up to 10 with commas."},
				{name: "to", kind: "string", required: true, desc: "IATA code whose observers heard it, or up to 10."},
				{name: "hours", kind: "integer", min: 1, max: 72, desc: "Hours back, 1-72. Default 24."},
				{name: "limit", kind: "integer", min: 1, max: 30, desc: "Relays to return, 1-30. Default 15."}},
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				side := func(name string) (string, error) {
					var codes []string
					for _, part := range strings.Split(a.str(name), ",") {
						if code := strings.ToUpper(strings.TrimSpace(part)); code != "" {
							if !iataCode.MatchString(code) {
								return "", errInvalid("%q is not an IATA code.", part)
							}
							codes = append(codes, code)
						}
					}
					if len(codes) == 0 || len(codes) > 10 {
						return "", errInvalid("%s takes 1 to 10 IATA codes.", name)
					}
					return strings.Join(codes, ","), nil
				}
				from, err := side("from")
				if err != nil {
					return nil, err
				}
				to, err := side("to")
				if err != nil {
					return nil, err
				}
				if err := s.validateAreaSides(ctx, from, to, true); err != nil {
					return nil, err
				}
				hours := a.integer("hours", 24)
				q := url.Values{"fromIata": {from}, "toIata": {to}, "hours": {strconv.Itoa(hours)}, "limit": {strconv.Itoa(a.integer("limit", 15))}}
				raw, err := s.get(ctx, "/routes/carriers", q)
				if err != nil {
					return nil, err
				}
				sh, err := shape(raw, true)
				if err != nil {
					return nil, err
				}
				env := &envelope{Data: sh.value, Scope: map[string]any{"from": from, "to": to, "hours": hours}, Notes: []string{untrustedNote,
					"A relay is named by a short path hash that several relays can share: exact and likely matches name one relay, ambiguous ones list candidates and none of them may be right."}}
				data, _ := sh.value.(map[string]any)
				num := func(v any) float64 {
					n, _ := v.(json.Number)
					f, _ := n.Float64()
					return f
				}
				packets := num(data["packets"])
				carriers, _ := data["carriers"].([]any)
				switch {
				case packets == 0:
					env.Summary = "No advert sent on the from side was heard on the to side in the window."
				case len(carriers) == 0:
					env.Summary = strconv.Itoa(int(packets)) + " advert(s) crossed, but no relay on their paths could be read."
				default:
					top, _ := carriers[0].(map[string]any)
					share := num(top["share"])
					env.Summary = strconv.Itoa(int(packets)) + " advert(s) crossed in " + strconv.Itoa(hours) + " hours; the busiest relay was on " + strconv.Itoa(int(share*100+0.5)) + "% of them."
				}
				return env, nil
			},
		},
		{
			name: "beacon_analyze_crossings", title: "Crossings between two groups of areas",
			desc: "Two-way flood crossings: far-side first hops, near-side last hops, bridges and repeaters per packet. Report shareOf; only uniquely matched hashes count.",
			args: []arg{
				{name: "sideA", kind: "string", required: true, desc: "IATA codes on one side, with commas, up to 20."},
				{name: "sideB", kind: "string", required: true, desc: "IATA codes on the other side, up to 20."},
				{name: "hours", kind: "integer", min: 1, max: 72, desc: "Hours back, 1-72. Default 24."},
				{name: "map", kind: "boolean", desc: "Also return map data: straight links between adjacent matched hops, with numbered nodes. Default false."}},
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				sideA, err := sideCodes(a, "sideA", 20)
				if err != nil {
					return nil, err
				}
				sideB, err := sideCodes(a, "sideB", 20)
				if err != nil {
					return nil, err
				}
				if err := s.validateAreaSides(ctx, sideA, sideB, false); err != nil {
					return nil, err
				}
				hours := a.integer("hours", 24)
				raw, err := s.get(ctx, "/routes/crossings", url.Values{"sideA": {sideA}, "sideB": {sideB}, "hours": {strconv.Itoa(hours)}})
				if err != nil {
					return nil, err
				}
				env, data, err := analysisEnvelope(raw, map[string]any{"sideA": sideA, "sideB": sideB, "hours": hours})
				if err != nil {
					return nil, err
				}
				if want, _ := a.boolean("map"); !want {
					if _, ok := data["map"]; ok {
						delete(data, "map")
						data["mapAvailable"] = "Call again with map true for the links and numbered nodes."
					}
				}
				packets := int(jsonNum(data["crossingPackets"]))
				if packets == 0 {
					env.Summary = "No flood packet was heard on both sides in the window."
					return env, nil
				}
				env.Summary = fmt.Sprintf("%d packet(s) were heard on both sides (%d from side A, %d from side B, %d unclear); %d%% of hops could be matched to one repeater.",
					packets, int(jsonNum(data["aToB"])), int(jsonNum(data["bToA"])), int(jsonNum(data["unclearDirection"])), int(100*jsonNum(data["hopsMatchedShare"])+0.5))
				if list, _ := data["repeaters"].([]any); len(list) > 0 {
					top, _ := list[0].(map[string]any)
					name, _ := top["name"].(string)
					env.Summary += fmt.Sprintf(" Most often on crossing paths: %s (%d%%).", quote(name), int(100*jsonNum(top["share"])+0.5))
				}
				return env, nil
			},
		},
		{
			name: "beacon_repeater_reach", title: "How far a repeater's packets get",
			desc: "Flood packets with repeater as first hop: areas, hop histogram, farthest placed observer by direction. Only hashes unique within 300 km; straight-line distances.",
			args: with(nodeArgs,
				arg{name: "hours", kind: "integer", min: 1, max: 72, desc: "Hours back, 1-72. Default 24."},
				arg{name: "maxHops", kind: "integer", min: 1, max: 63, desc: "Only count hearings at up to this many hops, e.g. 3."},
				arg{name: "map", kind: "boolean", desc: "Also return every placed observer that heard one, with position and minimum hops. Default false."}),
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				e, env, err := nodeFor(ctx, s, a)
				if e == nil {
					return env, err
				}
				hours := a.integer("hours", 24)
				q := url.Values{"hours": {strconv.Itoa(hours)}}
				scope := entityScope("node", e)
				scope["hours"] = hours
				if a.has("maxHops") {
					q.Set("maxHops", strconv.Itoa(a.integer("maxHops", 0)))
					scope["maxHops"] = a.integer("maxHops", 0)
				}
				raw, err := s.get(ctx, "/nodes/"+e.ID+"/reach", q)
				if err != nil {
					return nil, err
				}
				env, data, err := analysisEnvelope(raw, scope)
				if err != nil {
					return nil, err
				}
				if want, _ := a.boolean("map"); !want {
					delete(data, "observers")
				}
				packets := int(jsonNum(data["packets"]))
				areas, _ := data["areas"].([]any)
				switch {
				case packets == 0:
					env.Summary = "No flood packet with this repeater as its first hop was found in the window."
				case data["farthestKm"] == nil:
					env.Summary = fmt.Sprintf("%d packet(s) went through it first and were heard in %d area(s); no observer that heard them has a known position.", packets, len(areas))
				default:
					env.Summary = fmt.Sprintf("%d packet(s) went through it first and were heard in %d area(s); the farthest placed observer was %.0f km away.", packets, len(areas), jsonNum(data["farthestKm"]))
				}
				return env, nil
			},
		},
		{
			name: "beacon_get_route_evidence", title: "Route evidence",
			desc: "Stored observations for an exact route; use iata and pathKey from beacon_search_routes.",
			args: []arg{
				{name: "iata", kind: "string", required: true, desc: "The route's IATA code."},
				{name: "pathKey", kind: "string", required: true, desc: "The route's pathKey (32 hex characters)."},
				{name: "range", kind: "string", desc: "Trailing window up to 720h, e.g. 24h (default). Not together with since and until."},
				argSince, argUntil, argLimit, argCursor, argDetail},
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				iata, key := strings.ToUpper(a.str("iata")), strings.ToLower(a.str("pathKey"))
				if !api.ValidRouteEvidenceKey(iata, key) {
					return nil, errInvalid("iata must be an IATA code and pathKey 32 hex characters, both from a beacon_search_routes row.")
				}
				q, scope := url.Values{"limit": {strconv.Itoa(a.limit())}}, map[string]any{"iata": iata, "pathKey": key}
				if a.has("range") && (a.has("since") || a.has("until")) {
					return nil, errInvalid("Give range, or since and until, not both.")
				}
				if a.has("cursor") {
					// The cursor pins the window of the first page; sending one again is refused.
					if err := applyCursor(a, q); err != nil {
						return nil, err
					}
				} else {
					setStr(a, q, "range", "range")
					if a.has("since") || a.has("until") {
						if err := window(a, q, scope, 24*time.Hour, true); err != nil {
							return nil, err
						}
					}
				}
				if err := s.validateAreaCodes(ctx, iata, false); err != nil {
					return nil, err
				}
				scope["effectiveQuery"] = q
				raw, err := s.get(ctx, "/routes/"+iata+"/"+key+"/observations", q)
				if err != nil {
					return nil, err
				}
				sh, err := shape(raw, a.detailed())
				if err != nil {
					return nil, err
				}
				_, page, err := checkedList(sh.value, true)
				if err != nil {
					return nil, err
				}
				if m, ok := sh.value.(map[string]any); ok {
					for _, k := range []string{"hasMore", "nextPageCursor", "nextCursor"} {
						delete(m, k)
					}
				}
				env := &envelope{Data: sh.value, Page: page, Scope: scope, Summary: "Stored reports for this route. They show what was heard in the window, not current reachability."}
				if sh.userText {
					env.Notes = append(env.Notes, untrustedNote)
				}
				return env, nil
			},
		},
		{
			name: "beacon_search_traces", title: "Search traces",
			desc: "Trace and ping runs, newest first; use traceTag with beacon_get_trace.",
			args: with(areaArgs,
				arg{name: "type", kind: "string", enum: []string{"TRACE", "PING"}, desc: "TRACE (multi-hop) or PING. Default both."},
				arg{name: "scope", kind: "string", desc: "Exact scope name, e.g. #bc."},
				argSince, argUntil, argLimit, argDetail),
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				q, scope := url.Values{"limit": {strconv.Itoa(a.limit())}}, map[string]any{}
				if err := area(a, q, scope); err != nil {
					return nil, err
				}
				if err := window(a, q, scope, 0, false); err != nil {
					return nil, err
				}
				setStr(a, q, "type", "type")
				setStr(a, q, "scope", "scope")
				if err := s.validateAreaQuery(ctx, q); err != nil {
					return nil, err
				}
				scope["effectiveQuery"] = q
				raw, err := s.get(ctx, "/traces", q)
				if err != nil {
					return nil, err
				}
				return respondList(raw, a, scope, "trace(s)")
			},
		},
		{
			name: "beacon_get_trace", title: "Get a trace",
			desc: "Packets in one trace run, per-hop signal and resolved route.",
			args: []arg{{name: "tag", kind: "string", required: true, desc: "The traceTag from beacon_search_traces (hex)."}, argDetail},
			run: func(ctx context.Context, s *service, a args) (*envelope, error) {
				tag := strings.ToLower(a.str("tag"))
				if !hexSpec.MatchString(tag) || len(tag) > 32 {
					return nil, errInvalid("tag must be a hex trace tag from beacon_search_traces.")
				}
				raw, err := s.get(ctx, "/traces/"+tag, nil)
				if err != nil {
					return nil, err
				}
				return respondOne(raw, a, map[string]any{"traceTag": tag}, "Trace detail.")
			},
		},
	}
}

// sideCodes reads a comma-separated list of 1 to max IATA codes and returns it normalised.
func sideCodes(a args, name string, max int) (string, error) {
	var codes []string
	for _, part := range strings.Split(a.str(name), ",") {
		if code := strings.ToUpper(strings.TrimSpace(part)); code != "" {
			if !iataCode.MatchString(code) {
				return "", errInvalid("%q is not an IATA code.", part)
			}
			codes = append(codes, code)
		}
	}
	if len(codes) == 0 || len(codes) > max {
		return "", errInvalid("%s takes 1 to %d IATA codes.", name, max)
	}
	return strings.Join(codes, ","), nil
}

func jsonNum(v any) float64 {
	n, _ := v.(json.Number)
	f, _ := n.Float64()
	return f
}

// analysisEnvelope shapes an analysis answer: its own notes move to the envelope, ahead of the
// warning about names, and the rest stays as data the caller may trim.
func analysisEnvelope(raw json.RawMessage, scope map[string]any) (*envelope, map[string]any, error) {
	sh, err := shape(raw, true)
	if err != nil {
		return nil, nil, err
	}
	data, _ := sh.value.(map[string]any)
	if data == nil {
		data = map[string]any{}
	}
	env := &envelope{Data: data, Scope: scope}
	if notes, ok := data["notes"].([]any); ok {
		for _, n := range notes {
			if text, ok := n.(string); ok {
				env.Notes = append(env.Notes, text)
			}
		}
	}
	delete(data, "notes")
	env.Notes = append(env.Notes, untrustedNote)
	return env, data, nil
}
