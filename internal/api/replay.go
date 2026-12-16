// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package api

import (
	"context"
	"errors"
)

type ReplayStream string

const (
	ReplayObservations ReplayStream = "observations"
	ReplayMessages     ReplayStream = "messages"
)

const ReplayWatermarkHeader = "X-Beacon-Replay-Watermark"

var (
	ErrReplayBusy        = errors.New("replay insertions are still in flight")
	ErrReplayUnavailable = errors.New("safe replay is unavailable")
)

type safeReplayKey struct{}

// WithSafeReplay is an in-process signal, not a caller-controlled HTTP header.
func WithSafeReplay(ctx context.Context) context.Context {
	return context.WithValue(ctx, safeReplayKey{}, true)
}

func SafeReplay(ctx context.Context) bool {
	ok, _ := ctx.Value(safeReplayKey{}).(bool)
	return ok
}
