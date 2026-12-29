-- name: GetModule :one
SELECT * FROM permission_modules WHERE code = sqlc.arg(code)::varchar(30);

-- name: ListModules :many
SELECT m.code, m.name, m.created_at, m.app_url,
  COALESCE((SELECT u.id FROM users u WHERE u.admin_module_code = m.code
            ORDER BY u.id LIMIT 1), 0)::int AS admin_user_id,
  COALESCE((SELECT u.name FROM users u WHERE u.admin_module_code = m.code
            ORDER BY u.id LIMIT 1), '')::text AS admin_name,
  (SELECT COUNT(*) FROM permission_domains d WHERE d.module_code = m.code)::int AS domain_count,
  (SELECT COUNT(*) FROM permissions p WHERE p.module_code = m.code)::int AS permission_count
FROM permission_modules m
ORDER BY m.code;

-- name: CreateModule :exec
INSERT INTO permission_modules (code, name, app_url)
VALUES (sqlc.arg(code)::varchar(30), sqlc.arg(name)::varchar(100),
        sqlc.narg(app_url)::varchar(255));

-- name: UpdateModule :exec
UPDATE permission_modules
SET name = sqlc.arg(name)::varchar(100),
    app_url = sqlc.narg(app_url)::varchar(255),
    updated_at = NOW()
WHERE code = sqlc.arg(code)::varchar(30);

-- name: ClearModuleAdmins :exec
UPDATE users SET admin_module_code = NULL, updated_at = NOW()
WHERE admin_module_code = sqlc.arg(code)::varchar(30);

-- name: AssignModuleAdmin :execrows
UPDATE users SET admin_module_code = sqlc.arg(code)::varchar(30), updated_at = NOW()
WHERE id = sqlc.arg(user_id)::int AND is_active AND NOT is_super_admin
  AND (admin_module_code IS NULL OR admin_module_code = sqlc.arg(code)::varchar(30));

-- name: ListDomains :many
SELECT d.code, d.name, d.description, d.module_code, d.status, d.created_at,
  (SELECT COUNT(*) FROM permissions p WHERE p.domain_code = d.code)::int AS permission_count
FROM permission_domains d
ORDER BY d.code;

-- name: CreateDomain :one
INSERT INTO permission_domains (code, name, description, module_code)
VALUES (sqlc.arg(code)::varchar(30), sqlc.arg(name)::varchar(100),
        sqlc.narg(description)::text, sqlc.arg(module_code)::varchar(30))
RETURNING *;

-- name: ListCustomActions :many
SELECT a.code, a.description, a.module_code, a.status,
  (SELECT COUNT(*) FROM permissions p WHERE p.action_code = a.code)::int AS permission_count
FROM permission_actions a
ORDER BY a.code;

-- name: CountPermissionsByAction :many
SELECT action_code, COUNT(*)::int AS total FROM permissions GROUP BY action_code;

-- name: ListPermissionIndex :many
SELECT code, domain_code, module_code, status FROM permissions ORDER BY code;

-- name: LogRegistry :exec
INSERT INTO audit_logs (user_id, action, resource, old_value, new_value,
                        ip_address, actor_name, actor_email)
SELECT u.id, sqlc.arg(action)::varchar(80), sqlc.arg(resource)::varchar(50),
       NULLIF(sqlc.arg(old_value)::text, '')::jsonb,
       NULLIF(sqlc.arg(new_value)::text, '')::jsonb,
       sqlc.narg(ip_address)::varchar(45), u.name, u.email
FROM users u
WHERE u.id = sqlc.arg(actor_id)::int;

-- name: GetDomain :one
SELECT * FROM permission_domains WHERE code = sqlc.arg(code)::varchar(30);

-- name: GetAction :one
SELECT * FROM permission_actions WHERE code = sqlc.arg(code)::varchar(30) FOR UPDATE;

-- name: GetPermission :one
SELECT * FROM permissions WHERE code = sqlc.arg(code)::varchar(100) FOR UPDATE;

-- name: CreatePendingAction :exec
INSERT INTO permission_actions (code, description, module_code)
VALUES (sqlc.arg(code)::varchar(30), sqlc.arg(description)::varchar(255),
        sqlc.arg(module_code)::varchar(30))
ON CONFLICT (code) DO NOTHING;

-- name: CreatePermission :one
INSERT INTO permissions (code, name, description, domain_code, action_code,
                         module_code, status, reviewed_by, reviewed_at)
VALUES (sqlc.arg(code)::varchar(100), sqlc.arg(name)::varchar(100),
        sqlc.arg(description)::text, sqlc.arg(domain_code)::varchar(30),
        sqlc.arg(action_code)::varchar(30), sqlc.arg(module_code)::varchar(30),
        sqlc.arg(status)::review_status, sqlc.narg(reviewed_by)::int,
        CASE WHEN sqlc.narg(reviewed_by)::int IS NULL THEN NULL ELSE NOW() END)
RETURNING *;

-- name: ReviewPermission :exec
UPDATE permissions SET status = sqlc.arg(status)::review_status,
  reviewed_by = sqlc.arg(reviewed_by)::int, reviewed_at = NOW(), updated_at = NOW()
WHERE code = sqlc.arg(code)::varchar(100);

-- name: ReviewAction :exec
UPDATE permission_actions SET status = sqlc.arg(status)::review_status,
  reviewed_by = sqlc.arg(reviewed_by)::int, reviewed_at = NOW()
WHERE code = sqlc.arg(code)::varchar(30);

-- name: RejectPermissionsByAction :exec
UPDATE permissions SET status = 'rejected',
  reviewed_by = sqlc.arg(reviewed_by)::int, reviewed_at = NOW(), updated_at = NOW()
WHERE action_code = sqlc.arg(action_code)::varchar(30) AND status = 'pending';

-- name: CountRegistryPermissions :one
SELECT COUNT(*) FROM permissions p
WHERE (sqlc.narg(search)::text IS NULL OR p.code ILIKE sqlc.narg(search)::text
       OR p.name ILIKE sqlc.narg(search)::text OR p.description ILIKE sqlc.narg(search)::text)
  AND (sqlc.narg(domain_code)::text IS NULL OR p.domain_code = sqlc.narg(domain_code)::text)
  AND (sqlc.narg(module_code)::text IS NULL OR p.module_code = sqlc.narg(module_code)::text)
  AND (sqlc.narg(status)::text IS NULL OR p.status::text = sqlc.narg(status)::text);

-- name: ListRegistryPermissions :many
SELECT p.code, p.name, p.description, p.domain_code, p.module_code, p.status,
  p.created_at, p.updated_at,
  (SELECT COUNT(*) FROM role_permissions rp WHERE rp.permission_code = p.code)::int AS role_count
FROM permissions p
WHERE (sqlc.narg(search)::text IS NULL OR p.code ILIKE sqlc.narg(search)::text
       OR p.name ILIKE sqlc.narg(search)::text OR p.description ILIKE sqlc.narg(search)::text)
  AND (sqlc.narg(domain_code)::text IS NULL OR p.domain_code = sqlc.narg(domain_code)::text)
  AND (sqlc.narg(module_code)::text IS NULL OR p.module_code = sqlc.narg(module_code)::text)
  AND (sqlc.narg(status)::text IS NULL OR p.status::text = sqlc.narg(status)::text)
ORDER BY p.code
LIMIT sqlc.arg(page_limit)::int OFFSET sqlc.arg(page_offset)::int;

-- name: CountPermissionUsage :one
SELECT (
  (SELECT COUNT(*) FROM role_permissions WHERE permission_code = sqlc.arg(code)::varchar(100))
  + (SELECT COUNT(*) FROM division_permissions WHERE permission_code = sqlc.arg(code)::varchar(100))
)::int AS total;

-- name: DeletePermission :exec
DELETE FROM permissions WHERE code = sqlc.arg(code)::varchar(100);

-- name: UpdatePermissionText :one
WITH u AS (
  UPDATE permissions SET name = sqlc.arg(name)::text,
    description = sqlc.arg(description)::text, updated_at = NOW()
  WHERE code = sqlc.arg(code)::varchar(100) RETURNING *
)
SELECT u.code, u.name, u.description, u.domain_code, u.module_code, u.status,
  u.created_at, u.updated_at,
  (SELECT COUNT(*) FROM role_permissions rp WHERE rp.permission_code = u.code)::int AS role_count
FROM u;

-- name: SetDomainStatus :exec
UPDATE permission_domains SET status = sqlc.arg(status)::domain_status, updated_at = NOW()
WHERE code = sqlc.arg(code)::varchar(30);

-- name: UpsertAction :execrows
INSERT INTO permission_actions (code, description, module_code)
VALUES (sqlc.arg(code)::varchar(30), sqlc.arg(description)::varchar(255),
        sqlc.arg(module_code)::varchar(30))
ON CONFLICT (code) DO UPDATE SET description = EXCLUDED.description,
  module_code = EXCLUDED.module_code, status = 'pending',
  reviewed_by = NULL, reviewed_at = NULL
WHERE permission_actions.status = 'rejected';