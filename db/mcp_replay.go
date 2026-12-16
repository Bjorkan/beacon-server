// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package db

import (
	"context"
	"time"

	sqlc "github.com/MeshCore-Beacon/beacon-server/db/sqlc"
	"github.com/MeshCore-Beacon/beacon-server/internal/api"
	"github.com/jackc/pgx/v5"
)

const replayLockNamespace int32 = 1296257106

// GetReplayWatermark returns the highest retained, committed insertion ID
// while no default ID allocation transaction is in flight. It is not a
// retention guarantee, nor a guarantee for manually assigned IDs or sequences
// that have been reset. Never advance to an uncommitted sequence allocation.
func (s *Store) GetReplayWatermark(ctx context.Context, stream api.ReplayStream) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	switch db := s.dbtx.(type) {
	case *PlanRouter:
		return db.replayWatermark(ctx, stream)
	case interface {
		BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error)
	}:
		tx, err := db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted, AccessMode: pgx.ReadOnly})
		if err != nil {
			return 0, err
		}
		defer func() {
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), endTxTimeout)
			defer cancel()
			_ = tx.Rollback(cleanup)
		}()
		return readReplayWatermark(ctx, tx, stream)
	default:
		return 0, api.ErrReplayUnavailable
	}
}

func (r *PlanRouter) replayWatermark(ctx context.Context, stream api.ReplayStream) (int64, error) {
	st, err := r.begin(ctx, "-- name: MCPReplayWatermark :one", nil)
	if err != nil {
		return 0, err
	}
	defer st.end(nil)
	st.inTx = true
	if _, err := st.conn.Exec(st.ctx, "BEGIN ISOLATION LEVEL READ COMMITTED READ ONLY", pgx.QueryExecModeSimpleProtocol); err != nil {
		return 0, err
	}
	return readReplayWatermark(st.ctx, st.conn, stream)
}

func readReplayWatermark(ctx context.Context, db sqlc.DBTX, stream api.ReplayStream) (int64, error) {
	var table, sequence string
	switch stream {
	case api.ReplayObservations:
		table, sequence = "packet_observations", "packet_observations_id_seq"
	case api.ReplayMessages:
		table, sequence = "channel_messages", "channel_messages_id_seq"
	default:
		return 0, api.ErrReplayUnavailable
	}
	var ready bool
	err := db.QueryRow(ctx, `SELECT NOT pg_is_in_recovery()
  AND EXISTS (SELECT 1 FROM pg_sequence WHERE seqrelid = $2::text::regclass
              AND seqcache = 1 AND seqincrement = 1 AND NOT seqcycle)
  AND EXISTS (SELECT 1 FROM pg_attrdef d JOIN pg_attribute a
              ON a.attrelid = d.adrelid AND a.attnum = d.adnum
              WHERE d.adrelid = $1::text::regclass AND a.attname = 'id'
              AND pg_get_expr(d.adbin, d.adrelid) LIKE '%beacon_mcp_replay_nextval(%')`,
		pgx.QueryExecModeCacheDescribe, table, sequence).Scan(&ready)
	if err != nil {
		return 0, err
	}
	if !ready {
		return 0, api.ErrReplayUnavailable
	}
	var locked bool
	if err := db.QueryRow(ctx, "SELECT pg_try_advisory_xact_lock($1::integer, $2::text::regclass::oid::integer)",
		pgx.QueryExecModeCacheDescribe, replayLockNamespace, table).Scan(&locked); err != nil {
		return 0, err
	}
	if !locked {
		return 0, api.ErrReplayBusy
	}
	// A separate READ COMMITTED statement sees all transactions that released
	// their locks before we acquired ours. MAX uses the primary key index.
	var last int64
	if err := db.QueryRow(ctx, "SELECT COALESCE(max(id), 0) FROM "+table, pgx.QueryExecModeCacheDescribe).Scan(&last); err != nil {
		return 0, err
	}
	return last, nil
}
