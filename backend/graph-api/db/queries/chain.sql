-- name: ListPrevTransfers :many
SELECT t.event_id, t.from_account_id, t.to_account_id, e.occurred_at, t.amount
FROM transfers t
JOIN events e ON e.event_id = t.event_id
WHERE t.to_account_id = sqlc.arg(account_id)
  AND t.amount BETWEEN sqlc.arg(min_amount) AND sqlc.arg(max_amount)
  AND e.occurred_at BETWEEN sqlc.arg(window_start) AND sqlc.arg(window_end)
  AND NOT EXISTS (
    SELECT 1
    FROM group_events ge
             JOIN groups g ON g.id = ge.group_id
    WHERE ge.event_id = t.event_id
      AND g.scheme = 'chain'
      AND g.is_frozen
);

-- name: ListNextTransfers :many
SELECT t.event_id, t.from_account_id, t.to_account_id, e.occurred_at, t.amount
FROM transfers t
         JOIN events e ON e.event_id = t.event_id
WHERE t.from_account_id = sqlc.arg(account_id)
  AND t.amount BETWEEN sqlc.arg(min_amount) AND sqlc.arg(max_amount)
  AND e.occurred_at BETWEEN sqlc.arg(window_start) AND sqlc.arg(window_end)
  AND NOT EXISTS (
    SELECT 1
    FROM group_events ge
             JOIN groups g ON g.id = ge.group_id
    WHERE ge.event_id = t.event_id
      AND g.scheme = 'chain'
      AND g.is_frozen
);

-- name: ListOpenGroups :many
SELECT g.id,
       g.detected_at,
       array_agg(ge.event_id ORDER BY ge.event_id)::text[] AS event_ids
FROM groups g
         JOIN group_events ge ON ge.group_id = g.id
WHERE g.scheme = 'chain'
  AND NOT g.is_frozen
  AND g.id IN (
    SELECT ge_match.group_id
    FROM group_events ge_match
    WHERE ge_match.event_id = ANY(sqlc.arg(event_ids)::text[])
)
  AND NOT EXISTS (
    SELECT 1
    FROM group_events ge_extra
    WHERE ge_extra.group_id = g.id
      AND NOT (ge_extra.event_id = ANY(sqlc.arg(event_ids)::text[]))
)
GROUP BY g.id, g.detected_at;