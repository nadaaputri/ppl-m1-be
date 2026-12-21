-- name: ListRegistryModules :many
SELECT
    m.code,
    m.name,
    m.admin_user_id,
    u.name AS admin_name,
    m.app_url,
    (SELECT COUNT(*) FROM permission_domains d WHERE d.module_code = m.code)::int AS domain_count,
    (SELECT COUNT(*) FROM permissions p WHERE p.module_code = m.code)::int AS permission_count,
    m.created_at
FROM permission_modules m
LEFT JOIN users u ON u.id = m.admin_user_id
WHERE (sqlc.narg(code)::varchar IS NULL OR m.code = sqlc.narg(code)::varchar)
ORDER BY m.code;

-- name: ListRegistryDomains :many
SELECT
    d.code,
    d.name,
    d.description,
    d.module_code,
    d.status,
    (SELECT COUNT(*) FROM permissions p WHERE p.domain_code = d.code)::int AS permission_count,
    d.created_at
FROM permission_domains d
WHERE (sqlc.narg(code)::varchar IS NULL OR d.code = sqlc.narg(code)::varchar)
ORDER BY d.code;

-- name: ListCustomActions :many
SELECT code, description, module_code, status
FROM permission_actions
ORDER BY code;

-- name: ListPermissionIndex :many
SELECT code, domain_code, action_code, module_code, status
FROM permissions
ORDER BY code;

-- name: GetModuleAdminCandidate :one
SELECT
    u.is_active,
    u.is_super_admin,
    m.code AS module_code
FROM users u
LEFT JOIN permission_modules m ON m.admin_user_id = u.id
WHERE u.id = sqlc.arg(user_id)::int;

-- name: CreateRegistryModule :one
WITH created AS (
    INSERT INTO permission_modules (code, name, admin_user_id, app_url)
    VALUES (
        sqlc.arg(code)::varchar(30),
        sqlc.arg(name)::varchar(100),
        sqlc.narg(admin_user_id)::int,
        sqlc.narg(app_url)::varchar(255)
    )
    RETURNING *
),
logged AS (
    INSERT INTO audit_logs (
        user_id, action, resource, new_value, ip_address, actor_name, actor_email
    )
    SELECT
        sqlc.arg(actor_id)::int,
        'PERMISSION_MODULE_CREATED',
        'permission_modules',
        jsonb_build_object(
            'code', created.code,
            'name', created.name,
            'admin_user_id', created.admin_user_id,
            'app_url', created.app_url
        ),
        sqlc.narg(ip_address)::varchar(45),
        actor.name,
        actor.email
    FROM created
    LEFT JOIN users actor ON actor.id = sqlc.arg(actor_id)::int
    RETURNING id
)
SELECT created.code
FROM created
CROSS JOIN (SELECT COUNT(*) FROM logged) AS audit_saved;

-- name: UpdateRegistryModule :one
WITH previous AS (
    SELECT code, name, admin_user_id, app_url
    FROM permission_modules
    WHERE code = sqlc.arg(code)::varchar(30)
    FOR UPDATE
),
updated AS (
    UPDATE permission_modules m
    SET name = sqlc.arg(name)::varchar(100),
        admin_user_id = sqlc.narg(admin_user_id)::int,
        app_url = sqlc.narg(app_url)::varchar(255),
        updated_at = NOW()
    FROM previous
    WHERE m.code = previous.code
    RETURNING m.code, m.name, m.admin_user_id, m.app_url
),
logged AS (
    INSERT INTO audit_logs (
        user_id, action, resource, old_value, new_value, ip_address, actor_name, actor_email
    )
    SELECT
        sqlc.arg(actor_id)::int,
        'PERMISSION_MODULE_UPDATED',
        'permission_modules',
        jsonb_build_object(
            'code', previous.code,
            'name', previous.name,
            'admin_user_id', previous.admin_user_id,
            'app_url', previous.app_url
        ),
        jsonb_build_object(
            'code', updated.code,
            'name', updated.name,
            'admin_user_id', updated.admin_user_id,
            'app_url', updated.app_url
        ),
        sqlc.narg(ip_address)::varchar(45),
        actor.name,
        actor.email
    FROM updated
    JOIN previous ON previous.code = updated.code
    LEFT JOIN users actor ON actor.id = sqlc.arg(actor_id)::int
    RETURNING id
)
SELECT updated.code
FROM updated
CROSS JOIN (SELECT COUNT(*) FROM logged) AS audit_saved;

-- name: CreateRegistryDomain :one
WITH created AS (
    INSERT INTO permission_domains (code, name, description, module_code)
    VALUES (
        sqlc.arg(code)::varchar(30),
        sqlc.arg(name)::varchar(100),
        sqlc.narg(description)::text,
        sqlc.arg(module_code)::varchar(30)
    )
    RETURNING *
),
logged AS (
    INSERT INTO audit_logs (
        user_id, action, resource, new_value, ip_address, actor_name, actor_email
    )
    SELECT
        sqlc.arg(actor_id)::int,
        'PERMISSION_DOMAIN_CREATED',
        'permission_domains',
        jsonb_build_object(
            'code', created.code,
            'name', created.name,
            'module', created.module_code
        ),
        sqlc.narg(ip_address)::varchar(45),
        actor.name,
        actor.email
    FROM created
    LEFT JOIN users actor ON actor.id = sqlc.arg(actor_id)::int
    RETURNING id
)
SELECT created.code
FROM created
CROSS JOIN (SELECT COUNT(*) FROM logged) AS audit_saved;

-- name: SetRegistryDomainStatus :one
WITH previous AS (
    SELECT code, status
    FROM permission_domains
    WHERE code = sqlc.arg(code)::varchar(30)
    FOR UPDATE
),
updated AS (
    UPDATE permission_domains d
    SET status = sqlc.arg(status)::"DomainStatus",
        updated_at = NOW()
    FROM previous
    WHERE d.code = previous.code
    RETURNING d.code, d.status
),
logged AS (
    INSERT INTO audit_logs (
        user_id, action, resource, old_value, new_value, ip_address, actor_name, actor_email
    )
    SELECT
        sqlc.arg(actor_id)::int,
        'PERMISSION_DOMAIN_STATUS_CHANGED',
        'permission_domains',
        jsonb_build_object('code', previous.code, 'status', previous.status),
        jsonb_build_object('code', updated.code, 'status', updated.status),
        sqlc.narg(ip_address)::varchar(45),
        actor.name,
        actor.email
    FROM updated
    JOIN previous ON previous.code = updated.code
    LEFT JOIN users actor ON actor.id = sqlc.arg(actor_id)::int
    RETURNING id
)
SELECT updated.code
FROM updated
CROSS JOIN (SELECT COUNT(*) FROM logged) AS audit_saved;

-- name: CountRegistryPermissions :one
SELECT COUNT(*)
FROM permissions p
WHERE (sqlc.narg(q)::text IS NULL
       OR p.code ILIKE sqlc.narg(q)::text
       OR p.name ILIKE sqlc.narg(q)::text
       OR p.description ILIKE sqlc.narg(q)::text)
  AND (sqlc.narg(domain_code)::varchar IS NULL OR p.domain_code = sqlc.narg(domain_code)::varchar)
  AND (sqlc.narg(module_code)::varchar IS NULL OR p.module_code = sqlc.narg(module_code)::varchar)
  AND (sqlc.narg(status)::text IS NULL OR p.status::text = sqlc.narg(status)::text);

-- name: ListRegistryPermissions :many
SELECT
    p.code,
    p.name,
    p.description,
    p.domain_code,
    p.module_code,
    p.status,
    (SELECT COUNT(*) FROM role_permissions rp WHERE rp.permission_code = p.code)::int AS role_count,
    (SELECT COUNT(*) FROM division_permissions dp WHERE dp.permission_code = p.code)::int AS division_count,
    p.created_at,
    p.updated_at
FROM permissions p
WHERE (sqlc.narg(q)::text IS NULL
       OR p.code ILIKE sqlc.narg(q)::text
       OR p.name ILIKE sqlc.narg(q)::text
       OR p.description ILIKE sqlc.narg(q)::text)
  AND (sqlc.narg(domain_code)::varchar IS NULL OR p.domain_code = sqlc.narg(domain_code)::varchar)
  AND (sqlc.narg(module_code)::varchar IS NULL OR p.module_code = sqlc.narg(module_code)::varchar)
  AND (sqlc.narg(status)::text IS NULL OR p.status::text = sqlc.narg(status)::text)
ORDER BY p.code
LIMIT sqlc.arg(page_limit)::int
OFFSET sqlc.arg(page_offset)::int;

-- name: ListRegistryPermissionsByCodes :many
SELECT
    p.code,
    p.name,
    p.description,
    p.domain_code,
    p.module_code,
    p.status,
    (SELECT COUNT(*) FROM role_permissions rp WHERE rp.permission_code = p.code)::int AS role_count,
    (SELECT COUNT(*) FROM division_permissions dp WHERE dp.permission_code = p.code)::int AS division_count,
    p.created_at,
    p.updated_at
FROM permissions p
WHERE p.code = ANY(string_to_array(sqlc.arg(codes)::text, ','))
ORDER BY p.code;

-- Satu pernyataan = atomik: aksi kustom baru, hak akses, dan audit log tersimpan bersama atau tidak sama sekali.
-- name: RegisterRegistryPermissions :exec
WITH new_actions AS (
    INSERT INTO permission_actions (code, description, module_code)
    SELECT a.code, a.description, sqlc.arg(module_code)::varchar(30)
    FROM jsonb_to_recordset(sqlc.arg(actions)::text::jsonb) AS a(code text, description text)
    ON CONFLICT (code) DO NOTHING
),
created AS (
    INSERT INTO permissions (code, name, description, domain_code, action_code, module_code, status)
    SELECT e.code, e.name, e.description, e.domain_code, e.action_code,
           sqlc.arg(module_code)::varchar(30), e.status::"ReviewStatus"
    FROM jsonb_to_recordset(sqlc.arg(entries)::text::jsonb)
        AS e(code text, name text, description text, domain_code text, action_code text, status text)
    RETURNING code, status
)
INSERT INTO audit_logs (user_id, action, resource, new_value, ip_address, actor_name, actor_email)
SELECT
    sqlc.arg(actor_id)::int,
    'PERMISSIONS_REGISTERED',
    'permissions',
    jsonb_build_object(
        'module', sqlc.arg(module_code)::varchar(30),
        'permissions', (SELECT jsonb_agg(jsonb_build_object('slug', c.code, 'status', c.status)) FROM created c)
    ),
    sqlc.narg(ip_address)::varchar(45),
    actor.name,
    actor.email
FROM (SELECT 1) AS one
LEFT JOIN users actor ON actor.id = sqlc.arg(actor_id)::int;

-- name: UpdateRegistryPermission :one
WITH previous AS (
    SELECT code, name, description
    FROM permissions
    WHERE code = sqlc.arg(code)::varchar(100)
    FOR UPDATE
),
updated AS (
    UPDATE permissions p
    SET name = sqlc.arg(name)::varchar(100),
        description = sqlc.arg(description)::text,
        updated_at = NOW()
    FROM previous
    WHERE p.code = previous.code
    RETURNING p.code, p.name, p.description
),
logged AS (
    INSERT INTO audit_logs (user_id, action, resource, old_value, new_value, ip_address, actor_name, actor_email)
    SELECT
        sqlc.arg(actor_id)::int,
        'PERMISSION_UPDATED',
        'permissions',
        jsonb_build_object('slug', previous.code, 'name', previous.name, 'description', previous.description),
        jsonb_build_object('slug', updated.code, 'name', updated.name, 'description', updated.description),
        sqlc.narg(ip_address)::varchar(45),
        actor.name,
        actor.email
    FROM updated
    JOIN previous ON previous.code = updated.code
    LEFT JOIN users actor ON actor.id = sqlc.arg(actor_id)::int
    RETURNING id
)
SELECT updated.code
FROM updated
CROSS JOIN (SELECT COUNT(*) FROM logged) AS audit_saved;

-- name: DeleteRegistryPermission :one
WITH deleted AS (
    DELETE FROM permissions
    WHERE code = sqlc.arg(code)::varchar(100)
    RETURNING code, name, module_code
),
logged AS (
    INSERT INTO audit_logs (user_id, action, resource, old_value, ip_address, actor_name, actor_email)
    SELECT
        sqlc.arg(actor_id)::int,
        'PERMISSION_DELETED',
        'permissions',
        jsonb_build_object('slug', deleted.code, 'name', deleted.name, 'module', deleted.module_code),
        sqlc.narg(ip_address)::varchar(45),
        actor.name,
        actor.email
    FROM deleted
    LEFT JOIN users actor ON actor.id = sqlc.arg(actor_id)::int
    RETURNING id
)
SELECT deleted.code
FROM deleted
CROSS JOIN (SELECT COUNT(*) FROM logged) AS audit_saved;

-- name: CreateRegistryAction :one
WITH created AS (
    INSERT INTO permission_actions (code, description, module_code)
    VALUES (
        sqlc.arg(code)::varchar(30),
        sqlc.arg(description)::varchar(255),
        sqlc.arg(module_code)::varchar(30)
    )
    RETURNING code, description, module_code
),
logged AS (
    INSERT INTO audit_logs (user_id, action, resource, new_value, ip_address, actor_name, actor_email)
    SELECT
        sqlc.arg(actor_id)::int,
        'PERMISSION_ACTION_PROPOSED',
        'permission_actions',
        jsonb_build_object('code', created.code, 'description', created.description, 'module', created.module_code),
        sqlc.narg(ip_address)::varchar(45),
        actor.name,
        actor.email
    FROM created
    LEFT JOIN users actor ON actor.id = sqlc.arg(actor_id)::int
    RETURNING id
)
SELECT created.code
FROM created
CROSS JOIN (SELECT COUNT(*) FROM logged) AS audit_saved;

-- Hanya aksi yang masih pending yang bisa ditinjau. Kalau aksi ditolak, hak akses yang
-- menunggunya ikut ditolak. Kalau disetujui, hak akses tetap menunggu persetujuannya sendiri.
-- name: ReviewRegistryAction :one
WITH reviewed AS (
    UPDATE permission_actions
    SET status = sqlc.arg(status)::"ReviewStatus",
        reviewed_by = sqlc.arg(actor_id)::int,
        reviewed_at = NOW()
    WHERE code = sqlc.arg(code)::varchar(30) AND status = 'pending'
    RETURNING code, status
),
affected AS (
    UPDATE permissions p
    SET status = reviewed.status,
        updated_at = NOW()
    FROM reviewed
    WHERE p.action_code = reviewed.code AND p.status = 'pending'
      AND reviewed.status = 'rejected'
    RETURNING p.code
),
logged AS (
    INSERT INTO audit_logs (user_id, action, resource, old_value, new_value, ip_address, actor_name, actor_email)
    SELECT
        sqlc.arg(actor_id)::int,
        'PERMISSION_ACTION_REVIEWED',
        'permission_actions',
        jsonb_build_object('code', reviewed.code, 'status', 'pending'),
        jsonb_build_object(
            'code', reviewed.code,
            'status', reviewed.status,
            'permissions', COALESCE((SELECT jsonb_agg(a.code) FROM affected a), '[]'::jsonb)
        ),
        sqlc.narg(ip_address)::varchar(45),
        actor.name,
        actor.email
    FROM reviewed
    LEFT JOIN users actor ON actor.id = sqlc.arg(actor_id)::int
    RETURNING id
)
SELECT reviewed.code
FROM reviewed
CROSS JOIN (SELECT COUNT(*) FROM logged) AS audit_saved;

-- Hanya hak akses yang masih pending yang bisa ditinjau (khusus super admin).
-- name: ReviewRegistryPermission :one
WITH reviewed AS (
    UPDATE permissions
    SET status = sqlc.arg(status)::"ReviewStatus",
        updated_at = NOW()
    WHERE code = sqlc.arg(code)::varchar(100) AND status = 'pending'
    RETURNING code, module_code, status
),
logged AS (
    INSERT INTO audit_logs (user_id, action, resource, old_value, new_value, ip_address, actor_name, actor_email)
    SELECT
        sqlc.arg(actor_id)::int,
        'PERMISSION_REVIEWED',
        'permissions',
        jsonb_build_object('slug', reviewed.code, 'status', 'pending'),
        jsonb_build_object('slug', reviewed.code, 'module', reviewed.module_code, 'status', reviewed.status),
        sqlc.narg(ip_address)::varchar(45),
        actor.name,
        actor.email
    FROM reviewed
    LEFT JOIN users actor ON actor.id = sqlc.arg(actor_id)::int
    RETURNING id
)
SELECT reviewed.code
FROM reviewed
CROSS JOIN (SELECT COUNT(*) FROM logged) AS audit_saved;
