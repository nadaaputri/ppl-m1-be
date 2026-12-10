# Checkpoint 1: hasil diskusi dan keputusan

Dicatat: 11 Desember 2026 (mencakup sesi 10 sampai 11 Desember 2026).

**Cara memakai di sesi baru:** minta asisten "baca `docs-sistem/checkpoint1.md` lalu lanjutkan". Mulai dari [Diskusi terakhir](#8-diskusi-terakhir) dan [Langkah selanjutnya](#9-saran-langkah-selanjutnya). Status git di dokumen ini bisa sudah berubah, jadi cek ulang dengan `git status`.

---

## 1. Konteks proyek

- **Araya Business Hub:** proyek kuliah Perangkat Lunak berupa ERP dengan modul M1 sampai M5.
- **Setiap modul punya database sendiri**, bukan satu database bersama.
- Kita mengerjakan **M1** (identitas dan hak akses): backend `ppl-m1-be` (Go, gin, sqlc, Prisma, PostgreSQL) dan frontend `ppl-m1-fe` (React, TypeScript, Vite).
- Pekerjaan ini membantu teman yang membuat kode dasarnya.
- M1 menerbitkan token JWT yang dibaca modul lain.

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
| Data uji M4 | Hanya untuk database lokal (`prisma/seed-m4-testing.ts`). |

## 4. Yang sudah dikerjakan

### 4.1 Sudah di-commit (`ppl-m1-be`, branch `dev-biagi`)

- Tabel baru `permission_modules`, `permission_domains`, `permission_actions`, serta kolom baru di `permissions`. Migrasi: `prisma/migrations/20261210150000_add_permission_registry`. **Baru diterapkan ke database lokal.**
- Seed izin `iam.*` dan data uji M4 (total 27 izin).
- Endpoint registry untuk modul, domain, dan hak akses.
- `GET /me` mengembalikan `module` dan `permissions`.

### 4.2 Belum di-commit (`ppl-m1-be`)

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

### 4.3 Belum di-commit (`ppl-m1-fe`, masih di branch `main`)

- Divisi di form pengguna menjadi opsional, dengan pilihan "Tanpa divisi".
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

## 6. Pemahaman soal "divisi"

Ini **usulan pemahaman**, belum dikonfirmasi ke dosen atau tim M2.

- Divisi = bagian kerja dalam organisasi (Keuangan, SDM, Gudang).
- Unit usaha = usaha tempat orang itu bekerja (datanya milik M2).
- Peran = jabatan (misalnya Manajer).
- Partner (M3) = pendaftar yang memasarkan produk, bukan bagian dari struktur organisasi.

```
Organisasi (BPU)
├── Divisi      : Keuangan, SDM, Gudang     → menentukan hak akses
└── Unit usaha  : Unit A, Unit B, Unit C    → menentukan usaha tempatnya

Akun Budi = divisi Keuangan + unit usaha A + peran Manajer
```

- Tidak ada "divisi usaha" yang membawahi unit usaha di user story.
- Daftar divisi di M1 bersifat umum, tidak terikat unit usaha tertentu.
- Di ERP umum, "divisi" bisa berarti bagian fungsional atau lini bisnis, jadi tim perlu menetapkan satu arti.

**Pertanyaan untuk tim M2 atau dosen:**
> "Di M2-US1, 'divisi' maksudnya bagian kerja seperti Keuangan dan Gudang, atau lini usaha? Kalau bagian kerja, boleh M2 memakai daftar divisi dari M1?"

Kalau ternyata hak akses harus berbeda per unit usaha, skema database M1 harus diubah (perlu izin dulu).

## 7. Hal yang masih terbuka

| Hal | Keterangan |
|---|---|
| Migrasi ke Supabase | Perlu izin. Migrasi **menghapus kode izin lama**, dan harus dilakukan bersamaan dengan deploy kode baru. Kode baru tidak akan jalan di skema lama. |
| Keamanan token antar modul | Kontrak menyarankan RS256 dan `aud`. Sekarang masih HS256. |
| Integrasi M3 (`M3_SERVICE_KEY`) | Belum dikerjakan. |
| Form peran | Hanya memuat sampai 100 izin. Perlu diatasi kalau katalog membesar. |
| Izin lintas partner | Izin di token berlaku global. Lihat `catatan-backend.md` bagian 11. |
| Ubah atau nonaktifkan divisi | Belum ada endpoint-nya. |

## 8. Diskusi terakhir

1. Menanyakan arti "divisi", lalu disepakati modelnya sementara seperti di bagian 6.
2. Ditemukan bahwa hak akses per divisi belum bisa diatur, lalu **dibuatkan endpoint backend-nya** (bagian 4.2 c).
3. Asisten menawarkan membuat tampilan "Atur hak akses divisi" di frontend. **Belum dijawab.**
4. Diminta membuat dokumen checkpoint ini.

## 9. Saran langkah selanjutnya

Urut dari yang paling mendesak.

1. **Commit pekerjaan yang masih menggantung.**
   - Backend, pisahkan jadi tiga commit (pakai `git add -p` untuk file yang tercampur, terutama `docs/openapi.yaml`):
     1. `feat(registry): endpoint aksi kustom`
     2. `feat(users): divisi bisa dikosongkan`
     3. `feat(divisions): endpoint hak akses per divisi`
   - Frontend, buat branch dulu: `git switch -c fix/divisi-opsional`, lalu `fix(users): divisi opsional di form pengguna`.
   - Gabungkan backend lebih dulu, baru frontend.
2. **Buat tampilan "Atur hak akses divisi"** di halaman `/admin/divisions` pada frontend, meniru cara mengatur izin peran. Tanpa ini, M1-US1 belum bisa didemokan lewat aplikasi.
3. **Uji alur lengkap di browser:** buat divisi, pasang izin, buat akun di divisi itu, login, lalu pastikan izinnya sesuai. Coba juga alur registry dengan akun admin modul.
4. **Tanyakan arti "divisi" ke tim M2 atau dosen** (bagian 6).
5. **Bagikan `kontrak-standar-fitur-hak-akses.md` ke tim modul lain**, supaya mereka mulai mendaftarkan hak aksesnya.
6. **Rencanakan migrasi Supabase dan deploy** bersama pemilik repo.
