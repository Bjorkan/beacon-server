// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package mcp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

const choiceTTL = 10 * time.Minute

// choiceSigner authenticates stateless elicitation receipts. Receipts bind a
// choice to the tool, original validated arguments and presented candidate IDs.
// They do not grant any access to data and are invalidated on server restart.
type choiceSigner struct {
	key [32]byte
}

type choiceReceipt struct {
	Tool      string   `json:"tool"`
	Target    string   `json:"target"`
	Arguments [32]byte `json:"arguments"`
	IDs       []string `json:"ids"`
	Expires   int64    `json:"expires"`
}

func newChoiceSigner() (*choiceSigner, error) {
	s := &choiceSigner{}
	_, err := rand.Read(s.key[:])
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (s *choiceSigner) mac(body []byte) []byte {
	h := hmac.New(sha256.New, s.key[:])
	h.Write(body)
	return h.Sum(nil)
}

func (s *choiceSigner) seal(tool, target string, arguments []byte, ids []string, now time.Time) (string, error) {
	if s == nil || tool == "" || target == "" || len(ids) < 2 || len(ids) > 5 {
		return "", errors.New("invalid choice receipt")
	}
	r := choiceReceipt{Tool: tool, Target: target, Arguments: sha256.Sum256(arguments), IDs: ids, Expires: now.Add(choiceTTL).Unix()}
	body, err := json.Marshal(r)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(body) + "." + base64.RawURLEncoding.EncodeToString(s.mac(body)), nil
}

func (s *choiceSigner) open(token, tool string, arguments []byte, id string, now time.Time) (string, error) {
	invalid := errors.New("invalid or expired choice receipt")
	if s == nil || len(token) > 4096 {
		return "", invalid
	}
	encoded, signature, ok := strings.Cut(token, ".")
	if !ok {
		return "", invalid
	}
	body, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return "", invalid
	}
	mac, err := base64.RawURLEncoding.DecodeString(signature)
	if err != nil || !hmac.Equal(mac, s.mac(body)) {
		return "", invalid
	}
	var r choiceReceipt
	if json.Unmarshal(body, &r) != nil || r.Tool != tool || r.Target == "" ||
		r.Arguments != sha256.Sum256(arguments) || now.Unix() >= r.Expires ||
		!slices.Contains(r.IDs, id) {
		return "", invalid
	}
	return r.Target, nil
}
