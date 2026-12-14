/*
  Warnings:

  - You are about to drop the column `module` on the `permissions` table. All the data in the column will be lost.
  - Added the required column `action_code` to the `permissions` table without a default value. This is not possible if the table is not empty.
  - Added the required column `domain_code` to the `permissions` table without a default value. This is not possible if the table is not empty.
  - Added the required column `module_code` to the `permissions` table without a default value. This is not possible if the table is not empty.
  - Added the required column `name` to the `permissions` table without a default value. This is not possible if the table is not empty.

*/
DELETE FROM "role_permissions";
DELETE FROM "division_permissions";
DELETE FROM "permissions";


-- CreateEnum
CREATE TYPE "domain_status" AS ENUM ('active', 'suspended');

-- CreateEnum
CREATE TYPE "review_status" AS ENUM ('pending', 'approved', 'rejected');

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
ADD COLUMN     "reviewed_at" TIMESTAMPTZ(3),
ADD COLUMN     "reviewed_by" INTEGER,
ADD COLUMN     "status" "review_status" NOT NULL DEFAULT 'pending',
ADD COLUMN     "updated_at" TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP;

-- AlterTable
ALTER TABLE "users" ADD COLUMN     "admin_module_code" VARCHAR(30);

-- CreateTable
CREATE TABLE "permission_modules" (
    "code" VARCHAR(30) NOT NULL,
    "name" VARCHAR(100) NOT NULL,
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
    "status" "domain_status" NOT NULL DEFAULT 'active',
    "created_at" TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "permission_domains_pkey" PRIMARY KEY ("code")
);

-- CreateTable
CREATE TABLE "permission_actions" (
    "code" VARCHAR(30) NOT NULL,
    "description" VARCHAR(255) NOT NULL,
    "module_code" VARCHAR(30) NOT NULL,
    "status" "review_status" NOT NULL DEFAULT 'pending',
    "reviewed_by" INTEGER,
    "reviewed_at" TIMESTAMPTZ(3),
    "created_at" TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT "permission_actions_pkey" PRIMARY KEY ("code")
);

-- CreateIndex
CREATE UNIQUE INDEX "permission_domains_module_code_key" ON "permission_domains"("module_code");

-- CreateIndex
CREATE INDEX "permission_actions_module_code_idx" ON "permission_actions"("module_code");

-- CreateIndex
CREATE INDEX "permissions_domain_code_idx" ON "permissions"("domain_code");

-- CreateIndex
CREATE INDEX "permissions_module_code_idx" ON "permissions"("module_code");

-- CreateIndex
CREATE INDEX "permissions_action_code_idx" ON "permissions"("action_code");

-- CreateIndex
CREATE INDEX "users_admin_module_code_idx" ON "users"("admin_module_code");

-- AddForeignKey
ALTER TABLE "users" ADD CONSTRAINT "users_admin_module_code_fkey" FOREIGN KEY ("admin_module_code") REFERENCES "permission_modules"("code") ON DELETE SET NULL ON UPDATE CASCADE;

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
ALTER TABLE "permissions" ADD CONSTRAINT "permissions_reviewed_by_fkey" FOREIGN KEY ("reviewed_by") REFERENCES "users"("id") ON DELETE SET NULL ON UPDATE CASCADE;

-- AddForeignKey
ALTER TABLE "role_permissions" ADD CONSTRAINT "role_permissions_permission_code_fkey" FOREIGN KEY ("permission_code") REFERENCES "permissions"("code") ON DELETE RESTRICT ON UPDATE RESTRICT;

-- AddForeignKey
ALTER TABLE "division_permissions" ADD CONSTRAINT "division_permissions_permission_code_fkey" FOREIGN KEY ("permission_code") REFERENCES "permissions"("code") ON DELETE RESTRICT ON UPDATE RESTRICT;

-- 1) Pengecekan format slug di database (regex sama dengan kontrak v1.1 bagian 2.3)
ALTER TABLE "permissions"
  ADD CONSTRAINT "permissions_code_format_chk"
    CHECK ("code" ~ '^[a-z0-9]+(?:-[a-z0-9]+)*\.[a-z0-9]+(?:-[a-z0-9]+)*\.[a-z0-9]+(?:-[a-z0-9]+)*$'),
  ADD CONSTRAINT "permissions_domain_matches_code_chk"
    CHECK (split_part("code", '.', 1) = "domain_code"),
  ADD CONSTRAINT "permissions_action_matches_code_chk"
    CHECK (split_part("code", '.', 3) = "action_code");

-- 2) Row Level Security di tiga tabel baru (sama seperti tabel lain di Supabase).
--    Backend dan Prisma tidak terpengaruh karena masuk lewat user postgres.
ALTER TABLE "permission_modules" ENABLE ROW LEVEL SECURITY;
ALTER TABLE "permission_domains" ENABLE ROW LEVEL SECURITY;
ALTER TABLE "permission_actions" ENABLE ROW LEVEL SECURITY;