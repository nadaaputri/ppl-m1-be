# Catatan untuk Backend M1: Registry Hak Akses Lintas Modul

> **Untuk:** tim backend M1  
> **Dari:** tim frontend M1  
> **Acuan:** [`docs/kontrak-standar-fitur-hak-akses.md`](./kontrak-standar-fitur-hak-akses.md) (Kontrak Standar Slug RBAC **v1.2**) dan spesifikasi backend saat ini (`openapi.yaml` v1.1.0)  
> **Status frontend:** UI sudah jadi dan berjalan memakai **backend tiruan (mock)** di browser. Begitu endpoint di dokumen ini tersedia, frontend cukup mematikan mock (`VITE_PERMISSION_MOCK=false`).

---

## Daftar isi

1. [Ringkasan singkat](#1-ringkasan-singkat)
2. [Latar belakang dan alur bisnis](#2-latar-belakang-dan-alur-bisnis)
3. [Perubahan pada yang sudah ada](#3-perubahan-pada-yang-sudah-ada)
4. [Model data baru](#4-model-data-baru)
5. [Aturan validasi (wajib sama dengan frontend)](#5-aturan-validasi-wajib-sama-dengan-frontend)
6. [Aturan otorisasi](#6-aturan-otorisasi)
7. [Endpoint baru](#7-endpoint-baru)
8. [Siklus status](#8-siklus-status)
9. [Format galat](#9-format-galat)
10. [Hal yang perlu diperhatikan](#10-hal-yang-perlu-diperhatikan)
11. [Pertanyaan yang perlu diputuskan bersama](#11-pertanyaan-yang-perlu-diputuskan-bersama)
12. [Urutan pengerjaan dan checklist](#12-urutan-pengerjaan-dan-checklist)
13. [Lampiran: lokasi kode frontend](#13-lampiran-lokasi-kode-frontend)

---

## 1. Ringkasan singkat

Kita butuh fitur **registry hak akses**: tim modul lain (yang modulnya belum kita ketahui) bisa **mendaftarkan sendiri** domain bisnis, aksi, dan hak akses (permission slug) mereka ke M1, dengan format `domain.entitas.aksi`. Slug yang disetujui lalu bisa dipasang ke peran dan dikirim dalam klaim `permissions` di JWT.

Yang perlu dikerjakan backend:

| Prioritas | Pekerjaan |
|---|---|
| **P0** | Tabel baru: modul pengaju, domain, aksi kustom, hak akses registry. |
| **P0** | 11 endpoint baru di bawah `/permission-registry` (Bagian 7). |
| **P0** | `GET /me` menambah field `module` dan `permissions`. |
| **P0** | Katalog `/permissions` dan `permission_codes` pada `/roles` memakai slug registry (yang **disetujui**), bukan katalog lama `m1.*`. |
| **P0** | Jenis akun baru: **admin modul** (bukan super admin) yang hanya boleh mengakses registry untuk modulnya sendiri. |
| **P1** | JWT memuat klaim `permissions` (array slug) sesuai kontrak Bagian 6.2. |
| **P1** | Migrasi kode izin lama (`m1.users.read`, dst.) ke format kontrak (`iam.user.view`, dst.). |
| **P2** | Rekomendasi keamanan JWT dari kontrak: RS256, `iss`/`aud`, masa berlaku pendek (Bagian 10). |

---

## 2. Latar belakang dan alur bisnis

### 2.1 Aktor

| Aktor | Cara dikenali | Yang boleh dilakukan |
|---|---|---|
| **Super admin** | `is_super_admin = true` | Semuanya: kelola modul pengaju dan admin modul, tambah domain/hak akses atas nama modul mana pun, tangguhkan domain, setujui/tolak aksi kustom, pasang hak akses ke peran. |
| **Admin modul** | Akun biasa yang ditunjuk sebagai admin satu modul pengaju | Hanya membuka Katalog Hak Akses. Mendaftarkan domain, aksi kustom, dan hak akses **untuk modulnya sendiri**. Melihat seluruh katalog (agar memakai ulang slug yang sudah ada), tapi hanya boleh mengubah/menghapus milik modulnya. |
| **Pengguna lain** | Tidak keduanya | Tidak punya akses registry. |

### 2.2 Alur

```
Super admin                          Admin modul                         Super admin
───────────                          ───────────                         ───────────
1. Buat akun di /users
2. Buat modul pengaju + tunjuk
   akun tadi sebagai admin modul
                                     3. Login → diarahkan ke
                                        /admin/permissions
                                     4. Daftarkan domain bisnis
                                        (langsung AKTIF bila valid)
                                     5. Daftarkan hak akses
                                        (form satuan / impor JSON)
                                        - admin modul   → selalu PENDING
                                        - super admin   → APPROVED
                                          (PENDING bila aksi kustom
                                          belum disetujui)
                                                                         6. Tinjau aksi kustom
                                                                            reject  → hak akses pending ikut REJECTED
                                                                         6b. Tinjau hak akses PENDING
                                                                            approve / reject per slug
                                                                         7. Pasang hak akses APPROVED
                                                                            ke peran (/roles)
                                                                         8. Pengguna dengan peran itu
                                                                            menerima slug di JWT/`/me`
```

### 2.3 Keputusan desain yang sudah disepakati tim (MVP)

1. **Domain dibuat sendiri oleh modul** (kontrak v1.2 Bagian 3); lima domain v1.1 kini hanya domain referensi. Domain **langsung aktif** bila lolos validasi. Super admin bisa **menangguhkan** domain.
2. **Satu modul hanya punya satu domain**, dan **satu domain hanya dimiliki satu modul** (revisi 11 Desember 2026; sebelumnya satu modul boleh banyak domain).
3. **Aksi:** 25 aksi standar kontrak (Bagian 2.5) langsung boleh dipakai. **Aksi kustom** harus disetujui super admin dulu; selama menunggu, hak akses yang memakainya berstatus `pending`.
   - **Revisi 11 Desember 2026:** hak akses yang diajukan **admin modul selalu `pending`** dan disetujui/ditolak **super admin** lewat `POST /permissions/{slug}/approve|reject`. Pendaftaran oleh super admin langsung `approved` bila aksinya standar atau kustom `approved`. Menyetujui aksi kustom **tidak** ikut menyetujui hak akses; menolaknya ikut menolak hak akses `pending` yang memakainya. Hak akses `rejected` boleh dihapus lalu diajukan ulang.
4. **Hanya hak akses berstatus `approved`** yang boleh dipasang ke peran dan masuk JWT.
5. **Slug tidak bisa diubah** setelah terdaftar (identitas global, kontrak Bagian 4.5). Yang bisa diubah hanya `name` dan `description`.
6. **Registrasi bersifat atomik:** satu entri gagal berarti seluruh payload ditolak (kontrak Bagian 5.3, "dikembalikan untuk diperbaiki").

---

## 3. Perubahan pada yang sudah ada

### 3.1 `GET /me`: tambah `module` dan `permissions`

Saat ini spesifikasi menyebut *"Respons profil ini tidak mengembalikan array permissions."* Frontend butuh dua field baru:

```json
{
  "success": true,
  "data": {
    "user_id": 42,
    "name": "Budi",
    "role": "admin_logistik",
    "division": null,
    "partner_id": null,
    "unit_usaha_id": null,
    "is_super_admin": false,
    "module": "logistics-management",
    "permissions": ["iam.permission.submit", "logistics.shipment.view"]
  }
}
```

| Field | Tipe | Aturan |
|---|---|---|
| `module` | `string \| null` | Kode modul pengaju bila akun ini admin modul; `null` untuk akun lain (termasuk super admin). |
| `permissions` | `string[]` | Gabungan **tanpa duplikat** dari: (a) slug `approved` yang terpasang di peran akun, (b) `iam.permission.submit` bila akun adalah admin modul, (c) `iam.permission.submit` + `iam.permission.manage` bila super admin. Tanpa izin → `[]`, **bukan** `null` (kontrak Bagian 6.2). |

Frontend memakai `permissions` untuk menampilkan menu dan rute (`iam.permission.submit` membuka Katalog Hak Akses) dan `module` untuk mengunci form ke modul admin tersebut.

### 3.2 Dua permission slug milik M1 sendiri

Daftarkan (seed) dua slug ini di registry, milik modul `identity-access`, domain `iam`:

| Slug | Untuk | Arti |
|---|---|---|
| `iam.permission.submit` | Admin modul dan super admin | Mendaftarkan domain, aksi kustom, dan hak akses milik modul sendiri. |
| `iam.permission.manage` | Super admin | Mengelola modul pengaju, menangguhkan domain, menyetujui/menolak aksi kustom. |

> Kami memakai `submit`, bukan `register`, karena `register` tidak ada di kosakata aksi standar kontrak.

### 3.3 Katalog `/permissions` dan penetapan izin peran

Saat ini:

- `POST /roles` dan `PUT /roles/{id}/permissions` menolak kode di luar katalog lama (`422`, `"Permission tidak terdaftar"`).
- `GET /permissions` hanya membaca katalog bawaan dan *"Tidak ada endpoint publik untuk mendaftarkan permission baru."*

Yang perlu diubah:

1. **Sumber katalog = registry.** `permission_codes` pada `POST /roles` dan `PUT /roles/{id}/permissions` harus divalidasi terhadap **registry dengan status `approved`**.
   - Kode tidak ada → `422`, `fields.permission_codes: "Permission tidak terdaftar"`.
   - Kode ada tapi `pending`/`rejected` → `422`, `fields.permission_codes: "Permission belum disetujui"`.
   - Duplikat → `422`, `fields.permission_codes: "Terdapat kode permission duplikat"` (sudah ada).
2. **`GET /permissions` tetap ada untuk kompatibilitas**, tapi datanya diambil dari registry (`approved`), dengan bentuk lama ditambah `name`:
   ```json
   { "code": "partner.vendor.verify", "module": "partner-management", "name": "Verify Vendor", "description": "Melakukan verifikasi data vendor" }
   ```
3. **Batas `per_page` 100.** Form peran memuat seluruh hak akses yang bisa dipilih dalam satu permintaan. Kalau jumlahnya bisa melebihi 100, sediakan salah satu dari:
   - `GET /permission-registry/permissions?status=approved&per_page=500` (naikkan batas khusus endpoint ini), atau
   - endpoint tanpa paginasi `GET /permission-registry/permissions/assignable`.
   
   Kabari kami mana yang dipilih.
4. **Jumlah pemakaian.** Field `role_count` pada hak akses registry dihitung dari tabel penetapan izin peran (`role_permissions`). Ini dipakai untuk mencegah hapus (Bagian 7.5).

> **Catatan mock saat ini:** karena backend belum menerima slug registry, frontend (mode mock) membuat peran di backend asli dengan `permission_codes: []`, lalu menyimpan penetapan izinnya di localStorage. Setelah poin 3.3 selesai, perilaku itu dihapus dan semuanya lewat `/roles` lagi.

### 3.4 Migrasi kode izin lama

Kode lama seperti `m1.users.read` dan `m1.audit.read` **melanggar kontrak**: segmen pertama adalah kode modul (`m1`) dan `read` bukan kosakata standar (harusnya `view`).

Usulan pemetaan di bawah: hanya `m1.users.read` dan `m1.audit.read` yang terlihat di `openapi.yaml`. **Baris lain adalah dugaan kami**; cocokkan dengan daftar lengkap di seed katalog backend, dan tambahkan baris untuk kode yang belum tercantum.

| Kode lama | Slug baru |
|---|---|
| `m1.users.read` | `iam.user.view` |
| `m1.users.create` | `iam.user.create` |
| `m1.users.update` | `iam.user.edit` |
| `m1.users.delete` / nonaktifkan | `iam.user.deactivate` |
| `m1.roles.read` | `iam.role.view` |
| `m1.roles.create` | `iam.role.create` |
| `m1.roles.permissions` / atur izin peran | `iam.role.assign` |
| `m1.divisions.read` | `iam.division.view` |
| `m1.divisions.create` | `iam.division.create` |
| `m1.audit.read` | `iam.audit-log.view` |

Langkah migrasi:

1. Seed slug baru ke registry (modul `identity-access`, domain `iam`, status `approved`).
2. Ubah penetapan izin peran yang sudah ada dari kode lama ke slug baru (dalam satu transaksi migrasi).
3. Ubah pengecekan di kode backend, misalnya route audit partner yang memeriksa `m1.audit.read`.
4. Hapus kode lama.

### 3.5 Middleware otorisasi berbasis permission

Saat ini semua endpoint manajemen hanya untuk super admin. Endpoint `/permission-registry/*` juga harus terbuka untuk **admin modul**. Usulan:

- Middleware `requirePermission("iam.permission.submit")` untuk endpoint registry umum.
- Middleware `requirePermission("iam.permission.manage")` (atau `requireSuperAdmin`) untuk endpoint khusus super admin.
- Setelah lolos middleware, **cek kepemilikan modul di handler** (Bagian 6).
- Endpoint lain (`/users`, `/roles`, `/divisions`, `/audit-logs`) **tetap khusus super admin**. Admin modul harus menerima `403` di sana.

---

## 4. Model data baru

Nama tabel dan kolom hanya usulan; silakan disesuaikan dengan konvensi backend. Yang penting adalah **constraint**-nya.

### 4.1 `permission_modules` (modul pengaju)

| Kolom | Tipe | Catatan |
|---|---|---|
| `code` | varchar(30) **PK** | kebab-case, mis. `partner-management`. Tidak bisa diubah. |
| `name` | varchar(100) | wajib |
| `admin_user_id` | bigint NULL **UNIQUE** → `users.id` | satu akun maksimal admin **satu** modul |
| `created_at`, `updated_at` | timestamptz | |

### 4.2 `permission_domains`

| Kolom | Tipe | Catatan |
|---|---|---|
| `code` | varchar(30) **PK** | segmen pertama slug, unik global |
| `name` | varchar(100) | wajib |
| `description` | text NULL | |
| `module_code` | varchar(30) → `permission_modules.code` | pemilik |
| `status` | enum `active` \| `suspended` | MVP: dibuat langsung `active` |
| `created_at`, `updated_at` | timestamptz | |

### 4.3 `permission_actions` (aksi kustom saja)

Aksi standar (25 kata) **tidak perlu disimpan di tabel ini**; cukup sebagai konstanta di kode, lalu digabung saat menyusun respons. Kalau lebih mudah menyimpan semuanya dalam satu tabel, tambahkan kolom `is_standard`.

| Kolom | Tipe | Catatan |
|---|---|---|
| `code` | varchar(30) **PK** | unik global; tidak boleh sama dengan aksi standar |
| `description` | varchar(255) | arti aksi, wajib |
| `module_code` | varchar(30) → `permission_modules.code` | modul pengusul |
| `status` | enum `pending` \| `approved` \| `rejected` | |
| `reviewed_by` | bigint NULL → `users.id` | disarankan, untuk audit |
| `reviewed_at` | timestamptz NULL | |
| `created_at` | timestamptz | |

### 4.4 `registry_permissions` (hak akses)

| Kolom | Tipe | Catatan |
|---|---|---|
| `slug` | varchar(100) **PK** | `domain.entitas.aksi`, unik global, **tidak bisa diubah** |
| `domain_code` | varchar(30) → `permission_domains.code` | harus sama dengan segmen 1 slug |
| `entity` | varchar(30) | segmen 2 (opsional disimpan terpisah, memudahkan query) |
| `action_code` | varchar(30) | segmen 3 |
| `module_code` | varchar(30) → `permission_modules.code` | modul pengaju; harus pemilik domain |
| `name` | varchar(100) | wajib, mis. `Verify Vendor` |
| `description` | varchar(255) | wajib |
| `status` | enum `approved` \| `pending` \| `rejected` | turunan dari status aksi saat didaftarkan |
| `created_at`, `updated_at` | timestamptz | |

### 4.5 Penetapan izin peran

Tabel penghubung peran↔permission yang sudah ada cukup diarahkan ke `registry_permissions.slug`, dengan FK `ON DELETE RESTRICT` agar hak akses yang masih dipakai peran tidak bisa terhapus.

### 4.6 Seed awal

| Data | Isi |
|---|---|
| Modul | `identity-access`, nama "Identity & Access (M1)", tanpa admin. |
| Domain | `iam` milik `identity-access`, `active`. |
| Hak akses | Semua slug hasil migrasi Bagian 3.4, ditambah `iam.permission.submit` dan `iam.permission.manage` (status `approved`). |

> Contoh data `partner-management` / `partner.*` di mock frontend **hanya untuk demo**; jangan di-seed di backend.

---

## 5. Aturan validasi (wajib sama dengan frontend)

Frontend sudah memvalidasi semua aturan ini di [`src/features/permissions/contract.ts`](../src/features/permissions/contract.ts) agar pengguna melihat galat lebih awal. **Backend tetap penentu akhir** dan wajib menjalankan aturan yang sama. Kalau ada aturan yang diubah, kabari kami supaya kedua sisi tetap sama.

### 5.1 Pola dasar

| Untuk | Regex / aturan |
|---|---|
| Slug (kontrak Bagian 2.3) | `^[a-z0-9-]+\.[a-z0-9-]+\.[a-z0-9-]+$`, tepat 3 segmen |
| Kode domain, aksi kustom, modul | `^[a-z0-9]+(-[a-z0-9]+)*$` (tanda hubung tidak di awal/akhir atau berurutan), maks. **30** karakter |
| Entitas (segmen 2) | `^[a-z0-9-]+$`. Tanda hubung di tepi atau berurutan hanya peringatan di frontend; backend boleh menolak atau menerima, asal konsisten. |

### 5.2 Domain baru (`POST /domains`)

Tolak (`422`, `fields.code`) bila:

1. Tidak cocok pola kode / lebih dari 30 karakter.
2. Berbentuk kode modul: `^m\d+$` (mis. `m3`). Pesan: *"adalah kode modul; gunakan nama domain bisnis"*.
3. Berakhiran nama layanan/repositori: `-(service|svc|api|app|fe|be|frontend|backend|repo|module)$`.
4. Merupakan **alias** dari kontrak Bagian 3: `auth`→`iam`, `tenant`→`organization`, `finance`→`billing`, `catalog`→`storefront`. Pesan menyarankan nama kanonisnya.
5. Sudah dimiliki modul lain. Pesan: *"Domain 'x' sudah dimiliki modul y"*.
6. Modul pemilik tidak terdaftar (`fields.module`).
7. `name` kosong (`fields.name`).

Domain yang **mirip** domain lain (jarak edit ≤ 2, atau salah satu memuat yang lain, untuk kode ≥ 4 huruf) hanya diberi **peringatan** di frontend dan **tidak** perlu ditolak backend.

### 5.3 Aksi

**Sinonim yang selalu ditolak**, dengan saran aksi standarnya:

| Sinonim | Gunakan |
|---|---|
| `read`, `list`, `show`, `get`, `detail`, `see`, `search` | `view` |
| `add`, `new`, `insert` | `create` |
| `remove`, `destroy`, `erase` | `delete` |
| `modify`, `change` | `edit` |
| `accept` | `approve` |
| `decline`, `deny` | `reject` |
| `send` | `submit` |
| `enable` / `disable` | `activate` / `deactivate` |
| `grant` / `unassign` | `assign` / `revoke` |

**Aksi standar (25):** `view, create, edit, delete, manage, verify, suspend, activate, deactivate, approve, reject, submit, update, export, import, pay, checkout, cancel, assign, revoke, restore, download, upload, publish, archive`.

**Usulan aksi kustom (`POST /actions`)** ditolak bila:
- tidak cocok pola kode,
- termasuk sinonim di atas,
- sama dengan aksi standar,
- sudah ada (apa pun statusnya: `approved`, `pending`, atau `rejected`),
- `description` kosong,
- modul tidak terdaftar.

### 5.4 Registrasi hak akses (`POST /permissions`), per entri

Untuk modul pengaju `M` dan setiap entri:

1. Slug cocok regex dan tepat 3 segmen.
2. `name`, `description`, dan `domain` tidak kosong.
3. Field `domain` sama dengan segmen 1 slug.
4. Domain terdaftar, berstatus `active`, dan **dimiliki modul `M`**.
5. Aksi (segmen 3):
   - aksi standar atau kustom `approved` → entri berstatus **`approved`** bila pengirimnya super admin, **`pending`** bila admin modul;
   - sinonim → **tolak**;
   - kustom `rejected` → **tolak**;
   - kustom `pending` → entri berstatus **`pending`**;
   - belum dikenal → **buat aksi kustom baru `pending`** (`description` diambil dari `action_description` entri; kalau kosong pakai teks bawaan) dan entri berstatus **`pending`**.
6. Slug belum terdaftar (`409`) dan tidak duplikat di dalam payload yang sama (`422`).

Tingkat payload:
- `version` wajib (saat ini `"1.0"`),
- `module` wajib dan terdaftar,
- `permissions` berupa array dan tidak kosong.

---

## 6. Aturan otorisasi

Penyembunyian tombol di frontend **hanya tampilan**. Backend **wajib** menegakkan aturan ini berdasarkan JWT.

| Endpoint | Super admin | Admin modul `M` | Lainnya |
|---|---|---|---|
| `GET /reference`, `GET /permissions` | ✅ | ✅ (lihat semua) | 403 |
| `POST /permissions` | ✅ modul apa pun | ✅ hanya bila `payload.module = M` | 403 |
| `PATCH` / `DELETE /permissions/{slug}` | ✅ | ✅ hanya bila hak akses milik `M` | 403 |
| `POST /domains` | ✅ modul apa pun | ✅ hanya bila `module = M` | 403 |
| `PATCH /domains/{code}/status` | ✅ | ❌ 403 | 403 |
| `POST /actions` | ✅ modul apa pun | ✅ hanya bila `module = M` | 403 |
| `POST /actions/{code}/approve\|reject` | ✅ | ❌ 403 | 403 |
| `POST /permissions/{slug}/approve\|reject` | ✅ | ❌ 403 | 403 |
| `POST` / `PATCH /modules` | ✅ | ❌ 403 | 403 |

Pesan 403 untuk pelanggaran kepemilikan: *"Anda hanya boleh mengelola data modul {M}"*.

---

## 7. Endpoint baru

Semua endpoint di bawah prefix `/api/m1/v1/permission-registry`, memakai envelope standar M1 `{ success, data, meta?, error? }`, timestamp ISO 8601 (+07:00), dan `Authorization: Bearer <jwt>`.

> Slug mengandung titik (mis. `partner.vendor.verify`) dan dikirim di path apa adanya (frontend memakai `encodeURIComponent`, yang tidak mengubah titik). Pastikan router tidak memperlakukan `.verify` sebagai ekstensi file.

### 7.1 `GET /reference`: data acuan registry

Satu panggilan untuk dropdown, validasi di form, dan tab Domain/Aksi/Modul. Datanya kecil, jadi **tanpa paginasi**.

**Akses:** super admin, admin modul.

**Respons 200**
```json
{
  "success": true,
  "data": {
    "modules": [
      {
        "code": "partner-management",
        "name": "Manajemen Mitra",
        "admin_user_id": 42,
        "admin_name": "Budi",
        "domain_count": 1,
        "permission_count": 4,
        "created_at": "2026-11-20T15:00:00+07:00"
      }
    ],
    "domains": [
      {
        "code": "partner",
        "name": "Partner",
        "description": "Kemitraan dan verifikasi vendor",
        "module": "partner-management",
        "status": "active",
        "permission_count": 4,
        "created_at": "2026-11-20T15:00:00+07:00"
      }
    ],
    "actions": [
      { "code": "view", "description": "Melihat atau membaca data", "is_standard": true, "module": null, "status": "approved", "permission_count": 12 },
      { "code": "blacklist", "description": "Memasukkan ke daftar hitam", "is_standard": false, "module": "partner-management", "status": "pending", "permission_count": 1 }
    ],
    "permissions": [
      { "slug": "partner.vendor.view", "domain": "partner", "module": "partner-management", "status": "approved" }
    ]
  }
}
```

Catatan:
- `actions` berisi **25 aksi standar + semua aksi kustom**. Aksi standar memakai `is_standard: true`, `module: null`, `status: "approved"`.
- `permissions` hanya ringkasan (index), dipakai frontend untuk cek duplikasi slug.
- `admin_name` diambil dari tabel pengguna.

### 7.2 `GET /permissions`: daftar hak akses (berhalaman)

**Akses:** super admin, admin modul.

**Query:** `page`, `per_page` (maks. 100), `q` (cari di slug/nama/deskripsi), `domain`, `module`, `status` (`approved|pending|rejected`). Parameter kosong tidak dikirim.

**Respons 200**
```json
{
  "success": true,
  "data": [
    {
      "slug": "partner.vendor.verify",
      "name": "Verify Vendor",
      "description": "Melakukan verifikasi data vendor",
      "domain": "partner",
      "module": "partner-management",
      "status": "approved",
      "role_count": 1,
      "created_at": "2026-11-20T15:00:00+07:00",
      "updated_at": "2026-11-20T15:00:00+07:00"
    }
  ],
  "meta": { "page": 1, "per_page": 15, "total": 1, "total_pages": 1 }
}
```

Urutan: berdasarkan `slug` (A–Z). `role_count` adalah jumlah peran yang memakai slug ini.

### 7.3 `POST /permissions`: registrasi hak akses (satuan maupun massal)

Form satuan dan impor JSON memakai **payload yang sama** (kontrak Bagian 4.2), ditambah field opsional `action_description` untuk aksi kustom baru.

**Akses:** super admin, admin modul (`module` harus modulnya sendiri).

**Request**
```json
{
  "version": "1.0",
  "module": "logistics-management",
  "permissions": [
    { "slug": "logistics.shipment.view", "name": "View Shipment", "description": "Melihat daftar pengiriman", "domain": "logistics" },
    {
      "slug": "logistics.shipment.dispatch",
      "name": "Dispatch Shipment",
      "description": "Memberangkatkan pengiriman",
      "domain": "logistics",
      "action_description": "Memberangkatkan barang ke kurir"
    }
  ]
}
```

**Respons 201**
```json
{
  "success": true,
  "data": {
    "registered": [
      { "slug": "logistics.shipment.view", "status": "approved", "...": "bentuk sama dengan 7.2" },
      { "slug": "logistics.shipment.dispatch", "status": "pending", "...": "..." }
    ]
  }
}
```

**Galat**

| Status | `error.code` | Kapan |
|---|---|---|
| 403 | `FORBIDDEN` | Admin modul mendaftarkan atas nama modul lain. |
| 409 | `PERMISSION_CONFLICT` | Ada slug yang sudah terdaftar. |
| 422 | `VALIDATION_ERROR` | Aturan Bagian 5.4 dilanggar. |

Galat per entri dikirim di `error.fields` dengan key **`permissions.{index}.slug`** (index mulai 0); beberapa pesan untuk satu entri digabung dengan `"; "`. Galat modul memakai key `module`. Contoh:

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Payload tidak sesuai kontrak hak akses",
    "fields": {
      "permissions.1.slug": "Aksi \"remove\" adalah sinonim; gunakan aksi standar \"delete\""
    }
  }
}
```

> **Wajib atomik:** jalankan dalam **satu transaksi**. Kalau satu entri gagal, tidak ada yang tersimpan, termasuk aksi kustom baru yang ikut dibuat.

### 7.4 `PATCH /permissions/{slug}`: ubah nama dan deskripsi

**Akses:** super admin, atau admin modul pemilik.

**Request:** `{ "name": "Verify Vendor", "description": "..." }` (keduanya wajib).

**Respons 200:** objek hak akses (bentuk 7.2).

**Galat:** `403` (bukan pemilik), `404` (`NOT_FOUND`), `422` (`name`/`description` kosong).

Slug, domain, modul, dan status **tidak bisa diubah** lewat endpoint ini.

### 7.5 `DELETE /permissions/{slug}`: hapus hak akses

**Akses:** super admin, atau admin modul pemilik.

**Respons 200:** `data: null`.

**Galat**
- `409 PERMISSION_IN_USE`: masih dipakai peran. Pesan: *"Hak akses masih dipakai N peran; cabut dari peran terlebih dahulu"* (kontrak Bagian 4.5 no. 5).
- `403`, `404`.

### 7.6 `POST /domains`: daftarkan domain

**Akses:** super admin (modul apa pun), admin modul (modulnya sendiri).

**Request:** `{ "module": "logistics-management", "code": "logistics", "name": "Logistik & Pengiriman", "description": null }`

**Respons 201:** objek domain (bentuk di 7.1), dengan `status: "active"` dan `permission_count: 0`.

**Galat:** `422` dengan key `code` / `name` / `module` (aturan 5.2), `403`.

### 7.7 `PATCH /domains/{code}/status`: tangguhkan / aktifkan domain

**Akses:** super admin saja.

**Request:** `{ "status": "suspended" }` atau `{ "status": "active" }`.

**Respons 200:** `data: null`.

Efek penangguhan: modul pemilik **tidak bisa mendaftarkan hak akses baru** di domain itu. Hak akses yang sudah ada **tidak berubah**: tetap `approved` dan tetap ada di JWT. Ini disengaja; lihat pertanyaan terbuka 11.4.

### 7.8 `POST /actions`: usulkan aksi kustom

**Akses:** super admin (modul apa pun), admin modul (modulnya sendiri).

**Request:** `{ "module": "logistics-management", "code": "dispatch", "description": "Memberangkatkan barang ke kurir" }`

**Respons 201:** objek aksi (bentuk di 7.1) dengan `status: "pending"`.

**Galat:** `422` dengan key `code` / `description` / `module` (aturan 5.3), `403`.

### 7.9 `POST /actions/{code}/approve` dan `POST /actions/{code}/reject`

**Akses:** super admin saja. Tanpa body.

**Respons 200:** `data: null`.

**Efek (dalam satu transaksi):**
- Status aksi menjadi `approved` / `rejected`.
- **Semua hak akses berstatus `pending` yang memakai aksi ini** ikut menjadi `approved` / `rejected`.
- Isi `reviewed_by` dan `reviewed_at`.

**Galat:** `404` (bukan aksi kustom), `409` bila aksi sudah tidak `pending` (disarankan).

### 7.10 `POST /modules`: tambah modul pengaju

**Akses:** super admin saja.

**Request:** `{ "code": "logistics-management", "name": "Manajemen Logistik", "admin_user_id": 42 }` (`admin_user_id` boleh `null`).

**Respons 201:** objek modul (bentuk di 7.1).

**Galat (`422`)**
- `code`: format salah, atau *"Kode modul sudah dipakai"*.
- `admin_user_id`: *"Akun ini sudah menjadi admin modul x"*, akun tidak ada/nonaktif, atau akun adalah super admin.

### 7.11 `PATCH /modules/{code}`: ubah nama atau admin modul

**Akses:** super admin saja.

**Request:** `{ "name": "...", "admin_user_id": 43 }` (`admin_user_id: null` berarti mencabut admin).

**Respons 200:** objek modul.

**Galat:** sama dengan 7.10 (kecuali `code`), ditambah `404`.

> Mengganti atau mencabut admin baru berlaku setelah akun tersebut **login ulang**, karena aksesnya dibawa di JWT/`/me`. Lihat 10.3.

---

## 8. Siklus status

```
Domain:        active ⇄ suspended                    (super admin)

Aksi kustom:   pending ──approve──▶ approved
                  └─────reject────▶ rejected          (final, tidak bisa diusulkan ulang)

Hak akses:     didaftarkan dengan aksi standar / kustom approved ─▶ approved
               didaftarkan dengan aksi kustom pending / baru     ─▶ pending
               pending ──(aksinya di-approve)──▶ approved
               pending ──(aksinya di-reject)───▶ rejected

Hanya hak akses `approved` yang boleh: dipasang ke peran, muncul di GET /permissions (katalog lama), dan masuk JWT/`/me`.
```

Hak akses `rejected` bisa dihapus pemiliknya, lalu didaftarkan ulang dengan aksi lain.

---

## 9. Format galat

Ikuti envelope M1 yang sudah ada. Frontend memetakan `error.fields` langsung ke field form, jadi **nama key penting**:

| Key `fields` | Dipakai di |
|---|---|
| `module`, `code`, `name`, `description` | form domain, aksi, modul |
| `admin_user_id` | form modul |
| `permissions.{i}.slug` | form tambah hak akses (index 0) dan impor JSON |
| `permission_codes` | form peran |

Kode galat yang dipakai frontend:

| `error.code` | Status |
|---|---|
| `VALIDATION_ERROR` | 422 |
| `PERMISSION_CONFLICT` | 409 |
| `PERMISSION_IN_USE` | 409 |
| `FORBIDDEN` | 403 |
| `NOT_FOUND` | 404 |
| `UNAUTHENTICATED` | 401 |

Pesan galat ditampilkan apa adanya ke pengguna, jadi tulis dalam **Bahasa Indonesia**.

---

## 10. Hal yang perlu diperhatikan

### 10.1 Konsistensi data dan konkurensi
- **Unique constraint** di database untuk `slug`, `domain.code`, `action.code`, `module.code`, dan `module.admin_user_id`. Jangan hanya mengandalkan pengecekan di kode, karena dua admin bisa mendaftarkan slug/domain yang sama di saat bersamaan. Ubah pelanggaran unique menjadi `409` / `422` yang ramah, bukan `500`.
- **Transaksi** untuk registrasi massal (7.3) dan peninjauan aksi (7.9).
- **Huruf kecil saja.** Tolak input berhuruf kapital; jangan diam-diam di-lowercase, supaya slug di kode modul lain sama persis.

### 10.2 Klaim `permissions` di JWT (kontrak Bagian 6)
- Klaim **wajib** bernama `permissions` (lowercase), array string, tanpa duplikat, `[]` bila kosong.
- Isinya sama dengan `permissions` di `/me` (3.1).
- **Ukuran token.** Kalau satu pengguna punya banyak slug dari banyak modul, header bisa melewati batas ukuran (umumnya sekitar 8 KB). Untuk sekarang aman; kalau jumlah slug sudah ratusan, pertimbangkan memfilter klaim per `aud` (modul tujuan).

### 10.3 Perubahan akses baru berlaku setelah login ulang
JWT bersifat stateless (kontrak Bagian 6.3). Penunjukan admin modul, penetapan izin peran, dan approve/reject aksi **tidak mengubah token yang sudah terbit**. Saat ini token berlaku **8 jam**, sedangkan kontrak meminta masa berlaku **singkat**. Usulan: perpendek (mis. 15–60 menit) dan sediakan refresh token, atau minimal dokumentasikan bahwa perubahan hak akses berlaku setelah login ulang.

### 10.4 Keamanan JWT untuk modul lain (rekomendasi kontrak)
Sekarang backend memakai **HS256**. Artinya modul lain yang ingin memverifikasi token sendiri harus memegang secret yang sama, sehingga mereka juga bisa *menerbitkan* token. Kontrak merekomendasikan:
- **RS256**: hanya M1 yang memegang private key; modul lain cukup public key. Idealnya disediakan endpoint **JWKS** (`/.well-known/jwks.json`) dengan `kid` agar kunci bisa dirotasi.
- Klaim `iss` dan `aud` diisi dan **divalidasi** oleh penerima, supaya token untuk modul A tidak dipakai di modul B.
- Denylist logout M1 tidak dibaca modul lain (sudah tercatat di spesifikasi). Masa berlaku pendek mengurangi dampaknya.

### 10.5 Audit log
Catat ke audit log M1 yang sudah ada:
- buat/ubah modul dan penunjukan admin,
- daftar/tangguhkan/aktifkan domain,
- usul/setujui/tolak aksi,
- daftar/ubah/hapus hak akses,
- perubahan izin peran.

Registry ini menentukan siapa boleh melakukan apa di seluruh platform, jadi jejaknya penting.

### 10.6 Admin modul dan halaman lain
- Admin modul **tidak boleh** mengakses `/users`, `/roles`, `/divisions`, `/audit-logs` (tetap `403`).
- Akun yang dijadikan admin modul sebaiknya bukan super admin (tolak di 7.10/7.11).
- Kalau akun admin modul dinonaktifkan, `module` di `/me` tidak relevan lagi karena login sudah ditolak; tidak perlu penanganan khusus.

---

## 11. Pertanyaan yang perlu diputuskan bersama

1. **Nama endpoint.** Semua path di Bagian 7 adalah usulan frontend. Kalau backend ingin nama lain, kabari kami; frontend cukup mengubah [`permissions.service.ts`](../src/features/permissions/services/permissions.service.ts).
2. **Katalog untuk form peran (3.3 poin 3):** naikkan `per_page` atau buat endpoint `assignable` tanpa paginasi?
3. **Hak akses berdimensi tenant/partner.** Peran sudah punya `partner_id`, tapi slug di JWT bersifat global. Kalau pengguna boleh `billing.invoice.view` di partner A tapi tidak di partner B, kontrak saat ini belum bisa menyatakannya. Untuk MVP kita anggap global; perlu dibahas sebelum dipakai modul yang multi-partner.
4. **Domain ditangguhkan:** apakah hak akses yang sudah ada ikut dikeluarkan dari JWT? Saat ini kami usulkan **tidak** (hanya memblokir pendaftaran baru) agar modul yang sedang berjalan tidak tiba-tiba rusak.
5. **Aksi yang ditolak** bersifat final (tidak bisa diusulkan ulang dengan kode sama). Setuju, atau perlu fitur "ajukan ulang"?
6. **Kontrak v1.2 sudah terbit** ([`kontrak-standar-fitur-hak-akses.md`](./kontrak-standar-fitur-hak-akses.md)). Mohon dicek; kalau backend menemukan aturan yang sulit diterapkan, kita revisi bersama sebelum dibagikan ke tim modul lain.

---

## 12. Urutan pengerjaan dan checklist

Urutan yang kami sarankan, supaya frontend bisa diuji bertahap:

- [ ] **Tahap 1: dasar data dan akses**
  - [ ] Migrasi tabel Bagian 4 dan seed Bagian 4.6.
  - [ ] Middleware `requirePermission` dan cek kepemilikan modul (Bagian 3.5 dan 6).
  - [ ] `GET /me` menambah `module` dan `permissions` (3.1).
  - [ ] `POST`/`PATCH /modules` (7.10, 7.11).
- [ ] **Tahap 2: registry**
  - [ ] `GET /reference` (7.1).
  - [ ] `POST /domains` dan `PATCH /domains/{code}/status` (7.6, 7.7).
  - [ ] `POST /actions` dan approve/reject (7.8, 7.9).
  - [ ] `GET`/`POST`/`PATCH`/`DELETE /permissions` (7.2–7.5).
- [ ] **Tahap 3: peran dan token**
  - [ ] `/roles` dan `/permissions` lama memakai registry `approved` (3.3).
  - [ ] Migrasi kode `m1.*` ke slug kontrak (3.4).
  - [ ] Klaim `permissions` di JWT (10.2).
- [ ] **Tahap 4: pengerasan (opsional untuk MVP)**
  - [ ] Audit log (10.5).
  - [ ] RS256 + JWKS, `iss`/`aud`, masa berlaku pendek (10.3, 10.4).
- [ ] **Dokumentasi:** tambahkan semua endpoint di atas ke `openapi.yaml`.

Setelah tahap 1–3 di-deploy, kabari kami. Frontend akan mengisi `VITE_PERMISSION_MOCK=false` dan menghapus kode mock.

---

## 13. Lampiran: lokasi kode frontend

Berguna sebagai acuan perilaku yang diharapkan; mock frontend meniru backend yang diharapkan.

| Berkas | Isi |
|---|---|
| [`src/features/permissions/contract.ts`](../src/features/permissions/contract.ts) | Semua aturan validasi (regex, sinonim, alias, aksi standar, aturan domain/aksi/payload). |
| [`src/features/permissions/services/permissions.service.ts`](../src/features/permissions/services/permissions.service.ts) | Daftar endpoint yang dipanggil frontend. |
| [`src/features/permissions/services/permissions.mock.ts`](../src/features/permissions/services/permissions.mock.ts) | Backend tiruan: perilaku, otorisasi, galat, dan efek samping yang diharapkan (atomik, approve/reject, `role_count`, isi `/me`). |
| [`src/types/permissionRegistry.types.ts`](../src/types/permissionRegistry.types.ts) | Bentuk request/response (TypeScript). |
| [`src/config/access.ts`](../src/config/access.ts) | Slug milik M1 (`iam.permission.submit`, `iam.permission.manage`). |
| [`src/features/roles/services/roles.service.ts`](../src/features/roles/services/roles.service.ts) | Perilaku sementara form peran selama mode mock (3.3). |
