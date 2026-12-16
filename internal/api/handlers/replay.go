// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handlers

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/MeshCore-Beacon/beacon-server/internal/api"
)

// The internal MCP request opts into safe replay. Legacy HTTP requests keep
// their array shape and behavior, and never acquire a replay lock.
func replayWatermark(w http.ResponseWriter, r *http.Request, reader api.Reader, stream api.ReplayStream) (*int64, bool) {
	switch r.Header.Get("X-Beacon-Safe-Replay") {
	case "":
		return nil, true
	case "true":
	default:
		respondError(w, http.StatusBadRequest, "invalid replay mode")
		return nil, false
	}
	safe, ok := reader.(interface {
		GetReplayWatermark(context.Context, api.ReplayStream) (int64, error)
	})
	if !ok {
		respondError(w, http.StatusServiceUnavailable, "safe replay is unavailable")
		return nil, false
	}
	id, err := safe.GetReplayWatermark(r.Context(), stream)
	switch {
	case errors.Is(err, api.ErrReplayBusy):
		w.Header().Set("Retry-After", "1")
		respondError(w, http.StatusServiceUnavailable, "replay insertions are still in flight; retry without advancing the checkpoint")
		return nil, false
	case errors.Is(err, api.ErrReplayUnavailable):
		respondError(w, http.StatusServiceUnavailable, "safe replay is unavailable on this database")
		return nil, false
	case err != nil:
		respondReaderError(w, err, "safe replay is unavailable")
		return nil, false
	case id < 0:
		respondError(w, http.StatusInternalServerError, "invalid replay watermark")
		return nil, false
	}
	return &id, true
}

func setReplayWatermark(w http.ResponseWriter, watermark int64) {
	w.Header().Set(api.ReplayWatermarkHeader, strconv.FormatInt(watermark, 10))
}
