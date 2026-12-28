-- name: ListAccessibleModules :many
SELECT m.code, m.name, m.app_url::text AS app_url
FROM permission_modules m
WHERE m.app_url IS NOT NULL
  AND (
    EXISTS (SELECT 1 FROM users u WHERE u.id = sqlc.arg(user_id)::int
            AND (u.is_super_admin OR u.admin_module_code = m.code))
    OR EXISTS (
      SELECT 1 FROM users u
      JOIN role_permissions rp ON rp.role_id = u.role_id
      JOIN permissions p ON p.code = rp.permission_code
      WHERE u.id = sqlc.arg(user_id)::int
        AND p.module_code = m.code AND p.status = 'approved')
    OR EXISTS (
      SELECT 1 FROM users u
      JOIN division_permissions dp ON dp.division_id = u.division_id
      JOIN permissions p ON p.code = dp.permission_code
      WHERE u.id = sqlc.arg(user_id)::int
        AND p.module_code = m.code AND p.status = 'approved')
  )
ORDER BY m.name;

-- name: CreateHandoffCode :exec
WITH purged AS (
    DELETE FROM sso_handoff_codes WHERE expires_at < NOW() - INTERVAL '1 day'
), created AS (
    INSERT INTO sso_handoff_codes (code_hash, user_id, module_code, expires_at)
    VALUES (sqlc.arg(code_hash)::varchar(64), sqlc.arg(user_id)::int,
            sqlc.arg(module_code)::varchar(30), sqlc.arg(expires_at)::timestamptz)
    RETURNING user_id, module_code
)
INSERT INTO audit_logs (
    partner_id, user_id, action, resource, resource_id,
    old_value, new_value, ip_address, actor_name, actor_email
)
SELECT u.partner_id, u.id, 'SSO_HANDOFF', 'auth', NULL, NULL,
       jsonb_build_object('module', created.module_code),
       sqlc.narg(ip_address)::varchar(45), u.name, u.email
FROM created JOIN users u ON u.id = created.user_id;

-- name: ConsumeHandoffCode :one
UPDATE sso_handoff_codes h
SET used_at = NOW()
FROM users u
WHERE h.code_hash = sqlc.arg(code_hash)::varchar(64)
  AND h.module_code = sqlc.arg(module_code)::varchar(30)
  AND h.used_at IS NULL
  AND h.expires_at > NOW()
  AND u.id = h.user_id
RETURNING u.email;