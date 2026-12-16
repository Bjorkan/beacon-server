-- Copyright 2026 Beacon Contributors
-- SPDX-License-Identifier: AGPL-3.0-or-later

-- Coordinate default ID allocations with short replay-watermark reads.
-- Shared locks are compatible: ordinary ingest transactions do not serialize.
-- A reader never waits for the exclusive lock; it retries if writers are active.
CREATE OR REPLACE FUNCTION beacon_mcp_replay_nextval(seq regclass, rel regclass)
RETURNS bigint
LANGUAGE plpgsql VOLATILE AS $$
BEGIN
    PERFORM pg_catalog.pg_advisory_xact_lock_shared(1296257106, rel::oid::integer);
    RETURN pg_catalog.nextval(seq);
END;
$$;

ALTER TABLE packet_observations ALTER COLUMN id SET DEFAULT
    beacon_mcp_replay_nextval('packet_observations_id_seq'::regclass, 'packet_observations'::regclass);
ALTER TABLE channel_messages ALTER COLUMN id SET DEFAULT
    beacon_mcp_replay_nextval('channel_messages_id_seq'::regclass, 'channel_messages'::regclass);
