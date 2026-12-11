// Data UJI: izin M4 (Penjualan) lama yang ditulis ulang ke format kontrak domain.entitas.aksi.
// Hanya untuk database lokal. Di lingkungan bersama, M4 mendaftarkan sendiri hak aksesnya
// lewat Katalog Hak Akses. Jalankan setelah seed utama: npx tsx prisma/seed-m4-testing.ts
import "dotenv/config";
import { PrismaPg } from "@prisma/adapter-pg";
import { PrismaClient } from "../generated/prisma/client";

const url = new URL(process.env.DATABASE_URL!);
if (!["localhost", "127.0.0.1"].includes(url.hostname)) {
  throw new Error(`Data uji hanya boleh diisi ke database lokal, bukan ${url.hostname}`);
}

const prisma = new PrismaClient({
  adapter: new PrismaPg({ connectionString: process.env.DATABASE_URL! }),
});

const MODULE = { code: "sales-management", name: "Manajemen Penjualan (M4)" };
// Satu modul hanya memiliki satu domain bisnis, jadi semua hak akses M4 memakai domain billing.
const DOMAINS = [
  { code: "billing", name: "Billing", description: "Produk, pelanggan, quotation, invoice, pembayaran, order, pajak, laporan" },
];

// Komentar di kanan = kode lama yang digantikan.
const PERMISSIONS = [
  { code: "billing.product.view", name: "View Product", description: "Melihat katalog produk dan jasa" }, // m4.products.read
  { code: "billing.product.manage", name: "Manage Product", description: "Menambah, mengubah, dan menonaktifkan produk dan jasa" }, // m4.products.manage
  { code: "billing.customer.view", name: "View Customer", description: "Melihat daftar dan detail pelanggan" }, // m4.customers.read
  { code: "billing.customer.manage", name: "Manage Customer", description: "Menambah dan mengubah data pelanggan" }, // m4.customers.manage
  { code: "billing.quotation.view", name: "View Quotation", description: "Melihat penawaran harga" }, // m4.quotations.read
  { code: "billing.quotation.manage", name: "Manage Quotation", description: "Membuat dan mengubah draf penawaran harga" }, // m4.quotations.manage
  { code: "billing.quotation.approve", name: "Approve Quotation", description: "Menyetujui atau menolak penawaran harga" }, // m4.quotations.approve
  { code: "billing.invoice.view", name: "View Invoice", description: "Melihat daftar dan detail faktur tagihan" }, // m4.invoices.read
  { code: "billing.invoice.create", name: "Create Invoice", description: "Menerbitkan faktur tagihan dari penawaran" }, // m4.invoices.manage
  { code: "billing.order.view", name: "View Order", description: "Melihat daftar dan riwayat pesanan" }, // m4.orders.read
  { code: "billing.order.create", name: "Create Order", description: "Membuat pesanan dari keranjang belanja" }, // m4.orders.create
  { code: "billing.order.manage", name: "Manage Order", description: "Memproses, menyelesaikan, atau membatalkan pesanan" }, // m4.orders.manage
  { code: "billing.payment.pay", name: "Pay Invoice", description: "Memulai dan memproses pembayaran tagihan" }, // m4.payments.manage
  { code: "billing.tax.manage", name: "Manage Tax", description: "Mengatur tarif pajak penjualan" }, // m4.taxes.manage
  { code: "billing.report.view", name: "View Sales Report", description: "Melihat ringkasan penjualan dan laporan dashboard" }, // m4.reports.read
];

const ROLE_GRANTS: Record<string, string[]> = {
  administrator: PERMISSIONS.map((p) => p.code),
  partner: PERMISSIONS.map((p) => p.code).filter(
    (c) => !["billing.order.create", "billing.payment.pay", "billing.tax.manage"].includes(c),
  ),
  customer: [
    "billing.product.view",
    "billing.order.create",
    "billing.order.view",
    "billing.invoice.view",
    "billing.payment.pay",
  ],
};

async function main() {
  await prisma.permissionModule.upsert({ where: { code: MODULE.code }, update: {}, create: MODULE });
  for (const d of DOMAINS) {
    await prisma.permissionDomain.upsert({
      where: { code: d.code },
      update: {},
      create: { ...d, moduleCode: MODULE.code },
    });
  }
  for (const p of PERMISSIONS) {
    const [domainCode, , actionCode] = p.code.split(".");
    const data = {
      name: p.name,
      description: p.description,
      domainCode,
      actionCode,
      moduleCode: MODULE.code,
      status: "approved" as const,
    };
    await prisma.permission.upsert({
      where: { code: p.code },
      update: data,
      create: { code: p.code, ...data },
    });
  }
  for (const [roleCode, codes] of Object.entries(ROLE_GRANTS)) {
    const role = await prisma.role.findUniqueOrThrow({ where: { code: roleCode } });
    await prisma.rolePermission.createMany({
      data: codes.map((c) => ({ roleId: role.id, permissionCode: c })),
      skipDuplicates: true,
    });
  }
  console.log(`Data uji M4 selesai: ${PERMISSIONS.length} hak akses.`);
}

main()
  .catch((e) => {
    console.error(e);
    process.exit(1);
  })
  .finally(async () => {
    await prisma.$disconnect();
  });
