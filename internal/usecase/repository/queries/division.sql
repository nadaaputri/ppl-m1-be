-- name: CountDivisions :one
SELECT COUNT(*)
FROM divisions
WHERE (sqlc.narg(is_active)::bool IS NULL
       OR is_active = sqlc.narg(is_active)::bool);

-- name: ListDivisions :many
SELECT *
FROM divisions
WHERE (sqlc.narg(is_active)::bool IS NULL
       OR is_active = sqlc.narg(is_active)::bool)
ORDER BY id
LIMIT sqlc.arg(page_limit)::int
OFFSET sqlc.arg(page_offset)::int;

-- name: CreateDivision :one
WITH created AS (
    INSERT INTO divisions (code, name)
    VALUES (
        sqlc.arg(code)::varchar(50),
        sqlc.arg(name)::varchar(100)
    )
    RETURNING *
),
logged AS (
    INSERT INTO audit_logs (
        partner_id, user_id, action, resource, resource_id,
        old_value, new_value, ip_address, actor_name, actor_email
    )
    SELECT
        NULL,
        sqlc.arg(actor_id)::int,
        'DIVISION_CREATED',
        'divisions',
        created.id,
        NULL::jsonb,
        jsonb_build_object(
            'code', created.code,
            'name', created.name
        ),
        sqlc.narg(ip_address)::varchar(45),
        actor.name,
        actor.email
    FROM created
    LEFT JOIN users actor ON actor.id = sqlc.arg(actor_id)::int
    RETURNING id
)
SELECT created.*
FROM created
CROSS JOIN (SELECT COUNT(*) FROM logged) AS audit_saved;

-- name: GetDivisionByID :one
SELECT * FROM divisions WHERE id = sqlc.arg(id)::int;

-- name: GetDivisionPermissionCodes :many
SELECT permission_code
FROM division_permissions
WHERE division_id = sqlc.arg(division_id)::int
ORDER BY permission_code;

-- name: SetDivisionPermissions :exec
WITH target_division AS (
    SELECT id
    FROM divisions
    WHERE id = sqlc.arg(division_id)::int
),
old_permissions AS (
    SELECT COALESCE(
        array_agg(permission_code ORDER BY permission_code),
        ARRAY[]::text[]
    ) AS codes
    FROM division_permissions
    WHERE division_id = sqlc.arg(division_id)::int
),
removed AS (
    DELETE FROM division_permissions
    WHERE division_id = sqlc.arg(division_id)::int
    RETURNING division_id
),
assigned AS (
    INSERT INTO division_permissions (division_id, permission_code)
    SELECT target_division.id, selected.code
    FROM target_division
    CROSS JOIN (SELECT COUNT(*) FROM removed) AS removal_done
    CROSS JOIN LATERAL unnest(
        string_to_array(
            NULLIF(sqlc.arg(permission_codes)::text, ''),
            ','
        )
    ) AS selected(code)
    RETURNING permission_code
)
INSERT INTO audit_logs (
    partner_id, user_id, action, resource, resource_id,
    old_value, new_value, ip_address, actor_name, actor_email
)
SELECT
    NULL,
    sqlc.arg(actor_id)::int,
    'DIVISION_PERMISSIONS_UPDATED',
    'divisions',
    target_division.id,
    jsonb_build_object(
        'permission_codes', old_permissions.codes
    ),
    jsonb_build_object(
        'permission_codes',
        COALESCE(
            array_agg(assigned.permission_code)
            FILTER (WHERE assigned.permission_code IS NOT NULL),
            ARRAY[]::text[]
        )
    ),
    sqlc.narg(ip_address)::varchar(45),
    actor.name,
    actor.email
FROM target_division
CROSS JOIN old_permissions
LEFT JOIN assigned ON TRUE
LEFT JOIN users actor ON actor.id = sqlc.arg(actor_id)::int
GROUP BY target_division.id, old_permissions.codes, actor.name, actor.email;
