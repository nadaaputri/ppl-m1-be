-- name: GetModule :one
SELECT * FROM permission_modules WHERE code = sqlc.arg(code)::varchar(30);

-- name: ListModules :many
SELECT m.code, m.name, m.created_at,
  COALESCE((SELECT u.id FROM users u WHERE u.admin_module_code = m.code
            ORDER BY u.id LIMIT 1), 0)::int AS admin_user_id,
  COALESCE((SELECT u.name FROM users u WHERE u.admin_module_code = m.code
            ORDER BY u.id LIMIT 1), '')::text AS admin_name,
  (SELECT COUNT(*) FROM permission_domains d WHERE d.module_code = m.code)::int AS domain_count,
  (SELECT COUNT(*) FROM permissions p WHERE p.module_code = m.code)::int AS permission_count
FROM permission_modules m
ORDER BY m.code;

-- name: CreateModule :exec
INSERT INTO permission_modules (code, name)
VALUES (sqlc.arg(code)::varchar(30), sqlc.arg(name)::varchar(100));

-- name: UpdateModuleName :exec
UPDATE permission_modules SET name = sqlc.arg(name)::varchar(100), updated_at = NOW()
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