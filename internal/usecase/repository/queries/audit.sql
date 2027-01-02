
-- name: CreateAuditLog :exec
INSERT INTO audit_logs (
    partner_id, user_id, action, resource, resource_id,
    old_value, new_value, ip_address, actor_name, actor_email
)
VALUES (
    sqlc.narg(partner_id)::int,
    sqlc.narg(user_id)::int,
    sqlc.arg(action)::varchar(80),
    sqlc.arg(resource)::varchar(50),
    sqlc.narg(resource_id)::int,
    sqlc.narg(old_value)::text::jsonb,
    sqlc.narg(new_value)::text::jsonb,
    sqlc.narg(ip_address)::varchar(45),
    sqlc.narg(actor_name)::varchar(150),
    sqlc.narg(actor_email)::varchar(255)
);

-- name: CountAuditLogs :one
SELECT COUNT(*)
FROM audit_logs
WHERE (sqlc.arg(include_all)::bool OR partner_id = sqlc.narg(partner_id)::int)
  AND (sqlc.narg(search)::text IS NULL
       OR actor_name ILIKE '%' || sqlc.narg(search)::text || '%'
       OR actor_email ILIKE '%' || sqlc.narg(search)::text || '%')
  AND (sqlc.narg(action)::text IS NULL OR action = sqlc.narg(action)::text)
  AND (sqlc.narg(resource)::text IS NULL OR resource = sqlc.narg(resource)::text)
  AND (sqlc.narg(date_from)::timestamptz IS NULL
       OR created_at >= sqlc.narg(date_from)::timestamptz)
  AND (sqlc.narg(created_before)::timestamptz IS NULL
       OR created_at < sqlc.narg(created_before)::timestamptz);

-- name: ListAuditLogs :many
SELECT id, partner_id, user_id, action, resource, resource_id,
    COALESCE(old_value::text, 'null') AS old_value,
    COALESCE(new_value::text, 'null') AS new_value,
    ip_address, actor_name, actor_email, created_at
FROM audit_logs
WHERE (sqlc.arg(include_all)::bool OR partner_id = sqlc.narg(partner_id)::int)
  AND (sqlc.narg(search)::text IS NULL
       OR actor_name ILIKE '%' || sqlc.narg(search)::text || '%'
       OR actor_email ILIKE '%' || sqlc.narg(search)::text || '%')
  AND (sqlc.narg(action)::text IS NULL OR action = sqlc.narg(action)::text)
  AND (sqlc.narg(resource)::text IS NULL OR resource = sqlc.narg(resource)::text)
  AND (sqlc.narg(date_from)::timestamptz IS NULL
       OR created_at >= sqlc.narg(date_from)::timestamptz)
  AND (sqlc.narg(created_before)::timestamptz IS NULL
       OR created_at < sqlc.narg(created_before)::timestamptz)
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(page_limit)::int
OFFSET sqlc.arg(page_offset)::int;