-- name: FindOpenAddressGroups :many
SELECT DISTINCT g.id
FROM groups g
JOIN group_events ge ON ge.group_id = g.id
JOIN login_events l ON l.event_id = ge.event_id
WHERE g.scheme = 'address'
  AND NOT g.is_frozen
  AND l.address_id = sqlc.arg(address_id)
LIMIT 2;

-- name: ListRecentAccountAddresses :many
SELECT DISTINCT l.address_id
FROM login_events l
JOIN events e ON e.event_id = l.event_id
WHERE l.account_id = sqlc.arg(account_id)
  AND e.occurred_at BETWEEN sqlc.arg(window_start) AND sqlc.arg(window_end)
  AND NOT EXISTS (
      SELECT 1
      FROM group_events ge
      JOIN groups g ON g.id = ge.group_id
      WHERE ge.event_id = e.event_id
        AND g.scheme = 'address'
        AND g.is_frozen
  )
ORDER BY l.address_id;

-- name: ListAddressLogins :many
SELECT e.event_id, e.occurred_at, l.account_id, a.client_id, l.device_id
FROM login_events l
JOIN events e ON e.event_id = l.event_id
JOIN accounts a ON a.id = l.account_id
WHERE l.address_id = sqlc.arg(address_id)
  AND e.occurred_at BETWEEN sqlc.arg(window_start) AND sqlc.arg(window_end)
  AND NOT EXISTS (
      SELECT 1
      FROM group_events ge
      JOIN groups g ON g.id = ge.group_id
      WHERE ge.event_id = e.event_id
        AND g.scheme = 'address'
        AND g.is_frozen
  );

-- name: ListOpenAddressGroupLogins :many
SELECT e.event_id, e.occurred_at, l.account_id, a.client_id, l.device_id
FROM groups g
JOIN group_events ge ON ge.group_id = g.id
JOIN events e ON e.event_id = ge.event_id
JOIN login_events l ON l.event_id = ge.event_id
JOIN accounts a ON a.id = l.account_id
WHERE g.scheme = 'address'
  AND NOT g.is_frozen
  AND l.address_id = sqlc.arg(address_id);

-- name: ListAddressTransfers :many
SELECT e.event_id, e.occurred_at, t.from_account_id, t.to_account_id
FROM transfers t
JOIN events e ON e.event_id = t.event_id
WHERE t.from_account_id = ANY (sqlc.arg(from_account_ids)::text[])
  AND e.occurred_at BETWEEN sqlc.arg(window_start) AND sqlc.arg(window_end)
  AND NOT EXISTS (
      SELECT 1
      FROM group_events ge
      JOIN groups g ON g.id = ge.group_id
      WHERE ge.event_id = e.event_id
        AND g.scheme = 'address'
        AND g.is_frozen
  );

-- name: GetAddressGroupFacts :one
SELECT count(*)::int AS clients_count,
       COALESCE((
           SELECT count(DISTINCT l2.device_id)::int
           FROM group_events ge2
           JOIN login_events l2 ON l2.event_id = ge2.event_id
           WHERE ge2.group_id = sqlc.arg(group_id)
       ), 0)::int AS devices_count,
       COALESCE(FLOOR(EXTRACT(EPOCH FROM (max(first_at) - min(first_at))))::bigint / 60, 0)::int AS burst_minutes
FROM (
    SELECT min(e.occurred_at) AS first_at
    FROM group_events ge
    JOIN login_events l ON l.event_id = ge.event_id
    JOIN events e ON e.event_id = l.event_id
    JOIN accounts a ON a.id = l.account_id
    WHERE ge.group_id = sqlc.arg(group_id)
    GROUP BY a.client_id
) client_firsts;
