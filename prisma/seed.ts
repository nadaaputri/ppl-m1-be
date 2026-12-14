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

// Data awal hak akses generik: satu modul beserta satu domainnya (satu modul = satu domain).
// Modul dan domain lain ditambahkan lewat UI Katalog hak akses.
// Katalog hak akses (slug domain.entitas.aksi) tidak lagi di-seed di sini,
// karena sekarang didaftarkan modul lewat UI lalu di-acc (status pending -> approved).
const PERMISSION_MODULES = [
  { code: "identify-access", name: "Identify & Access Management" },
];

const PERMISSION_DOMAINS = [
  {
    code: "iam",
    name: "Identitas dan Akses",
    description: "Pengelolaan akun, peran, divisi, hak akses, dan audit log",
    moduleCode: "identify-access",
  },
];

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

  // Urutan penting: modul dulu, baru domain (domain merujuk ke modul lewat FK).
  // code adalah PK, jadi upsert aman dijalankan berulang. Data yang sudah ada tidak ditimpa.
  for (const m of PERMISSION_MODULES) {
    await prisma.permissionModule.upsert({
      where: { code: m.code },
      update: {},
      create: m,
    });
  }
  for (const d of PERMISSION_DOMAINS) {
    await prisma.permissionDomain.upsert({
      where: { code: d.code },
      update: {},
      create: d,
    });
  }

  console.log("Seeder selesai: role, akun admin awal, modul identify-access, dan domain iam siap.");
}

main()
  .catch((e) => {
    console.error(e);
    process.exit(1);
  })
  .finally(async () => {
    await prisma.$disconnect();
  });