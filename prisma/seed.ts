import "dotenv/config";
import { PrismaPg } from "@prisma/adapter-pg";
import bcrypt from "bcryptjs";
import { PrismaClient } from "../generated/prisma/client";

const adapter = new PrismaPg({ connectionString: process.env.DATABASE_URL! });
const prisma = new PrismaClient({ adapter });

// Peran bawaan platform, dipakai bersama oleh semua partner. code dipakai di token, name untuk tampilan.
const ROLES = [
  { code: "administrator", name: "Administrator" },
  { code: "manajer", name: "Manajer" },
  { code: "partner", name: "Partner" },
  { code: "customer", name: "Customer" },
];

// Hak akses milik M1 sendiri (modul identity-access, domain iam), format domain.entitas.aksi.
// Hak akses modul lain TIDAK ditulis di sini: tiap modul mendaftarkannya lewat Katalog Hak Akses.
const M1_MODULE = { code: "identity-access", name: "Identity & Access (M1)" };
const M1_DOMAIN = {
  code: "iam",
  name: "Identity & Access Management",
  description: "Identitas, autentikasi, akun, peran, hak akses, audit log",
};

const PERMISSIONS = [
  { code: "iam.user.view", name: "View User", description: "Melihat daftar dan detail akun pengguna" },
  { code: "iam.user.create", name: "Create User", description: "Menambah akun pengguna" },
  { code: "iam.user.edit", name: "Edit User", description: "Mengubah data akun pengguna" },
  { code: "iam.user.deactivate", name: "Deactivate User", description: "Menonaktifkan akun pengguna" },
  { code: "iam.role.view", name: "View Role", description: "Melihat daftar peran dan izinnya" },
  { code: "iam.role.create", name: "Create Role", description: "Membuat peran baru" },
  { code: "iam.role.assign", name: "Assign Role Permission", description: "Mengatur izin peran" },
  { code: "iam.division.view", name: "View Division", description: "Melihat daftar divisi" },
  { code: "iam.division.create", name: "Create Division", description: "Membuat divisi baru" },
  { code: "iam.audit-log.view", name: "View Audit Log", description: "Melihat audit log aktivitas pengguna" },
  { code: "iam.permission.submit", name: "Submit Permission", description: "Mendaftarkan domain, aksi kustom, dan hak akses milik modul sendiri" },
  { code: "iam.permission.manage", name: "Manage Permission Registry", description: "Mengelola modul pengaju, domain, dan persetujuan aksi kustom" },
];

// Izin M1 (iam.*) per peran bawaan platform. Kunci = roles.code.
// Izin iam.* pada peran ini disamakan persis dengan daftar di bawah: yang tidak ada di daftar
// dicabut. Izin modul lain (mis. billing.*) yang dipasang lewat aplikasi tidak disentuh.
// iam.permission.* tidak diberikan ke peran: hak itu melekat pada super admin dan admin modul.
//
// Partner adalah penjual yang mendaftar lewat M3 dan memilih satu unit usaha. Ia tidak
// mengelola akun, peran, atau divisi; cukup melihat audit log miliknya sendiri.
// Izin berjualan didaftarkan M4 lewat Katalog Hak Akses lalu dipasang super admin.
const ROLE_GRANTS: Record<string, string[]> = {
  partner: ["iam.audit-log.view"],
};

async function main() {
  const email = process.env.ADMIN_EMAIL;
  const name = process.env.ADMIN_NAME ?? "Administrator";
  const password = process.env.ADMIN_PASSWORD;

  if (!email || !password) {
    throw new Error("ADMIN_EMAIL dan ADMIN_PASSWORD wajib diisi di .env");
  }
  if (
    password.length < 8 ||
    !/[A-Za-z]/.test(password) ||
    !/\d/.test(password) ||
    password.toLowerCase() === email.toLowerCase()
  ) {
    throw new Error("Kata sandi admin harus minimal 8 karakter, berisi huruf dan angka, dan tidak sama dengan email");
  }

  // roles.code unik global, jadi upsert bisa dipakai. Peran yang sudah ada tidak ditimpa.
  for (const role of ROLES) {
    await prisma.role.upsert({
      where: { code: role.code },
      update: {},
      create: role,
    });
  }

  const adminRole = await prisma.role.findUniqueOrThrow({
    where: { code: "administrator" },
  });

  // cost 10 = bcrypt.DefaultCost di backend Go
  const passwordHash = await bcrypt.hash(password, 10);

  await prisma.user.upsert({
    where: { email },
    update: {}, // akun yang sudah ada tidak ditimpa
    create: {
      email,
      passwordHash,
      name,
      roleId: adminRole.id,
      isSuperAdmin: true, // staf platform Araya (partner_id NULL)
      isActive: true,
    },
  });

  // Katalog izin: code adalah PK, jadi upsert aman dijalankan berulang
  await prisma.permissionModule.upsert({
    where: { code: M1_MODULE.code },
    update: {},
    create: M1_MODULE,
  });
  await prisma.permissionDomain.upsert({
    where: { code: M1_DOMAIN.code },
    update: {},
    create: { ...M1_DOMAIN, moduleCode: M1_MODULE.code },
  });
  for (const p of PERMISSIONS) {
    const [domainCode, , actionCode] = p.code.split(".");
    const data = {
      name: p.name,
      description: p.description,
      domainCode,
      actionCode,
      moduleCode: M1_MODULE.code,
      status: "approved" as const,
    };
    await prisma.permission.upsert({
      where: { code: p.code },
      update: data,
      create: { code: p.code, ...data },
    });
  }

  // Pemberian izin ke peran bawaan. Cek dulu semua kode ada di katalog (pengaman salah ketik).
  const known = new Set(PERMISSIONS.map((p) => p.code));
  for (const [roleCode, codes] of Object.entries(ROLE_GRANTS)) {
    for (const c of codes) {
      if (!known.has(c)) {
        throw new Error(`Izin "${c}" untuk peran "${roleCode}" tidak ada di katalog PERMISSIONS`);
      }
    }
    const role = await prisma.role.findUniqueOrThrow({
      where: { code: roleCode },
    });
    await prisma.rolePermission.deleteMany({
      where: { roleId: role.id, permissionCode: { startsWith: "iam.", notIn: codes } },
    });
    await prisma.rolePermission.createMany({
      data: codes.map((c) => ({ roleId: role.id, permissionCode: c })),
      skipDuplicates: true,
    });
  }

  console.log("Seeder selesai: role, akun admin awal, dan katalog izin siap.");
}

main()
  .catch((e) => {
    console.error(e);
    process.exit(1);
  })
  .finally(async () => {
    await prisma.$disconnect();
  });