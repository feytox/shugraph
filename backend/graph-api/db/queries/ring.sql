-- name: ListOpenRingGroupTransfers :many
SELECT g.id AS group_id,
       ARRAY(SELECT m.account_id FROM group_members m WHERE m.group_id = g.id)::text[] AS account_ids,
       rt.round_number, e.event_id, e.occurred_at, t.from_account_id, t.to_account_id, t.amount
FROM groups g
JOIN group_members sender ON sender.group_id = g.id AND sender.account_id = sqlc.arg(from_account_id)
JOIN group_members receiver ON receiver.group_id = g.id AND receiver.account_id = sqlc.arg(to_account_id)
JOIN ring_round_transfers rt ON rt.group_id = g.id
JOIN events e ON e.event_id = rt.event_id
JOIN transfers t ON t.event_id = rt.event_id
WHERE g.scheme = 'ring'
  AND NOT g.is_frozen
ORDER BY g.id, rt.round_number, rt.position;

-- name: AddRingRound :exec
INSERT INTO ring_round_transfers (group_id, event_id, round_number, position)
SELECT sqlc.arg(group_id)::uuid,
       round_event.event_id,
       (SELECT COALESCE(max(rt.round_number), 0) + 1 FROM ring_round_transfers rt WHERE rt.group_id = sqlc.arg(group_id)::uuid),
       round_event.position
FROM unnest(sqlc.arg(event_ids)::text[]) WITH ORDINALITY AS round_event (event_id, position);

-- name: ListRingTransfersAround :many
WITH RECURSIVE available AS NOT MATERIALIZED (
    SELECT e.event_id, e.occurred_at, t.from_account_id, t.to_account_id, t.amount
    FROM transfers t
    JOIN events e ON e.event_id = t.event_id
    WHERE e.occurred_at BETWEEN sqlc.arg(window_start) AND sqlc.arg(window_end)
      AND NOT EXISTS (
          SELECT 1
          FROM group_events ge
          JOIN groups g ON g.id = ge.group_id
          WHERE ge.event_id = e.event_id
            AND g.scheme = 'ring'
            AND g.is_frozen
      )
),
forward AS (
    SELECT sqlc.arg(to_account_id)::text AS account_id, 0 AS hops
    UNION
    SELECT a.to_account_id, f.hops + 1
    FROM forward f
    JOIN available a ON a.from_account_id = f.account_id
    WHERE f.hops < sqlc.arg(max_hops)::int
),
backward AS (
    SELECT sqlc.arg(from_account_id)::text AS account_id, 0 AS hops
    UNION
    SELECT a.from_account_id, b.hops + 1
    FROM backward b
    JOIN available a ON a.to_account_id = b.account_id
    WHERE b.hops < sqlc.arg(max_hops)::int
),
ring_accounts AS (
    SELECT f.account_id
    FROM forward f
    JOIN backward b ON b.account_id = f.account_id
    GROUP BY f.account_id
    HAVING min(f.hops) + min(b.hops) <= sqlc.arg(max_hops)::int
)
SELECT a.event_id, a.occurred_at, a.from_account_id, a.to_account_id, a.amount
FROM available a
WHERE a.from_account_id IN (SELECT account_id FROM ring_accounts)
  AND a.to_account_id IN (SELECT account_id FROM ring_accounts);
