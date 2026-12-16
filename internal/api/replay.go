// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package api

import "errors"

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
