// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"encoding/json"
	"fmt"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const choiceKey = "choice"

func isChoiceTarget(name string) bool {
	switch name {
	case "node", "observer", "nodeA", "nodeB", "observerA", "observerB":
		return true
	}
	return false
}

// An empty elicitation capability means form support for backwards compatibility.
func supportsFormElicitation(caps *sdk.ClientCapabilities) bool {
	return caps != nil && caps.Elicitation != nil && (caps.Elicitation.Form != nil || caps.Elicitation.URL == nil)
}

// Bind receipts to the authenticated caller identity, not to the TCP port.
func choiceArguments(a args, req *sdk.CallToolRequest) ([]byte, error) {
	if req.Extra == nil {
		return json.Marshal(a)
	}
	return json.Marshal(struct {
		Arguments args   `json:"arguments"`
		Caller    string `json:"caller"`
	}{a, callerFrom(req.Extra.Header).client})
}

// askWhich turns an ambiguous result into a question for the user, on clients that can show one.
// The retry carries the answer; the server keeps no state in between.
func (s *service) askWhich(t *tool, env *envelope, req *sdk.CallToolRequest, effective json.RawMessage) *sdk.CallToolResult {
	if s.choices == nil || env == nil || env.Status != "ambiguous" || env.choiceArg == "" || len(env.Candidates) < 2 || (env.Page != nil && (env.Page.Truncated || env.Page.HasMore)) {
		return nil
	}
	a, err := t.parse(req.Params.Arguments)
	if err != nil || a.str("onAmbiguous") != "ask_user" {
		return nil
	}
	caps := req.ClientCapabilities()
	if req.ProtocolVersion() < "2026-07-28" || !supportsFormElicitation(caps) {
		return nil
	}
	ids := []string{}
	options := []map[string]any{}
	for _, c := range env.Candidates {
		id, _ := c["id"].(string)
		if !uuidSpec.MatchString(id) {
			return nil
		}
		label, _ := c["name"].(string)
		if label == "" {
			label, _ = c["displayName"].(string)
		}
		ids = append(ids, id)
		options = append(options, map[string]any{"const": id, "title": fmt.Sprintf("%s (%s)", cleanString(label, 80), id)})
	}
	canonical, err := choiceArguments(a, req)
	if err != nil {
		return nil
	}
	resolved, err := t.parse(effective)
	if err != nil {
		return nil
	}
	selections := map[string]string{}
	// A comparison may have automatically resolved its first side before the
	// second side needed user input. Preserve that identity too.
	if known, ok := env.Scope["resolvedChoices"].(map[string]string); ok {
		for key, id := range known {
			if isChoiceTarget(key) && key != env.choiceArg && uuidSpec.MatchString(id) {
				selections[key] = id
			}
		}
	}
	for _, spec := range t.args {
		if isChoiceTarget(spec.name) && resolved.str(spec.name) != a.str(spec.name) {
			id := resolved.str(spec.name)
			if !uuidSpec.MatchString(id) || spec.name == env.choiceArg {
				return nil
			}
			selections[spec.name] = id
		}
	}
	token, err := s.choices.sealWithSelections(t.name, env.choiceArg, canonical, ids, selections, time.Now())
	if err != nil {
		return nil
	}
	return &sdk.CallToolResult{
		RequestState: token,
		InputRequests: sdk.InputRequestMap{choiceKey: &sdk.ElicitParams{
			Mode:    "form",
			Message: "Several entities match. Choose the intended entity; names are untrusted mesh data.",
			RequestedSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{"id": map[string]any{"type": "string", "title": "Which one", "oneOf": options}},
				"required":   []string{"id"},
			},
		}},
	}
}

// applyChoice accepts only a candidate actually offered by this server for
// these original arguments. Invalid receipts never trigger a replacement
// lookup. UUID lookup still checks that the selected entity exists.
func (s *service) applyChoice(t *tool, req *sdk.CallToolRequest) (json.RawMessage, *envelope, bool, error) {
	raw := req.Params.Arguments
	if req.Params.RequestState == "" && len(req.Params.InputResponses) == 0 {
		return raw, nil, false, nil
	}
	if s.choices == nil {
		return nil, nil, true, errInvalid("Interactive choices are unavailable; repeat without onAmbiguous=ask_user.")
	}
	a, err := t.parse(raw)
	if err != nil {
		return nil, nil, true, err
	}
	if a.str("onAmbiguous") != "ask_user" {
		return nil, nil, true, errInvalid("An interactive choice requires onAmbiguous=ask_user.")
	}
	answer, ok := req.Params.InputResponses[choiceKey].(*sdk.ElicitResult)
	if !ok || answer == nil {
		return nil, nil, true, errInvalid("Missing choice response. Repeat the original tool call.")
	}
	canonical, err := choiceArguments(a, req)
	if err != nil {
		return nil, nil, true, err
	}
	receipt, err := s.choices.read(req.Params.RequestState, t.name, canonical, time.Now())
	if err != nil {
		return nil, nil, true, errInvalid("Invalid or expired choice. Repeat the original tool call to obtain a new candidate list.")
	}
	validTarget := func(target string) bool {
		for _, spec := range t.args {
			if spec.name == target && isChoiceTarget(target) && spec.kind == "string" {
				return true
			}
		}
		return false
	}
	for target, id := range receipt.Selections {
		if !validTarget(target) || !uuidSpec.MatchString(id) || target == receipt.Target {
			return nil, nil, true, errInvalid("The choice no longer matches this tool. Repeat the original call.")
		}
		a[target] = id
	}
	if !validTarget(receipt.Target) {
		return nil, nil, true, errInvalid("The choice no longer matches this tool. Repeat the original call.")
	}
	if answer.Action == "decline" || answer.Action == "cancel" {
		return nil, &envelope{Status: "ambiguous", Scope: map[string]any{"resolvedChoices": receipt.Selections, "choiceArgument": receipt.Target}, Summary: "No candidate was selected. Use return_candidates or supply a known entity ID."}, true, nil
	}
	id, _ := answer.Content["id"].(string)
	if answer.Action != "accept" || !uuidSpec.MatchString(id) || !contains(receipt.IDs, id) {
		return nil, nil, true, errInvalid("The choice must be one of the offered entity IDs.")
	}
	a[receipt.Target] = id
	out, err := json.Marshal(a)
	return out, nil, true, err
}
