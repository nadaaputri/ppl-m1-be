-- name: ListAccessibleModules :many
-- Modul yang boleh dibuka akun lewat pengalih modul: modul yang sudah punya app_url dan
-- (a) akun super admin, (b) akun admin modul tersebut, atau (c) akun memegang minimal satu
-- hak akses approved milik modul itu lewat peran atau divisinya. M1 sendiri tidak ikut
-- karena tidak terdaftar sebagai modul registry.
SELECT m.code, m.name, m.app_url::varchar(255) AS app_url
FROM permission_modules m
WHERE m.app_url IS NOT NULL
  AND (
      sqlc.arg(is_super_admin)::bool
      OR m.admin_user_id = sqlc.arg(user_id)::int
      OR EXISTS (
          SELECT 1
          FROM permissions p
          JOIN (
              SELECT rp.permission_code
              FROM users u
              JOIN role_permissions rp ON rp.role_id = u.role_id
              WHERE u.id = sqlc.arg(user_id)::int
              UNION
              SELECT dp.permission_code
              FROM users u
              JOIN division_permissions dp ON dp.division_id = u.division_id
              WHERE u.id = sqlc.arg(user_id)::int
          ) owned ON owned.permission_code = p.code
          WHERE p.module_code = m.code
            AND p.status = 'approved'
      )
  )
ORDER BY m.name;

-- name: CreateHandoffCode :exec
WITH purged AS (
    DELETE FROM sso_handoff_codes WHERE expires_at < NOW() - INTERVAL '1 day'
)
INSERT INTO sso_handoff_codes (code_hash, user_id, module_code, expires_at)
VALUES (
    sqlc.arg(code_hash)::varchar(64),
    sqlc.arg(user_id)::int,
    sqlc.arg(module_code)::varchar(30),
    sqlc.arg(expires_at)::timestamptz
);

-- name: ConsumeHandoffCode :one
-- Menandai kode terpakai secara atomik: kode yang sama tidak bisa ditukar dua kali,
-- termasuk pada permintaan bersamaan.
UPDATE sso_handoff_codes h
SET used_at = NOW()
FROM users u
WHERE h.code_hash = sqlc.arg(code_hash)::varchar(64)
  AND h.module_code = sqlc.arg(module_code)::varchar(30)
  AND h.used_at IS NULL
  AND h.expires_at > NOW()
  AND u.id = h.user_id
RETURNING u.email;
