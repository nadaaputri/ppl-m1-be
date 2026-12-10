-- name: GetUserByEmail :one
SELECT u.id,
       u.email,
       u.password_hash,
       u.name,
       u.is_active,
       u.is_super_admin,
       u.partner_id,
       u.unit_usaha_id,
       u.role_id,
       r.code AS role_code,
       d.code AS division_code,
       COALESCE(r.is_active, TRUE)::bool AS role_active,
       COALESCE(d.is_active, TRUE)::bool AS division_active
FROM users u
LEFT JOIN roles r ON r.id = u.role_id
LEFT JOIN divisions d ON d.id = u.division_id
WHERE u.email = $1;

-- name: GetAccountCredentials :one
SELECT email, password_hash, is_active
FROM users
WHERE id = $1;

-- name: UpdatePassword :one
WITH updated AS (
    UPDATE users
    SET password_hash = sqlc.arg(new_hash)::text,
        updated_at = NOW()
    WHERE id = sqlc.arg(id)::int
      AND password_hash = sqlc.arg(old_hash)::text
    RETURNING id, partner_id, name, email, updated_at
),
logged AS (
    INSERT INTO audit_logs (
        partner_id, user_id, action, resource, resource_id,
        old_value, new_value, ip_address, actor_name, actor_email
    )
    SELECT
        updated.partner_id,
        updated.id,
        'PASSWORD_CHANGED',
        'users',
        updated.id,
        NULL::jsonb,
        NULL::jsonb,
        sqlc.narg(ip_address)::varchar(45),
        updated.name,
        updated.email
    FROM updated
    RETURNING id
)
SELECT updated.updated_at
FROM updated
CROSS JOIN (SELECT COUNT(*) FROM logged) AS audit_saved;

-- name: GetUserSession :one
SELECT
    u.id,
    u.name,
    u.is_active,
    u.is_super_admin,
    u.partner_id,
    u.unit_usaha_id,
    u.role_id,
    r.code AS role_code,
    COALESCE(r.is_active, TRUE)::bool AS role_active,
    u.division_id,
    d.code AS division_code,
    COALESCE(d.is_active, TRUE)::bool AS division_active,
    pm.code AS module_code
FROM users u
LEFT JOIN roles r ON r.id = u.role_id
LEFT JOIN divisions d ON d.id = u.division_id
LEFT JOIN permission_modules pm ON pm.admin_user_id = u.id
WHERE u.id = sqlc.arg(id)::int;

-- name: GetUserPermissionCodes :many
SELECT effective_permissions.permission_code
FROM (
    SELECT rp.permission_code
    FROM users u
    JOIN role_permissions rp ON rp.role_id = u.role_id
    WHERE u.id = sqlc.arg(user_id)::int
      AND rp.permission_code NOT LIKE 'iam.permission.%'

    UNION

    SELECT dp.permission_code
    FROM users u
    JOIN division_permissions dp ON dp.division_id = u.division_id
    WHERE u.id = sqlc.arg(user_id)::int
      AND dp.permission_code NOT LIKE 'iam.permission.%'

    UNION

    -- Hak registry melekat pada akun, bukan pada peran.
    SELECT 'iam.permission.submit'::varchar(100)
    FROM users u
    WHERE u.id = sqlc.arg(user_id)::int
      AND (u.is_super_admin
           OR EXISTS (SELECT 1 FROM permission_modules m WHERE m.admin_user_id = u.id))

    UNION

    SELECT 'iam.permission.manage'::varchar(100)
    FROM users u
    WHERE u.id = sqlc.arg(user_id)::int AND u.is_super_admin
) AS effective_permissions
JOIN permissions p
    ON p.code = effective_permissions.permission_code
   AND p.status = 'approved'
ORDER BY effective_permissions.permission_code;

-- name: RevokeToken :exec
WITH purged AS (
    DELETE FROM revoked_tokens WHERE expires_at < NOW()
)
INSERT INTO revoked_tokens (jti, user_id, expires_at)
VALUES (
    sqlc.arg(jti)::varchar(64),
    sqlc.arg(user_id)::int,
    sqlc.arg(expires_at)::timestamptz
)
ON CONFLICT (jti) DO NOTHING;

-- name: IsTokenRevoked :one
SELECT EXISTS (
    SELECT 1 FROM revoked_tokens WHERE jti = sqlc.arg(jti)::varchar(64)
)::bool;