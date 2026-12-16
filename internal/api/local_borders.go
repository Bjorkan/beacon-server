// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package api

import (
	"context"
	"slices"
	"time"

	"github.com/MeshCore-Beacon/beacon-server/internal/borders"
	"github.com/google/uuid"
)

// WithLocalBorders annotates node responses after cache reads. Historical rows
// use the current boundaries without extra SQL or cached-policy drift.
// Cached values are copied; the decorator never changes its inner reader's data.
func WithLocalBorders(reader Reader, local *borders.Live) Reader {
	if local == nil {
		return reader
	}
	return &localBorderReader{Reader: reader, local: local}
}

type localBorderReader struct {
	Reader
	local *borders.Live
}

func (r *localBorderReader) ListNodes(ctx context.Context, nodeType int16, iatas []string, paths, traces, poller *bool, pubkey []byte, prefix, name, scope string, cursor int64, pageCursor *NodeCursor, limit int32, neighbors bool) (NodePage, error) {
	page, err := r.Reader.ListNodes(ctx, nodeType, iatas, paths, traces, poller, pubkey, prefix, name, scope, cursor, pageCursor, limit, neighbors)
	if err != nil {
		return page, err
	}
	return r.markForeign(page), nil
}

func (r *localBorderReader) ListNodesSorted(ctx context.Context, nodeType int16, iatas []string, paths, traces, poller *bool, pubkey []byte, prefix, name, scope string, sort NodeSort, pageCursor *NodeSortCursor, limit int32, neighbors bool) (NodePage, error) {
	page, err := r.Reader.ListNodesSorted(ctx, nodeType, iatas, paths, traces, poller, pubkey, prefix, name, scope, sort, pageCursor, limit, neighbors)
	if err != nil {
		return page, err
	}
	return r.markForeign(page), nil
}

func (r *localBorderReader) markForeign(page NodePage) NodePage {
	page.Items = slices.Clone(page.Items)
	for i := range page.Items {
		node := &page.Items[i]
		node.PossiblyForeign = r.local.PossiblyForeign(node.NodeType, node.Latitude, node.Longitude)
	}
	return page
}

func (r *localBorderReader) GetNode(ctx context.Context, id uuid.UUID) (*Node, error) {
	node, err := r.Reader.GetNode(ctx, id)
	if err != nil || node == nil {
		return node, err
	}
	copy := *node
	copy.PossiblyForeign = r.local.PossiblyForeign(node.NodeType, node.Latitude, node.Longitude)
	return &copy, nil
}

func (r *localBorderReader) GetReplayWatermark(ctx context.Context, stream ReplayStream) (int64, error) {
	if reader, ok := r.Reader.(interface {
		GetReplayWatermark(context.Context, ReplayStream) (int64, error)
	}); ok {
		return reader.GetReplayWatermark(ctx, stream)
	}
	return 0, ErrReplayUnavailable
}

func (r *localBorderReader) GetStatsOverviewSnapshot(ctx context.Context, iatas []string) (*StatsOverview, error) {
	if reader, ok := r.Reader.(interface {
		GetStatsOverviewSnapshot(context.Context, []string) (*StatsOverview, error)
	}); ok {
		return reader.GetStatsOverviewSnapshot(ctx, iatas)
	}
	return nil, ErrReplayUnavailable
}

func (r *localBorderReader) SearchPacketsByHashPrefixPage(ctx context.Context, lo, hi []byte, payloadTypes, routeTypes []int16, iatas, scopes []string, since, until time.Time, cursor int64, pageCursor *PacketCursor, limit int32) (PacketPage, error) {
	if reader, ok := r.Reader.(interface {
		SearchPacketsByHashPrefixPage(context.Context, []byte, []byte, []int16, []int16, []string, []string, time.Time, time.Time, int64, *PacketCursor, int32) (PacketPage, error)
	}); ok {
		return reader.SearchPacketsByHashPrefixPage(ctx, lo, hi, payloadTypes, routeTypes, iatas, scopes, since, until, cursor, pageCursor, limit)
	}
	if pageCursor != nil {
		return PacketPage{}, ErrReplayUnavailable
	}
	page, err := r.Reader.SearchPacketsByHashPrefix(ctx, lo, hi, payloadTypes, routeTypes, iatas, scopes, since, until, cursor, limit)
	return PacketPage{Page: page}, err
}
