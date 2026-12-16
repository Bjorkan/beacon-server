// Copyright 2026 Beacon Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package db

import (
	"context"
	"errors"
	"testing"

	"github.com/MeshCore-Beacon/beacon-server/internal/api"
	"github.com/jackc/pgx/v5"
)

func TestMCPReplayWatermarkPostgres(t *testing.T) {
	f := newPsFixture(t)
	h1, h2 := f.psPacket(10), f.psPacket(11)
	var channel int32
	if err := f.pool.QueryRow(f.ctx, "INSERT INTO channels(channel_hash,key_fingerprint,name,is_hashtag,key_known) VALUES ('\\x11','\\x01020304','#fixture',true,true) RETURNING id").Scan(&channel); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		stream api.ReplayStream
		insert string
		args   func([]byte) []any
	}{
		{api.ReplayObservations, "INSERT INTO packet_observations(packet_hash,observer_id,iata,heard_at,path_length_byte,hash_size,hop_count) VALUES($1,$2,'AAA',now(),0,1,0) RETURNING id", func(hash []byte) []any { return []any{hash, psObserver(1)} }},
		{api.ReplayMessages, "INSERT INTO channel_messages(packet_hash,channel_id,sender_name,content,sent_at) VALUES($1,$2,'fixture','message',now()) RETURNING id", func(hash []byte) []any { return []any{hash, channel} }},
	} {
		t.Run(string(tc.stream), func(t *testing.T) {
			tx, err := f.pool.Begin(f.ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback(context.Background()) //nolint:errcheck
			var low, high int64
			if err := tx.QueryRow(f.ctx, tc.insert, tc.args(h1)...).Scan(&low); err != nil {
				t.Fatal(err)
			}
			if err := f.pool.QueryRow(f.ctx, tc.insert, tc.args(h2)...).Scan(&high); err != nil {
				t.Fatal(err)
			}
			if high <= low {
				t.Fatalf("allocation order: low=%d high=%d", low, high)
			}
			if _, err := f.store.GetReplayWatermark(f.ctx, tc.stream); !errors.Is(err, api.ErrReplayBusy) {
				t.Fatalf("watermark passed an uncommitted allocation: %v", err)
			}
			if err := tx.Commit(f.ctx); err != nil {
				t.Fatal(err)
			}
			watermark, err := f.store.GetReplayWatermark(f.ctx, tc.stream)
			if err != nil || watermark != high {
				t.Fatalf("settled watermark=%d, want %d, err=%v", watermark, high, err)
			}
			// The production API store uses a PlanRouter, not a direct pool.
			router := &PlanRouter{legacy: wrapPool(f.pool, "fixture"), custom: wrapPool(f.pool, "fixture"), cached: wrapPool(f.pool, "fixture")}
			router = newPlanRouter(router.legacy, router.custom, router.cached, "single", nil, nil)
			apiStore := New(router, nil, 0, 0)
			if got, err := apiStore.GetReplayWatermark(f.ctx, tc.stream); err != nil || got != high {
				t.Fatalf("router watermark=%d, want %d, err=%v", got, high, err)
			}
			// A later aborted allocation is not an acknowledged replay frontier.
			tx2, err := f.pool.BeginTx(f.ctx, pgx.TxOptions{})
			if err != nil {
				t.Fatal(err)
			}
			defer tx2.Rollback(context.Background()) //nolint:errcheck
			if _, err := tx2.Exec(f.ctx, "SELECT pg_advisory_xact_lock_shared($1::integer, $2::text::regclass::oid::integer)", replayLockNamespace, map[api.ReplayStream]string{api.ReplayObservations: "packet_observations", api.ReplayMessages: "channel_messages"}[tc.stream]); err != nil {
				t.Fatal(err)
			}
			if err := tx2.Rollback(f.ctx); err != nil {
				t.Fatal(err)
			}
			if got, err := f.store.GetReplayWatermark(f.ctx, tc.stream); err != nil || got != high {
				t.Fatalf("watermark after rollback=%d, err=%v", got, err)
			}
		})
	}
}
