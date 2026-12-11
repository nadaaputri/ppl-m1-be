-- Integrasi M3 (Partner): akun partner dihubungkan dan ditangguhkan oleh server M3.

-- name: GetPartnerAccount :one
SELECT
    u.id,
    u.is_active,
    u.is_super_admin,
    u.partner_id,
    u.unit_usaha_id,
    r.code AS role_code
FROM users u
LEFT JOIN roles r ON r.id = u.role_id
WHERE u.id = sqlc.arg(id)::int;

-- name: CountOtherPartnerAccounts :one
-- Akun lain yang sudah menjadi partner dengan partner_id yang sama.
SELECT COUNT(*)
FROM users u
JOIN roles r ON r.id = u.role_id
WHERE u.partner_id = sqlc.arg(partner_id)::int
  AND r.code = 'partner'
  AND u.id <> sqlc.arg(user_id)::int;

-- name: SetPartnerAccount :one
WITH target AS (
    SELECT u.id, u.partner_id, u.unit_usaha_id, r.code AS role_code
    FROM users u
    LEFT JOIN roles r ON r.id = u.role_id
    WHERE u.id = sqlc.arg(user_id)::int
    FOR UPDATE OF u
),
new_role AS (
    SELECT id, code
    FROM roles
    WHERE code = sqlc.arg(role_code)::varchar(50)
),
updated AS (
    UPDATE users u
    SET
        role_id = new_role.id,
        partner_id = sqlc.narg(partner_id)::int,
        unit_usaha_id = sqlc.narg(unit_usaha_id)::int,
        updated_at = NOW()
    FROM target, new_role
    WHERE u.id = target.id
    RETURNING u.id, u.partner_id, u.unit_usaha_id
),
logged AS (
    INSERT INTO audit_logs (
        partner_id, user_id, action, resource, resource_id,
        old_value, new_value, ip_address, actor_name, actor_email
    )
    SELECT
        COALESCE(updated.partner_id, target.partner_id),
        NULL,
        sqlc.arg(action)::varchar(80),
        'users',
        updated.id,
        jsonb_build_object(
            'role', target.role_code,
            'partner_id', target.partner_id,
            'unit_usaha_id', target.unit_usaha_id
        ),
        jsonb_build_object(
            'role', new_role.code,
            'partner_id', updated.partner_id,
            'unit_usaha_id', updated.unit_usaha_id
        ),
        sqlc.narg(ip_address)::varchar(45),
        'Layanan M3',
        NULL
    FROM target
    JOIN updated ON updated.id = target.id
    CROSS JOIN new_role
    RETURNING id
)
SELECT
    updated.id,
    new_role.code AS role_code,
    updated.partner_id,
    updated.unit_usaha_id
FROM updated
CROSS JOIN new_role
CROSS JOIN (SELECT COUNT(*) FROM logged) AS audit_saved;
