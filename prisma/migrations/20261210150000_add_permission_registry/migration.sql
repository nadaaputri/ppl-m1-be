-- Katalog Hak Akses (kontrak RBAC v1.2).
-- Kode izin lama berbasis kode modul (m1.*, m4.*) dihapus; modul mendaftarkan slug baru lewat katalog.
-- Baris lain di luar pola itu sengaja tidak dihapus: migrasi akan gagal agar bisa diperiksa dulu.
DELETE FROM "role_permissions" WHERE "permission_code" ~ '^m[0-9]+\.';
DELETE FROM "division_permissions" WHERE "permission_code" ~ '^m[0-9]+\.';
DELETE FROM "permissions" WHERE "code" ~ '^m[0-9]+\.';

-- CreateEnum
CREATE TYPE "DomainStatus" AS ENUM ('active', 'suspended');

-- CreateEnum
CREATE TYPE "ReviewStatus" AS ENUM ('pending', 'approved', 'rejected');

-- DropForeignKey
ALTER TABLE "division_permissions" DROP CONSTRAINT "division_permissions_permission_code_fkey";

-- DropForeignKey
ALTER TABLE "role_permissions" DROP CONSTRAINT "role_permissions_permission_code_fkey";

-- AlterTable
ALTER TABLE "permissions" DROP COLUMN "module",
ADD COLUMN     "action_code" VARCHAR(30) NOT NULL,
ADD COLUMN     "created_at" TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
ADD COLUMN     "domain_code" VARCHAR(30) NOT NULL,
ADD COLUMN     "module_code" VARCHAR(30) NOT NULL,
ADD COLUMN     "name" VARCHAR(100) NOT NULL,
ADD COLUMN     "status" "ReviewStatus" NOT NULL DEFAULT 'pending',
ADD COLUMN     "updated_at" TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP;

-- CreateTable
CREATE TABLE "permission_modules" (
    "code" VARCHAR(30) NOT NULL,
    "name" VARCHAR(100) NOT NULL,
    "admin_user_id" INTEGER,
    "created_at" TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "permission_modules_pkey" PRIMARY KEY ("code")
);

-- CreateTable
CREATE TABLE "permission_domains" (
    "code" VARCHAR(30) NOT NULL,
    "name" VARCHAR(100) NOT NULL,
    "description" TEXT,
    "module_code" VARCHAR(30) NOT NULL,
    "status" "DomainStatus" NOT NULL DEFAULT 'active',
    "created_at" TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "permission_domains_pkey" PRIMARY KEY ("code")
);

-- CreateTable
CREATE TABLE "permission_actions" (
    "code" VARCHAR(30) NOT NULL,
    "description" VARCHAR(255) NOT NULL,
    "module_code" VARCHAR(30) NOT NULL,
    "status" "ReviewStatus" NOT NULL DEFAULT 'pending',
    "reviewed_by" INTEGER,
    "reviewed_at" TIMESTAMPTZ(3),
    "created_at" TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "permission_actions_pkey" PRIMARY KEY ("code")
);

-- CreateIndex
CREATE UNIQUE INDEX "permission_modules_admin_user_id_key" ON "permission_modules"("admin_user_id");

-- CreateIndex
CREATE INDEX "permission_domains_module_code_idx" ON "permission_domains"("module_code");

-- CreateIndex
CREATE INDEX "permissions_domain_code_idx" ON "permissions"("domain_code");

-- CreateIndex
CREATE INDEX "permissions_module_code_idx" ON "permissions"("module_code");

-- CreateIndex
CREATE INDEX "permissions_action_code_idx" ON "permissions"("action_code");

-- AddForeignKey
ALTER TABLE "permission_modules" ADD CONSTRAINT "permission_modules_admin_user_id_fkey" FOREIGN KEY ("admin_user_id") REFERENCES "users"("id") ON DELETE SET NULL ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "permission_domains" ADD CONSTRAINT "permission_domains_module_code_fkey" FOREIGN KEY ("module_code") REFERENCES "permission_modules"("code") ON DELETE RESTRICT ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "permission_actions" ADD CONSTRAINT "permission_actions_module_code_fkey" FOREIGN KEY ("module_code") REFERENCES "permission_modules"("code") ON DELETE RESTRICT ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "permission_actions" ADD CONSTRAINT "permission_actions_reviewed_by_fkey" FOREIGN KEY ("reviewed_by") REFERENCES "users"("id") ON DELETE SET NULL ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "permissions" ADD CONSTRAINT "permissions_domain_code_fkey" FOREIGN KEY ("domain_code") REFERENCES "permission_domains"("code") ON DELETE RESTRICT ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "permissions" ADD CONSTRAINT "permissions_module_code_fkey" FOREIGN KEY ("module_code") REFERENCES "permission_modules"("code") ON DELETE RESTRICT ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "role_permissions" ADD CONSTRAINT "role_permissions_permission_code_fkey" FOREIGN KEY ("permission_code") REFERENCES "permissions"("code") ON DELETE RESTRICT ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "division_permissions" ADD CONSTRAINT "division_permissions_permission_code_fkey" FOREIGN KEY ("permission_code") REFERENCES "permissions"("code") ON DELETE RESTRICT ON UPDATE CASCADE;

