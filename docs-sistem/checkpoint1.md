# Checkpoint 1: hasil diskusi dan keputusan

Dicatat: 11 Desember 2026 (mencakup sesi 10 sampai 11 Desember 2026).

**Cara memakai di sesi baru:** minta asisten "baca `docs-sistem/checkpoint1.md` lalu lanjutkan". Mulai dari [Diskusi terakhir](#9-diskusi-terakhir) dan [Langkah selanjutnya](#10-saran-langkah-selanjutnya). Status git di dokumen ini bisa sudah berubah, jadi cek ulang dengan `git status`.

---

## 1. Konteks proyek

- **Araya Business Hub:** proyek kuliah Perangkat Lunak berupa ERP dengan modul M1 sampai M5.
- **Setiap modul punya database sendiri**, bukan satu database bersama.
- Kita mengerjakan **M1** (identitas dan hak akses): backend `ppl-m1-be` (Go, gin, sqlc, Prisma, PostgreSQL) dan frontend `ppl-m1-fe` (React, TypeScript, Vite).
- Pekerjaan ini membantu teman yang membuat kode dasarnya.
- M1 menerbitkan token JWT yang dibaca modul lain.
- Kelompok M2 (unit usaha) masih kurang aktif. Diskusi dengan M3 (partner) sudah berjalan.

Dokumen acuan di `docs-sistem/`:

| File | Isi |
|---|---|
| `kelas_a_fondasi_user_story_acceptance_criteria.md` | User story M1 sampai M5 |
| `kontrak-standar-fitur-hak-akses.md` | Aturan penulisan kode izin (v1.2) |
| `catatan-backend.md` | Catatan tim frontend tentang registry hak akses |

## 2. Aturan kerja yang diminta

1. **Perubahan skema database:** jelaskan dulu, jangan dieksekusi sebelum diberi izin.
2. **Perubahan tanpa skema:** langsung kerjakan, lalu laporkan poin yang diubah dan best practice untuk tugas kuliah.
3. Kode backend **mengikuti pola kode yang sudah dibuat teman**. Kalau ada cara yang lebih baik, pakai cara itu.
4. Commit hanya kalau diminta.

## 3. Keputusan yang sudah diambil

| Topik | Keputusan |
|---|---|
| Registry hak akses ("Katalog Hak Akses") | Dibuat. Modul lain mendaftarkan sendiri hak aksesnya, karena M1 tidak tahu fitur mereka. Sudah dibahas dengan dosen dan tim. |
| Kode izin lama `m1.*` dan `m4.*` | Tidak dimigrasi, tapi dihapus. Diganti format `domain.entitas.aksi`. |
| Siapa yang boleh membuka registry | Super admin atau **admin modul** (ditentukan dari akun), bukan dari izin `iam.permission.submit`. |
| Izin `iam.permission.*` | Melekat pada akun. Tidak bisa dipasang ke peran maupun divisi. |
| Divisi pada akun | **Opsional**, dan bisa dikosongkan lagi. |
| Hak akses per divisi | Dibuat (M1-US1). Izin pengguna = gabungan izin peran dan izin divisi. |
| Data uji M4 | Hanya untuk database lokal (`prisma/seed-m4-testing.ts`). Semua memakai domain `billing`. |
| Domain per modul | **Satu modul hanya satu domain** (revisi kontrak 3.1, 11 Des 2026). Dijaga backend dan frontend, tanpa perubahan skema. Di form tambah hak akses, domain terisi otomatis dari modul pengaju. Tab Domain hanya untuk super admin; admin modul melihat domainnya di judul halaman. |
| Persetujuan hak akses | Pengajuan hak akses oleh **admin modul selalu Menunggu** dan hanya **super admin** yang menyetujui/menolak. Pendaftaran oleh super admin langsung Disetujui (kecuali aksi kustomnya belum disetujui). Menyetujui aksi kustom tidak lagi ikut menyetujui hak akses. Hak akses yang ditolak boleh dihapus lalu diajukan ulang. Tanpa perubahan skema. |

## 4. Yang sudah dikerjakan

### 4.1 Sudah di-commit (`ppl-m1-be`, branch `dev-biagi`)

Commit terakhir: `0ebf273` (aksi kustom, divisi bisa dikosongkan, hak akses per divisi, checkpoint versi awal).

- Tabel baru `permission_modules`, `permission_domains`, `permission_actions`, serta kolom baru di `permissions`. Migrasi: `prisma/migrations/20261210150000_add_permission_registry`. **Baru diterapkan ke database lokal.**
- Seed izin `iam.*` dan data uji M4 (total 27 izin).
- Endpoint registry untuk modul, domain, dan hak akses.
- `GET /me` mengembalikan `module` dan `permissions`.

### 4.2 Sudah di-commit juga di `0ebf273` (`ppl-m1-be`)

**a. Aksi kustom**
- `POST /permission-registry/actions`
- `POST /permission-registry/actions/{code}/approve` dan `/reject`

**b. Divisi bisa dikosongkan**
- `PATCH /users/{id}` dengan `"division": ""` mengosongkan divisi. Field yang tidak dikirim berarti tidak berubah.

**c. Hak akses per divisi** (khusus super admin)
- `GET /divisions/{id}/permissions`
- `PUT /divisions/{id}/permissions` dengan isi `{ "permission_codes": [...] }`, `[]` untuk menghapus semua.
- Tercatat di audit log sebagai `DIVISION_PERMISSIONS_UPDATED`.
- Aturan validasi izin dipindah ke `internal/usecase/utils/permission_assignment.go`, dipakai peran dan divisi. File peran milik teman ikut berubah, **perlu diberi tahu**.

Semua endpoint ada di bawah `/api/m1/v1` dan dicatat di `docs/openapi.yaml`. Tes Go lolos, dan endpoint baru sudah diuji ke database lokal.

### 4.4 Belum di-commit (`ppl-m1-be`): integrasi M3, bagian M1

- `PUT /api/m1/v1/integrations/m3/partner-accounts/{user_id}` dengan header `X-Service-Key` (rincian di bagian 7).
- Config `M3_SERVICE_KEY` (minimal 32 karakter, kosong = integrasi mati), contoh di `.env.example`.
- Middleware `middleware/service_key.go`, usecase `internal/usecase/integration_usecase`, route `integration_route`, query `queries/integration.sql`.
- Kode error baru: `SERVICE_KEY_INVALID`, `INTEGRATION_DISABLED`, `ACCOUNT_NOT_ELIGIBLE`, `PARTNER_ALREADY_LINKED`.
- `prisma/seed.ts`: peran `partner` sekarang hanya mendapat `iam.audit-log.view`. Seed mencabut izin `iam.*` lain dari peran itu, tapi tidak menyentuh izin modul lain. Sudah dijalankan di database lokal. **Perlu diberi tahu ke teman**, karena sebelumnya partner diberi semua izin `iam.*`.
- Tes unit dan uji langsung ke database lokal lolos; data uji sudah dihapus.

### 4.5 Belum di-commit (`ppl-m1-be`): satu domain per modul dan persetujuan hak akses

- Satu domain per modul: `registry_usecase/domain.go` menolak domain kedua (422), `prisma/seed-m4-testing.ts` hanya domain `billing`.
- Persetujuan hak akses: `POST /api/m1/v1/permission-registry/permissions/{slug}/approve` dan `/reject`, khusus super admin.
  - 409 `PERMISSION_ALREADY_REVIEWED` bila bukan Menunggu; 409 `ACTION_NOT_APPROVED` bila aksi kustomnya belum disetujui.
  - Query baru `ReviewRegistryPermission` (dengan audit `PERMISSION_REVIEWED`); `ReviewRegistryAction` kini hanya meneruskan penolakan.
  - `register.go`: hanya super admin yang mendapat status Disetujui otomatis.
- Dokumentasi: `docs/openapi.yaml`, kontrak (2.5, 3.1, 4.1–4.3, 5.2, 5.3, riwayat), `catatan-backend.md`.

### 4.3 Belum di-commit (`ppl-m1-fe`, masih di branch `main`)

- Divisi di form pengguna menjadi opsional, dengan pilihan "Tanpa divisi".
- Satu domain per modul: domain terisi otomatis di form hak akses; tab Domain hanya untuk super admin.
- Persetujuan hak akses: tombol setujui/tolak di baris Menunggu (super admin); pesan untuk admin modul "menunggu persetujuan super admin".
- File: `users.schema.ts`, `useUserForm.ts`, `UserFormModal.tsx`, `user.types.ts`.
- `npm run build` dan `npm run lint` lolos.
- `package-lock.json`, `.env`, dan `docs/` **jangan ikut di-commit** tanpa dicek.

## 5. Setup lokal

| Hal | Keterangan |
|---|---|
| Database | Docker, container `araya_m1_db`, port **5433** (5432 dipakai PostgreSQL bawaan Windows), nama `araya_m1` |
| Backend | `docker compose up -d`, lalu `go run .` |
| Migrasi | `npx prisma migrate deploy --config prisma7.config.ts` |
| Seed | `npx prisma db seed --config prisma7.config.ts`, lalu opsional `npx tsx prisma/seed-m4-testing.ts` |
| Generate query | `sqlc generate` |
| Tes | `go test -p 1 ./...` (`-p 1` karena pernah kehabisan memori) |
| Frontend | `.env` berisi `VITE_BACKEND_URL=http://localhost:8080` dan `VITE_PERMISSION_MOCK=false`, lalu `npm run dev` |

Catatan:
- `.env` backend sekarang mengarah ke **database lokal**. Cadangan pengaturan Supabase ada di `../env-supabase.backup` dan **tidak boleh di-commit**.
- Database bersama di Supabase **belum disentuh**.
- Setelah mengubah kode Go, backend harus di-restart. Pesan "endpoint tidak ditemukan" pernah muncul karena server lama masih jalan.

## 6. Model domain: divisi, unit usaha, partner

Status: **tafsiran dari user story**, didukung pandangan kelompok M3. Belum dikonfirmasi dosen. Model ini menggantikan pemahaman awal bahwa divisi berarti bagian kerja seperti Keuangan atau SDM.

```
BPU (satu organisasi)
└── Divisi                  (M1)  mis. Kuliner, Jasa Umum
    └── Unit usaha          (M2)  mis. Food Court A, kategori makanan
        └── Partner         (M3)  mis. Warung Bu Siti, daftar dan pilih Food Court A
            └── Produk, invoice, order  (M4, M5)
```

| Istilah | Arti | Pemilik data |
|---|---|---|
| Divisi | Kelompok usaha BPU yang membawahi beberapa unit usaha | M1 |
| Unit usaha | Usaha milik BPU, punya profil, kategori, dan divisi | M2 |
| Kategori | Jenis usaha (makanan, jasa), dipakai menyaring katalog | M2 |
| Partner | Penjual yang mendaftar sendiri dan memilih satu unit usaha | M3 |
| Peran | Jabatan atau jenis akun (partner, customer, manajer) | M1 |

Dasar tafsiran:
- M2-US1 menyebut divisi sebagai data milik unit usaha, jadi satu unit usaha masuk ke satu divisi.
- M1-US1 meminta pengguna "hanya mengakses data sesuai kewenangannya", jadi divisi juga menentukan cakupan data.
- M3: partner memilih unit usaha dari data M2, dan kategorinya mengikuti unit usaha itu.

Cakupan data per tingkat:

| Pengguna | Divisi | Unit usaha | Partner | Data yang dilihat |
|---|---|---|---|---|
| Direktur BPU | kosong | kosong | kosong | Semua |
| Kepala Divisi Kuliner | `kuliner` | kosong | kosong | Semua unit di divisi kuliner |
| Pengelola Food Court A | `kuliner` | Food Court A | kosong | Semua partner di Food Court A |
| Partner Warung Bu Siti | kosong | Food Court A | id partner | Data miliknya saja |

Arsitektur:
- **Divisi dipegang M1**, karena M1-US1 membutuhkannya dan M2 belum jalan. M2 cukup menyimpan `division_code` dan mengambil daftarnya dari `GET /divisions`.
- Antarmodul memakai **kode atau id**, bukan foreign key, karena database terpisah.
- **Dua lapis otorisasi:** (1) izin fitur dari M1 (peran dan divisi); (2) cakupan data disaring sendiri oleh setiap modul memakai `division`, `unit_usaha_id`, dan `partner_id` di token. Token M1 sudah membawa ketiganya.
- Modul transaksi (M4) sebaiknya menyimpan `partner_id`, `unit_usaha_id`, dan `division_code` di setiap transaksi, supaya penyaringan tidak bergantung pada M2.
- Model ini **tidak membutuhkan perubahan skema M1**.

**Pertanyaan untuk dosen (satu pesan):**
> "Apakah setiap unit usaha masuk ke satu divisi BPU (mis. Food Court A di Divisi Kuliner), dan partner adalah penjual yang mendaftar lalu memilih satu unit usaha?"

## 7. Integrasi M3 ke M1 (bagian M1 sudah dibuat, belum disepakati resmi dengan M3)

### Alur

1. Calon partner membuat akun di M1 (`POST /auth/registrations`, peran awal `customer`), lalu login.
2. Di aplikasi M3, ia mengisi form pendaftaran partner dan memilih unit usaha. M3 mengambil `user_id` dari token, **bukan** dari isian form. Status `pending`.
3. Partner melihat status pendaftarannya di M3 dengan token yang sama (M3-US3).
4. Admin menyetujui di M3. M3 memanggil M1 dengan kunci layanan, lalu M1 mengubah akun menjadi peran `partner` dan mengisi `partner_id` serta `unit_usaha_id`.
5. Kalau ditolak, M1 tidak perlu dipanggil. Akun tetap `customer`.
6. Kalau ditangguhkan (M3-US4), M3 memanggil M1 dan peran akun kembali ke `customer`. Kalau diaktifkan lagi, kembali ke `partner`.

### Endpoint M1 yang diusulkan

Hanya bisa dipanggil server M3 dengan header `X-Service-Key` (nilai `M3_SERVICE_KEY`).

| Method | Path | Fungsi |
|---|---|---|
| `PUT` | `/api/m1/v1/integrations/m3/partner-accounts/{user_id}` | Isi `{ "partner_id", "unit_usaha_id", "status": "active" \| "suspended" }` |

Aturan yang sudah diterapkan:
- `status: active` wajib menyertakan `unit_usaha_id`. Bisa juga untuk memindahkan partner ke unit usaha lain.
- `status: suspended`: peran kembali `customer`, `partner_id` dan `unit_usaha_id` dikosongkan, akun tetap bisa login.
- Hanya akun `customer` atau `partner` yang aktif. Super admin dan akun staf ditolak (409 `ACCOUNT_NOT_ELIGIBLE`).
- Satu partner untuk satu akun, satu akun untuk satu partner (409 `PARTNER_ALREADY_LINKED`).
- Aman dipanggil berulang. Kalau sudah sesuai, `changed: false` dan tidak ada yang diubah.
- Dicatat di audit log sebagai `PARTNER_ACCOUNT_ACTIVATED` atau `PARTNER_ACCOUNT_SUSPENDED`, pelaku `Layanan M3`.
- Di M1 perubahan langsung berlaku. Modul lain melihatnya setelah partner login ulang.

### Pembagian tugas

- **M1:** ~~config kunci layanan, middleware, endpoint, izin peran `partner`, dokumentasi OpenAPI~~ (sudah). Sisa: membagikan dokumentasi endpoint, kunci layanan, dan cara verifikasi token ke M3.
- **M3:** verifikasi token M1, tabel pendaftaran partner yang menyimpan `user_id`, form dan pilihan unit usaha (data sementara selama M2 belum siap), approve/reject/suspend dengan alasan, memanggil M1 **sebelum** mengubah status, dan mendaftarkan kode izinnya lewat registry.
- **Bersama:** bentuk endpoint dan error, cara bertukar kunci, dan aturan satu partner untuk satu unit usaha.

Integrasi ini **tidak membutuhkan perubahan skema M1**, karena `role_id`, `partner_id`, `unit_usaha_id`, dan `is_active` sudah ada.

## 8. Hal yang masih terbuka

| Hal | Keterangan |
|---|---|
| Izin berjualan untuk peran `partner` | Peran `partner` kini hanya punya `iam.audit-log.view`. Izin berjualan dipasang super admin setelah M4 mendaftarkannya. |
| Penangguhan partner di modul lain | Modul lain membaca token tanpa bertanya ke M1, jadi izin lama berlaku sampai token kedaluwarsa (8 jam). Untuk MVP bisa diterima, atau masa berlaku token dipersingkat. |
| Migrasi ke Supabase | Perlu izin. Migrasi **menghapus kode izin lama**, dan harus dilakukan bersamaan dengan deploy kode baru. Kode baru tidak akan jalan di skema lama. |
| Keamanan token antar modul | Kontrak menyarankan RS256 dan `aud`. Sekarang HS256, artinya M3 harus memegang rahasia yang sama dan secara teknis bisa membuat token sendiri. |
| Form peran | Hanya memuat sampai 100 izin. Perlu diatasi kalau katalog membesar. |
| Ubah atau nonaktifkan divisi | Belum ada endpoint-nya. |
| Contoh data divisi di seed | Belum ada (mis. `kuliner`, `jasa-umum`). |
| Aturan cakupan data di kontrak hak akses | Belum ditulis. |

## 9. Diskusi terakhir

1. Arti "divisi" dianalisis ulang: divisi adalah kelompok usaha BPU yang membawahi unit usaha (bagian 6).
2. Hasil diskusi dengan M3: partner mendaftar lalu memilih unit usaha dari M2, dan kategorinya mengikuti unit usaha.
3. Dirancang alur integrasi M3 ke M1 beserta pembagian tugas (bagian 7).
4. **Bagian M1 dari integrasi sudah dibuat** (bagian 4.4), belum di-commit.
5. Tawaran membuat tampilan "Atur hak akses divisi" di frontend **belum dijawab**.
6. Aturan satu domain per modul dan persetujuan hak akses oleh super admin sudah dibuat (bagian 4.5), belum di-commit. **Beri tahu tim modul lain** bahwa hak akses yang mereka ajukan kini menunggu persetujuan.

## 10. Saran langkah selanjutnya

Urut dari yang paling mendesak.

1. **Commit pekerjaan yang masih menggantung.**
   - Backend: `feat(integrations): endpoint akun partner untuk M3` (bagian 4.4), `feat(registry): satu modul hanya satu domain`, `feat(registry): persetujuan hak akses oleh super admin` (bagian 4.5).
   - Frontend, buat branch dulu: `git switch -c fix/divisi-opsional`, lalu `fix(users): divisi opsional di form pengguna`.
   - Gabungkan backend lebih dulu, baru frontend.
2. **Kirim pertanyaan ke dosen** (bagian 6), lalu **sepakati rancangan integrasi dengan M3** (bagian 7) secara tertulis.
3. **Buat tampilan "Atur hak akses divisi"** di halaman `/admin/divisions` pada frontend. Tanpa ini, M1-US1 belum bisa didemokan lewat aplikasi.
4. **Serahkan integrasi ke M3:** kirim bagian 7 dan dokumentasi endpoint di `/api/m1/v1/docs`, lalu bagikan `M3_SERVICE_KEY` dan `JWT_SECRET` lewat chat pribadi (bukan repo). Kunci harus sama di `.env` M1 dan server M3.
5. **Kirim usulan tertulis ke M2:** divisi dipegang M1, unit usaha menyimpan `division_code`. Beri tenggat tanggapan.
6. **Uji alur lengkap di browser:** buat divisi, pasang izin, buat akun di divisi itu, login, lalu pastikan izinnya sesuai.
7. **Bagikan `kontrak-standar-fitur-hak-akses.md` ke tim modul lain**, dan tambahkan aturan cakupan data.
8. **Rencanakan migrasi Supabase dan deploy** bersama pemilik repo.
