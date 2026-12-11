-- name: DeleteUnresolvedGroupsInPeriod :execrows
DELETE FROM groups g
WHERE g.status = 'new'
  AND (
      (sqlc.narg(from_time)::timestamptz IS NULL AND sqlc.narg(to_time)::timestamptz IS NULL)
      OR EXISTS (
          SELECT 1
          FROM group_events ge
          JOIN events e ON e.event_id = ge.event_id
          WHERE ge.group_id = g.id
            AND (sqlc.narg(from_time)::timestamptz IS NULL OR e.occurred_at >= sqlc.narg(from_time))
            AND (sqlc.narg(to_time)::timestamptz IS NULL OR e.occurred_at <= sqlc.narg(to_time))
      )
  );

-- name: DeleteUnlinkedEventsInPeriod :execrows
DELETE FROM events e
WHERE (sqlc.narg(from_time)::timestamptz IS NULL OR e.occurred_at >= sqlc.narg(from_time))
  AND (sqlc.narg(to_time)::timestamptz IS NULL OR e.occurred_at <= sqlc.narg(to_time))
  AND NOT EXISTS (
      SELECT 1
      FROM group_events ge
      WHERE ge.event_id = e.event_id
  );

-- name: DeleteAllGroups :execrows
DELETE FROM groups;

-- name: DeleteAllEvents :execrows
DELETE FROM events;

-- name: DeleteAllAccounts :exec
DELETE FROM accounts;

-- name: DeleteAllClients :exec
DELETE FROM clients;

-- name: DeleteAllDevices :exec
DELETE FROM devices;

-- name: DeleteAllNetworkAddresses :exec
DELETE FROM network_addresses;
