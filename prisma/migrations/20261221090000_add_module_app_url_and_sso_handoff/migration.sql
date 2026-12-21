-- Pengalih modul: alamat aplikasi tiap modul dan kode serah-terima login sekali pakai.

-- AlterTable
ALTER TABLE "permission_modules" ADD COLUMN "app_url" VARCHAR(255);

-- CreateTable
-- Hanya hash SHA-256 dari kode yang disimpan; kode aslinya hanya dikirim sekali ke browser.
CREATE TABLE "sso_handoff_codes" (
    "code_hash" VARCHAR(64) NOT NULL,
    "user_id" INTEGER NOT NULL,
    "module_code" VARCHAR(30) NOT NULL,
    "expires_at" TIMESTAMPTZ(3) NOT NULL,
    "used_at" TIMESTAMPTZ(3),
    "created_at" TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "sso_handoff_codes_pkey" PRIMARY KEY ("code_hash")
);

-- CreateIndex
CREATE INDEX "sso_handoff_codes_expires_at_idx" ON "sso_handoff_codes"("expires_at");

-- AddForeignKey
ALTER TABLE "sso_handoff_codes" ADD CONSTRAINT "sso_handoff_codes_user_id_fkey" FOREIGN KEY ("user_id") REFERENCES "users"("id") ON DELETE CASCADE ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "sso_handoff_codes" ADD CONSTRAINT "sso_handoff_codes_module_code_fkey" FOREIGN KEY ("module_code") REFERENCES "permission_modules"("code") ON DELETE CASCADE ON UPDATE CASCADE;
