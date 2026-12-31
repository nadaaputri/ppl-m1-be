# Araya Business Hub --- Backend Modul 1 (M1)

Backend REST API untuk **Modul 1: Manajemen Pengguna dan Hak Akses**
pada platform Araya Business Hub.

M1 menyediakan layanan autentikasi terpusat, profil pengguna,
pengelolaan akun, role, registry hak akses lintas modul, division, dan audit log.
Modul lain menggunakan token yang diterbitkan M1 dan bertanggung jawab
memeriksa hak akses pada endpoint bisnis milik modul masing-masing.

## Daftar Isi

-   [Ruang Lingkup](#ruang-lingkup)
-   [Status Implementasi](#status-implementasi)
-   [Teknologi](#teknologi)
-   [Struktur Proyek](#struktur-proyek)
-   [Persyaratan](#persyaratan)
-   [Menjalankan Secara Lokal](#menjalankan-secara-lokal)
-   [Konfigurasi Environment](#konfigurasi-environment)
-   [Database dan SQLC](#database-dan-sqlc)
-   [Arsitektur dan Alur Autentikasi](#arsitektur-dan-alur-autentikasi)
-   [Authorization](#authorization)
-   [Registry Hak Akses](#registry-hak-akses)
-   [Daftar Endpoint](#daftar-endpoint)
-   [Format Request dan Response](#format-request-dan-response)
-   [Audit Log](#audit-log)
-   [Pengujian](#pengujian)
-   [Dokumentasi API](#dokumentasi-api)
-   [Deployment](#deployment)
-   [Keterbatasan Implementasi Saat
    Ini](#keterbatasan-implementasi-saat-ini)

## Ruang Lingkup

Fokus backend M1:

1.  Login dan penerbitan JWT.
2.  Pengambilan profil pengguna yang sedang login.
3.  Perubahan kata sandi pengguna.
4.  Pembuatan, pembacaan, pembaruan, aktivasi, dan deaktivasi akun
    sesuai route yang tersedia.
5.  Pengelolaan role global.
6.  Pengambilan katalog permission (hanya yang berstatus approved).
7.  Penetapan permission ke role.
8.  Pengelolaan division global.
9.  Pencatatan dan pembacaan audit log.
10. Health check dan readiness check.
11. Registry hak akses: modul pengaju, domain, aksi kustom, dan hak
    akses berformat `domain.entitas.aksi`, dengan persetujuan Super
    Admin.

M1 merupakan pemilik autentikasi dan data akun platform. M1 bukan
pemilik utama data partner maupun unit usaha. `partner_id` dan
`unit_usaha_id` disimpan sebagai referensi yang berasal dari modul
pemilik datanya.

## Status Implementasi

Status berikut menggambarkan source code yang diperiksa, bukan klaim
bahwa seluruh acceptance criteria telah selesai.

  ----------------------------------------------------------------------------
  Area                    Implementasi yang tersedia   Catatan
  ----------------------- ---------------------------- -----------------------
  M1-US1 --- Login dan    Login JWT HS256, pemeriksaan Semua route M1 dijaga
  hak akses               akun aktif saat login, klaim slug `iam.*` lewat
                          role/division/partner/unit   `RequirePermission`.
                          usaha, permission dari role  Hak akses dipasang ke
                          dan division dalam token,    role dan division
                          middleware autentikasi dan   melalui web, bukan
                          guard permission             dikunci ke Super Admin.

  M1-US2 --- Audit log    Tabel audit log, pencatatan  Kedua route audit
                          aktivitas penting, endpoint  memakai slug
                          audit log partner dan        `iam.audit-log.view`.
                          platform, pagination, urutan
                          terbaru lebih dahulu

  M1-US3 --- Pengelolaan  Create, list, detail,        Route dijaga slug
  akun                    update, aktivasi, dan        `iam.user.*`. Khusus
                          deaktivasi akun; soft        `POST /users` juga
                          deactivation; audit          menerima `X-Service-Key`
                          perubahan akun, division     dari M3.
                          opsional saat membuat akun

  M1-US4 --- Ubah kata    Verifikasi kata sandi lama,  Tersedia melalui
  sandi                   validasi kata sandi baru,    endpoint
                          konfirmasi, bcrypt, dan      change-password.
                          pencatatan audit             

  Role                    List/create role global,     Slug `iam.role.*` dan
                          melihat katalog permission,  `iam.permission.view`.
                          melihat dan mengganti        Belum ada endpoint
                          permission role              update/delete/status
                                                       role.

  Division                List dan create division     Slug `iam.division.*`.
                          global, melihat dan          Belum ada endpoint
                          mengganti permission         update/delete/status
                          division                     division.

  Integrasi M3--M1        `POST /users` menerima       Kunci M3 diatur lewat
                          `X-Service-Key` dari M3      `M3_SERVICE_KEY`.
                          untuk membuat akun partner   Penerimaan event
                          (role `partner`, `partner_id` status partner belum
                          wajib, tanpa division)       tersedia.

  Pengalih modul          `GET /me/modules`,           Menunggu M2: sinkron
                          `POST /auth/handoff`, dan    division dan unit usaha.
                          `POST /auth/exchange`        `app_url` modul diisi
                          (kode sekali pakai 60        Super Admin di registry.
                          detik), `app_url` modul      Belum ada batas laju
                          registry                     pada exchange.
  ----------------------------------------------------------------------------

## Teknologi

-   **Go 1.26.2** --- versi yang ditetapkan pada `go.mod`.
-   **Gin** --- HTTP framework.
-   **PostgreSQL** --- database aplikasi.
-   **pgx** --- driver PostgreSQL melalui `database/sql`.
-   **sqlc** --- menghasilkan kode repository Go dari query SQL.
-   **JWT HS256** --- autentikasi token menggunakan `golang-jwt/jwt/v5`.
-   **bcrypt** --- hashing kata sandi.
-   **godotenv** --- membaca `.env` untuk pengembangan lokal.
-   **Prisma schema dan SQL migrations** --- definisi model dan riwayat
    perubahan database.
-   **Vercel Go Runtime** --- target deployment yang digunakan
    repository.

## Struktur Proyek

``` text
.
├── main.go
├── cmd/
│   └── app/
│       └── main.go
├── config/
│   ├── config.go
│   └── config_test.go
├── docs/
│   ├── embed.go
│   └── openapi.yaml
├── internal/
│   ├── app/
│   │   └── app.go
│   ├── controller/
│   │   └── http/
│   │       └── v1/
│   │           ├── auth_route/
│   │           ├── user_route/
│   │           ├── role_route/
│   │           ├── division_route/
│   │           ├── audit_route/
│   │           ├── registry_route/
│   │           ├── sso_route/
│   │           ├── router.go
│   │           └── mount_*.go
│   └── usecase/
│       ├── auth_usecase/
│       ├── user_usecase/
│       ├── role_usecase/
│       ├── division_usecase/
│       ├── audit_usecase/
│       ├── registry_usecase/
│       ├── sso_usecase/
│       ├── repository/
│       │   ├── queries/
│       │   └── sqlc/
│       └── utils/
├── middleware/
│   ├── auth.go
│   ├── cors.go
│   ├── scope.go
│   └── service_key.go
├── pkg/
│   └── httpserver/
├── prisma/
│   ├── migrations/
│   ├── schema.prisma
│   ├── seed.ts
│   └── seed-dummy.ts
├── sqlc.yaml
├── go.mod
├── go.sum
├── .env.example
└── README.md
```

### Tanggung jawab folder

  ----------------------------------------------------------------------------
  Folder                                   Tanggung jawab
  ---------------------------------------- -----------------------------------
  `cmd/` dan `main.go`                     Entry point aplikasi.

  `config/`                                Membaca dan memvalidasi environment
                                           variable.

  `internal/app/`                          Membuat dan menguji koneksi
                                           database.

  `internal/controller/http/v1/`           Router, handler, DTO, dan mounting
                                           endpoint HTTP.

  `internal/usecase/`                      Logika bisnis autentikasi, akun,
                                           role, division, dan audit.

  `internal/usecase/repository/queries/`   Query SQL sumber untuk sqlc.

  `internal/usecase/repository/sqlc/`      Kode Go hasil generate sqlc; jangan
                                           diedit manual.

  `internal/usecase/utils/`                JWT, password, format, dan helper
                                           database.

  `middleware/`                            Autentikasi, kunci layanan, role,
                                           permission, division, scope, dan
                                           CORS.

  `pkg/httpserver/`                        Envelope response, validasi
                                           request, pagination, dan query
                                           parameter.

  `prisma/migrations/`                     Riwayat migrasi database.

  `docs/`                                  Spesifikasi OpenAPI yang di-embed
                                           ke aplikasi.
  ----------------------------------------------------------------------------

## Persyaratan

Sebelum menjalankan aplikasi, siapkan:

-   Go versi **1.26.2** atau versi yang sesuai dengan `go.mod`.
-   PostgreSQL yang dapat diakses dari lingkungan aplikasi.
-   Kredensial database dengan hak akses yang diperlukan.
-   `sqlc` versi yang sesuai dengan konfigurasi proyek jika mengubah
    query.
-   Git untuk mengambil source code.

## Menjalankan Secara Lokal

### 1. Clone repository

``` bash
git clone https://github.com/nadaaputri/ppl-m1-be.git
cd ppl-m1-be
git checkout dev
```

### 2. Siapkan environment lokal

Linux/macOS:

``` bash
cp .env.example .env
```

Windows PowerShell:

``` powershell
Copy-Item .env.example .env
```

Isi `.env` dengan konfigurasi lokal yang benar. Jangan membagikan atau
melakukan commit file `.env`.

### 3. Unduh dependency Go

``` bash
go mod download
```

### 4. Jalankan aplikasi

``` bash
go run .
```

Secara default aplikasi mendengarkan pada port `8080`, kecuali
`APP_PORT` atau environment `PORT` menentukan port lain.

### 5. Periksa aplikasi

``` bash
curl http://localhost:8080/health
curl http://localhost:8080/ready
```

Respons health check yang diharapkan:

``` json
{
  "success": true,
  "data": {
    "status": "ok"
  }
}
```

Respons readiness jika database dapat diakses:

``` json
{
  "success": true,
  "data": {
    "status": "ready",
    "database": "connected"
  }
}
```

## Konfigurasi Environment

`config/config.go` membaca konfigurasi berikut.

  -----------------------------------------------------------------------------------
  Variabel                                 Wajib Fungsi           Default/Aturan
  ------------------------ --------------------- ---------------- -------------------
  `APP_NAME`                    Tidak divalidasi Nama aplikasi    Tidak memiliki
                                           wajib dan issuer JWT   default eksplisit
                                                                  di loader.

  `APP_PORT`                               Tidak Port aplikasi    `8080`.
                                                 lokal            

  `PORT`                                   Tidak Port runtime     Jika terisi,
                                                 hosting; dibaca  mengesampingkan
                                                 oleh `main.go`   `APP_PORT`.

  `DB_HOST`                                   Ya Host PostgreSQL  Tidak ada default.

  `DB_PORT`                                   Ya Port PostgreSQL  Tidak ada default.

  `DB_USER`                                   Ya Username         Tidak ada default.
                                                 database         

  `DB_PASSWORD`                       Bergantung Password         Tidak ada default.
                            konfigurasi database database         

  `DB_NAME`                                   Ya Nama database    Tidak ada default.

  `DB_SSLMODE`                             Tidak Mode SSL koneksi Default `disable`;
                                                 PostgreSQL       sesuaikan dengan
                                                                  kebijakan
                                                                  database/hosting.

  `JWT_SECRET`                                Ya Secret           Minimal 32 byte.
                                                 penandatangan    
                                                 JWT              

  `JWT_EXPIRES_IN`                            Ya Masa berlaku JWT Harus tepat `8h`.

  `CORS_ALLOWED_ORIGINS`                   Tidak Daftar origin    Default `*`.
                                                 yang diizinkan,  
                                                 dipisahkan koma  

  `TRUSTED_PROXIES`                        Tidak IP/CIDR proxy    Kosong berarti
                                                 tepercaya,       tidak ada proxy
                                                 dipisahkan koma  eksplisit.

  `M3_SERVICE_KEY`                         Tidak Kunci            Kosong berarti
                                                 server-to-server fitur dinonaktifkan.
                                                 M3 (header       Jika diisi, minimal
                                                 `X-Service-Key`) 32 byte.
  -----------------------------------------------------------------------------------

Catatan konfigurasi:

-   Aplikasi memanggil `godotenv.Load()` untuk membaca `.env` lokal.
-   Koneksi database dibangun dari `DB_HOST`, `DB_PORT`, `DB_USER`,
    `DB_PASSWORD`, `DB_NAME`, dan `DB_SSLMODE`.
-   `DATABASE_URL` yang mungkin tercantum pada `.env.example` tidak
    digunakan oleh `config.Load()` dan `app.ConnectDB()` saat ini.
-   `APP_ENV`, `LOG_LEVEL`, serta `ADMIN_*` yang mungkin ada pada contoh
    environment tidak dibaca oleh konfigurasi Go yang diperiksa.
-   `JWT_EXPIRES_IN` selain `8h` akan menyebabkan aplikasi gagal memuat
    konfigurasi.
-   `JWT_SECRET` yang kurang dari 32 byte akan menyebabkan aplikasi
    gagal memuat konfigurasi.
-   `M3_SERVICE_KEY` bersifat opsional. Jika kosong, semua request yang
    membawa header `X-Service-Key` ditolak dengan 401. Jika diisi kurang
    dari 32 byte, aplikasi gagal memuat konfigurasi. Buat nilainya dengan
    `openssl rand -hex 32`, lalu bagikan lewat pengelola server bersama.
    Kunci dibaca saat aplikasi dimulai, jadi penggantian kunci perlu
    restart.
-   Pengalih modul memanggil `POST /auth/exchange` dari browser aplikasi
    modul lain, jadi origin setiap aplikasi modul harus ada di
    `CORS_ALLOWED_ORIGINS`. Jangan biarkan `*` di production.
-   Untuk production, gunakan secret yang acak dan kuat, batasi CORS ke
    origin resmi, dan atur SSL database serta trusted proxy sesuai
    infrastruktur.

Contoh format `.env` tanpa nilai rahasia:

``` dotenv
APP_NAME=araya-m1
APP_PORT=8080

DB_HOST=your-postgres-host
DB_PORT=5432
DB_USER=your-database-user
DB_PASSWORD=your-database-password
DB_NAME=your-database-name
DB_SSLMODE=require

JWT_SECRET=replace-with-a-random-secret-at-least-32-bytes
JWT_EXPIRES_IN=8h

CORS_ALLOWED_ORIGINS=http://localhost:3000
TRUSTED_PROXIES=

# Kosongkan bila integrasi M3 belum dipakai
M3_SERVICE_KEY=
```

## Database dan SQLC

### Model data

Berdasarkan Prisma schema dan migration, entitas utama M1 mencakup:

  -----------------------------------------------------------------------
  Tabel                               Fungsi
  ----------------------------------- -----------------------------------
  `users`                             Identitas pengguna, password hash,
                                      role, division, partner, unit
                                      usaha, dan status akun.

  `roles`                             Master role global, berlaku untuk
                                      semua partner (tanpa `partner_id`).

  `divisions`                         Master division global, berlaku
                                      untuk semua partner (tanpa
                                      `partner_id`).

  `permissions`                       Katalog permission.

  `role_permissions`                  Relasi role dengan permission.

  `division_permissions`              Relasi division dengan permission.

  `audit_logs`                        Riwayat aktivitas dan perubahan
                                      data.

  `revoked_tokens`                    Daftar jti token yang dicabut saat
                                      logout, dibersihkan setelah
                                      kedaluwarsa.
  -----------------------------------------------------------------------

ID pada tabel inti menggunakan integer. `partner_id` dan `unit_usaha_id`
merupakan referensi data lintas modul; M1 tidak menjadi pemilik data
utama partner atau unit usaha.

### Query dan generate code

Query sumber berada di:

``` text
internal/usecase/repository/queries/
```

Kode Go hasil generate berada di:

``` text
internal/usecase/repository/sqlc/
```

Setelah mengubah query SQL, jalankan:

``` bash
sqlc generate
```

Jangan mengedit file hasil generate secara manual. Perubahan query harus
diikuti pemeriksaan hasil generate dan pengujian package terkait.

### Migration

Riwayat migration berada di `prisma/migrations/`. Terapkan migration
mengikuti urutan dan prosedur database proyek yang telah disetujui.
Jangan menjalankan ulang migration terhadap database yang sudah berisi
data tanpa meninjau dampaknya terlebih dahulu.

## Arsitektur dan Alur Autentikasi

### Login

1.  Klien mengirim email dan password ke `POST /api/m1/v1/auth/login`.
2.  M1 mencari akun berdasarkan email.
3.  M1 memeriksa password menggunakan bcrypt.
4.  M1 menolak akun nonaktif.
5.  M1 mengambil permission role dari `role_permissions`.
6.  M1 menerbitkan JWT dengan algoritma HS256.
7.  Klien mengirim JWT pada request terlindungi melalui header
    `Authorization`.

### Logout dan pencabutan token

-   Klien memanggil `POST /auth/sessions/logout` dengan Bearer token.
-   M1 menyimpan `jti` dan `exp` token di `revoked_tokens`, lalu
    mencatat audit `LOGOUT`.
-   Baris yang sudah kedaluwarsa dihapus otomatis pada setiap logout.
-   Request berikutnya dengan token yang sama dijawab 401.
-   Token tanpa `jti` (terbit sebelum fitur ini) ditolak.

### Klaim JWT

Token yang dibuat `internal/usecase/utils/token.go` memuat klaim:

  Klaim              Keterangan
  ------------------ -----------------------------------------------------
  `user_id`          ID pengguna M1.
  `name`             Nama pengguna.
  `role`             Kode role pengguna.
  `permissions`      Slug hak akses efektif (role dan division, hanya
                     yang approved) yang diambil saat login.
  `division`         Kode division atau `null`.
  `partner_id`       ID partner atau `null`.
  `unit_usaha_id`    ID unit usaha atau `null`.
  `is_super_admin`   Penanda Super Admin.
  `iss`              Issuer dari `APP_NAME`.
  `iat`              Waktu token diterbitkan.
  `exp`              Waktu kedaluwarsa, 8 jam setelah token diterbitkan.
  `jti`              ID unik token, dipakai untuk pencabutan saat logout.

Token ditandatangani dengan HS256. Modul lain harus menggunakan kontrak
secret/validasi token yang disepakati bersama.

### Endpoint profil

`GET /api/m1/v1/me` mengembalikan subset klaim profil: `user_id`,
`name`, `role`, `division`, `partner_id`, `unit_usaha_id`,
`is_super_admin`, `module` (kode modul bila akun admin modul, selain
itu `null`), dan `permissions` (array slug, `[]` bila kosong).

`permissions` memuat `iam.permission.submit` untuk Super Admin dan
admin modul, serta `iam.permission.manage` untuk Super Admin. Kedua
slug ini ditambahkan oleh query, bukan dari tabel `permissions`.

## Authorization

Middleware yang tersedia pada source code:

  -----------------------------------------------------------------------
  Middleware                          Fungsi
  ----------------------------------- -----------------------------------
  `Authenticate`                      Memvalidasi JWT tanpa membaca
                                      database. Tidak dipakai route M1.

  `AuthenticateCurrent`               Memvalidasi JWT, menolak token yang
                                      sudah dicabut, lalu membaca ulang
                                      status akun, role, division, dan
                                      permission dari database.

  `ServiceKey` dan                    Menerima header `X-Service-Key`
  `UnlessService`                     milik M3 sebagai pengganti JWT.
                                      Header salah atau kunci belum
                                      dikonfigurasi ditolak 401 dan tidak
                                      dialihkan ke JWT. Hanya dipasang
                                      pada `POST /users`.

  `RequirePermission`                 Memeriksa kode permission pada
                                      klaim JWT dengan pencocokan slug
                                      persis. Super Admin selalu lolos.
                                      Dipasang pada seluruh route M1.

  `RequireRole`, `RequireSuperAdmin`  Helper tersedia tetapi tidak
                                      dipakai route produksi.

  `RequireDivision`                   Membatasi route berdasarkan kode
                                      division yang ditentukan. Belum
                                      dipasang pada route M1, disimpan
                                      untuk kriteria akses lintas
                                      division.
  -----------------------------------------------------------------------

### Pembatasan route yang terpasang saat ini

  -----------------------------------------------------------------------
  Route                               Pembatasan pada router saat ini
  ----------------------------------- -----------------------------------
  `/auth/sessions/logout`             JWT valid dan belum dicabut

  `/me`                               JWT valid dan belum dicabut

  `/auth/change-password`             JWT valid dan belum dicabut

  `POST /users`                       `iam.user.create`, atau header
                                      `X-Service-Key` milik M3 (hanya
                                      untuk role `partner`).

  `GET /users`, `GET /users/{id}`     `iam.user.view`

  `PATCH /users/{id}`                 `iam.user.edit`

  `PATCH /users/{id}/status`,         `iam.user.deactivate`
  `DELETE /users/{id}`                

  `GET /roles`,                       `iam.role.view`
  `GET /roles/{id}/permissions`       

  `POST /roles`                       `iam.role.create`

  `PUT /roles/{id}/permissions`       `iam.role.assign`

  `GET /permissions`                  `iam.permission.view`

  `/permission-registry/*`            `iam.permission.submit` (Super
                                      Admin dan admin modul). Persetujuan
                                      hak akses dan aksi, modul, dan
                                      status domain memakai
                                      `iam.permission.manage`.

  `GET /divisions`,                   `iam.division.view`
  `GET /divisions/{id}/permissions`   

  `POST /divisions`                   `iam.division.create`

  `PUT /divisions/{id}/permissions`   `iam.division.assign`

  `/audit-logs`                       `iam.audit-log.view`

  `/platform/audit-logs`              `iam.audit-log.view`

  `GET /me/modules`,                  JWT valid saja (tanpa slug,
  `POST /auth/handoff`                seperti `GET /me`). Akses modul
                                      diperiksa di usecase.

  `POST /auth/exchange`               Publik. Dijaga oleh kode
                                      serah-terima sekali pakai.
  -----------------------------------------------------------------------

Seluruh route di atas juga memerlukan JWT valid yang belum dicabut,
kecuali jalur `X-Service-Key` pada `POST /users`.

### Daftar slug `iam`

  -----------------------------------------------------------------------
  Slug                                Dipakai oleh
  ----------------------------------- -----------------------------------
  `iam.user.view`                     `GET /users`, `GET /users/{id}`

  `iam.user.create`                   `POST /users`

  `iam.user.edit`                     `PATCH /users/{id}`

  `iam.user.deactivate`               `PATCH /users/{id}/status`,
                                      `DELETE /users/{id}`

  `iam.role.view`                     `GET /roles`, permission role

  `iam.role.create`                   `POST /roles`

  `iam.role.assign`                   `PUT /roles/{id}/permissions`

  `iam.division.view`                 `GET /divisions`, permission
                                      division

  `iam.division.create`               `POST /divisions`

  `iam.division.assign`               `PUT /divisions/{id}/permissions`

  `iam.permission.view`               `GET /permissions`

  `iam.permission.submit`             Registry: ajukan dan kelola hak
                                      akses milik sendiri. Otomatis
                                      ada untuk Super Admin dan admin
                                      modul.

  `iam.permission.manage`             Registry: setujui atau tolak,
                                      kelola modul dan status domain.
                                      Otomatis ada untuk Super Admin.

  `iam.audit-log.view`                `GET /audit-logs`,
                                      `GET /platform/audit-logs`
  -----------------------------------------------------------------------

Slug didaftarkan lewat `POST /permission-registry/permissions` dengan
modul `identify-access` dan domain `iam`, lalu dipasang ke role atau
division dari antarmuka web. Slug `submit` dan `manage` ditambahkan
oleh query login, tidak dari tabel `permissions`.

### Catatan authorization yang penting

Keterangan berikut menggambarkan source code yang diperiksa:

-   `RequirePermission` dipasang pada seluruh route M1. Tidak ada route
    produksi yang dikunci ke Super Admin secara tetap.
-   Permission pada token berasal dari gabungan `role_permissions` dan
    `division_permissions` (hanya yang berstatus `approved`).
-   Route M1 memakai `AuthenticateCurrent`, yang membaca ulang akun,
    role, division, dan permission pada setiap request. Perubahan hak
    akses langsung berlaku untuk endpoint M1, dan akun atau role
    nonaktif ditolak walau token belum kedaluwarsa.
-   Klaim `permissions` pada token yang sudah diterbitkan tidak berubah.
    Modul lain yang hanya membaca klaim JWT baru melihat perubahan
    setelah pengguna login kembali atau token kedaluwarsa.
-   Aturan anti eskalasi untuk non Super Admin: tidak boleh mengubah
    role atau division miliknya sendiri (`PATCH /users/{id}`), tidak
    boleh mengubah permission role atau division miliknya sendiri, dan
    hanya boleh menambahkan slug yang ia miliki saat membuat role atau
    mengganti permission role dan division. Pelanggaran dijawab 403.
    Aturan ini belum berlaku untuk pemilihan role saat `POST /users`.
-   `GET /audit-logs` tetap menyaring berdasarkan `partner_id` token.
    Pemegang slug tanpa `partner_id` mendapat 403 di route ini dan
    memakai `/platform/audit-logs`.
-   Pemegang `iam.permission.manage` dapat menyetujui pengajuannya
    sendiri karena belum ada pencatatan pengaju. Berikan slug ini secara
    terbatas.
-   Pemeriksaan JWT pada M1 tidak otomatis mengamankan endpoint M2--M5.
    Setiap modul harus menerapkan validasi token dan authorization pada
    API miliknya.

## Daftar Endpoint

Base path seluruh resource M1:

``` text
/api/m1/v1
```

### Health dan dokumentasi

  -------------------------------------------------------------------------
  Method            Endpoint            Akses             Fungsi
  ----------------- ------------------- ----------------- -----------------
  GET               `/health`           Publik            Memeriksa
                                                          aplikasi
                                                          berjalan.

  GET               `/ready`            Publik            Memeriksa koneksi
                                                          database.

  GET               `/openapi.yaml`     Publik            Mengambil
                                                          spesifikasi
                                                          OpenAPI.

  GET               `/api/m1/v1/docs`   Publik            Membuka halaman
                                                          Scalar API
                                                          Reference.
  -------------------------------------------------------------------------

### Authentication

  -------------------------------------------------------------------------------
  Method            Endpoint                  Akses             Fungsi
  ----------------- ------------------------- ----------------- -----------------
  POST              `/auth/login`             Publik            Login dan
                                                                menerbitkan JWT.

  POST              `/auth/sessions/logout`   JWT valid dan       Mencabut JWT
                                                belum dicabut      yang dipakai
                                                                   di server dan
                                                                   mencatat audit
                                                                   LOGOUT.

  GET               `/me`                     Bearer            Mendapatkan
                                                                profil pengguna
                                                                sendiri.

  POST              `/auth/change-password`   Bearer            Mengubah kata
                                                                sandi sendiri.
  -------------------------------------------------------------------------------

### Pengalih modul

Pengguna yang sudah login di M1 dapat membuka aplikasi modul lain tanpa
login ulang. Token tidak pernah dikirim lewat URL. Yang lewat URL hanya
kode acak sekali pakai.

``` text
Frontend M1 --GET /me/modules-----------> daftar {code, name, app_url}
Frontend M1 --POST /auth/handoff {module} -> {code, expires_in, redirect_url}
Browser     --> {app_url}/sso/callback?code=...
Aplikasi modul --POST /auth/exchange {code, module} --> token (seperti login)
```

| Method | Endpoint | Akses | Fungsi |
|--------|----------|-------|--------|
| GET | `/me/modules` | JWT valid | Daftar modul yang boleh dibuka akun ini. |
| POST | `/auth/handoff` | JWT valid | Membuat kode serah-terima untuk satu modul. |
| POST | `/auth/exchange` | Publik | Menukar kode dengan token. Dipanggil aplikasi modul tujuan. |

**Aturan modul yang boleh dibuka.** Modul harus punya `app_url`, dan akun
harus Super Admin, admin modul itu, atau memegang minimal satu
permission `approved` milik modul itu lewat role atau division. Daftar
kosong dikirim sebagai `[]`. Pemeriksaan yang sama diulang di server saat
`handoff`. Modul yang tidak ada, tanpa `app_url`, atau bukan hak akun
dijawab 403 `MODULE_NOT_ALLOWED`.

**Kode serah-terima.** 32 byte acak dari `crypto/rand` (43 karakter
base64url). Database hanya menyimpan hash SHA-256, kode berlaku 60 detik,
hanya bisa ditukar sekali (ditandai terpakai dalam satu perintah SQL
atomik), dan terikat pada modul tujuan. Respons `handoff` dan `exchange`
memakai `Cache-Control: no-store`. Pembuatan kode dicatat di audit log
sebagai `SSO_HANDOFF`, dan penukarannya sebagai `LOGIN_SUCCESS`.

Contoh `POST /auth/handoff`:

``` json
{ "module": "m3-partner" }
```

``` json
{
  "success": true,
  "data": {
    "code": "q3Jv0Xx4m9Tn2QeZ8uVb1LkR7wYc5HdA6sFgPiNoJtE",
    "expires_in": 60,
    "redirect_url": "https://m3.araya.id/sso/callback?code=q3Jv0Xx4m9Tn2QeZ8uVb1LkR7wYc5HdA6sFgPiNoJtE"
  }
}
```

Contoh `POST /auth/exchange` (tanpa header `Authorization`). `module`
wajib berisi kode modul milik aplikasi pemanggil:

``` json
{ "code": "q3Jv0Xx4m9Tn2QeZ8uVb1LkR7wYc5HdA6sFgPiNoJtE", "module": "m3-partner" }
```

Respons 200 berbentuk sama dengan `POST /auth/login`
(`access_token`, `token_type`, `expires_in`). Status akun, role, dan
division diperiksa ulang saat penukaran. Semua penyebab kegagalan
(kode salah, sudah dipakai, kedaluwarsa, untuk modul lain, akun
nonaktif) dijawab 401 `INVALID_HANDOFF_CODE` dengan pesan yang sama,
supaya penyerang tidak bisa membedakannya.

**Yang harus dibuat tim modul lain:**

1.  Halaman `GET /sso/callback` yang membaca `code`, langsung
    menghapusnya dari address bar (`history.replaceState`), memanggil
    `POST /auth/exchange`, menyimpan token, lalu masuk ke beranda.
2.  Menjaga agar penukaran hanya berjalan sekali (React StrictMode
    menjalankan `useEffect` dua kali di mode dev).
3.  Memberi tahu Super Admin M1 alamat aplikasinya, untuk diisi sebagai
    `app_url` modul di registry.
4.  Mendaftarkan origin aplikasinya di `CORS_ALLOWED_ORIGINS` M1.

### Users

Seluruh route `/users` memerlukan Bearer JWT dengan slug `iam.user.*`
sesuai tabel pembatasan route (Super Admin selalu lolos). Pengecualian
adalah `POST /users`, yang juga menerima header `X-Service-Key` milik
M3. Pemegang slug melihat seluruh akun. Non Super Admin tidak boleh
mengubah role atau division akunnya sendiri lewat `PATCH /users/{id}`.

  -----------------------------------------------------------------------
  Method                  Endpoint                Fungsi
  ----------------------- ----------------------- -----------------------
  GET                     `/users`                Daftar akun dengan
                                                  pagination dan filter.

  POST                    `/users`                Membuat akun (JWT Super
                                                  Admin atau
                                                  `X-Service-Key` M3).

  GET                     `/users/{id}`           Detail akun.

  PATCH                   `/users/{id}`           Memperbarui nama, role,
                                                  atau division.

  PATCH                   `/users/{id}/status`    Mengaktifkan atau
                                                  menonaktifkan akun.

  DELETE                  `/users/{id}`           Menonaktifkan akun
                                                  secara soft.
  -----------------------------------------------------------------------

Filter daftar akun:

  -----------------------------------------------------------------------
  Parameter               Tipe                    Keterangan
  ----------------------- ----------------------- -----------------------
  `page`                  integer                 Halaman, default 1.

  `per_page`              integer                 Item per halaman,
                                                  default 20, maksimal
                                                  100.

  `partner_id`            integer                 Filter partner
                                                  (opsional).

  `q`                     string                  Pencarian nama atau
                                                  email.

  `role`                  string                  Filter kode role.

  `division`              string                  Filter kode division.

  `unit_usaha_id`         integer                 Filter unit usaha.

  `is_active`             boolean                 Filter status akun.

  `sort`                  string                  `created_at`,
                                                  `-created_at`, `name`,
                                                  `-name`, `email`, atau
                                                  `-email`. Default
                                                  `-created_at`.
  -----------------------------------------------------------------------

Body pembuatan akun:

``` json
{
  "partner_id": 15,
  "name": "Staf Operasional",
  "email": "staf@partner.example",
  "password": "Password123",
  "role": "manajer",
  "division": "operasional",
  "unit_usaha_id": 10
}
```

`name`, `email`, `password`, dan `role` wajib. `division`,
`partner_id`, dan `unit_usaha_id` bersifat opsional. Jika `division`
tidak dikirim, kosong, atau `null`, akun disimpan tanpa division dan
respons berisi `"division": null`.

Aturan role `partner`: role ini hanya diterima bila `partner_id`
diisi. Jika tidak, respons 422 dengan `fields.role` berisi
`Peran partner wajib disertai partner_id`. Aturan yang sama berlaku pada
`PATCH /users/{id}`, di mana akun target harus sudah memiliki
`partner_id`.

Body pembaruan akun:

``` json
{
  "name": "Nama Pengguna Baru",
  "division": "keuangan"
}
```

Minimal satu field harus dikirim. Field yang tidak dikirim tidak
berubah. `division` bernilai `null` atau string kosong mengosongkan
division akun, dan respons berisi `"division": null`. Email,
`partner_id`, dan `unit_usaha_id` tidak dapat diperbarui melalui
endpoint ini.

Body perubahan status:

``` json
{
  "is_active": false
}
```

Deaktivasi bersifat soft: data akun dan riwayatnya tetap disimpan. Akun
sendiri tidak dapat dinonaktifkan oleh pemilik akun tersebut.

#### Pembuatan akun partner oleh M3

Setelah admin M3 menyetujui partner, backend M3 memanggil M1 secara
server-to-server lewat HTTPS. Panggilan memakai `X-Service-Key`, sesuai
Panduan API Bersama bab 2, bukan JWT.

``` http
POST /api/m1/v1/users
X-Service-Key: <nilai M3_SERVICE_KEY>
Content-Type: application/json
```

``` json
{
  "name": "Budi Santoso",
  "email": "budi@partner.example",
  "password": "Password123",
  "role": "partner",
  "unit_usaha_id": 10,
  "partner_id": 15
}
```

Alur dan aturan:

-   Kunci hanya sah untuk `POST /users` dan hanya untuk `role: "partner"`.
    Role lain dijawab 403 `FORBIDDEN`.
-   `partner_id` wajib karena role `partner`. `division` tidak dikirim,
    sehingga akun partner dibuat tanpa division.
-   Password harus memenuhi aturan akun biasa: minimal 8 karakter,
    maksimal 72 byte, berisi huruf dan angka, dan tidak sama dengan email.
-   Header salah, atau `M3_SERVICE_KEY` belum diisi di server, dijawab 401
    `UNAUTHENTICATED`. Permintaan tidak dialihkan ke autentikasi JWT.
-   Email yang sudah terdaftar dijawab 409 `EMAIL_DUPLICATE`. Bila M3
    mengulang request setelah timeout dan menerima 409, akun kemungkinan
    sudah terbuat pada percobaan sebelumnya.
-   M3 menyimpan `id` dari respons 201 sebagai rujukan akun di M1.
-   M1 tidak memverifikasi `partner_id` dan `unit_usaha_id` ke M3. Nilai
    tersimpan apa adanya, jadi kebenarannya menjadi tanggung jawab M3.
-   Password yang tidak memenuhi aturan dijawab 422 pada field `password`,
    jadi M3 perlu memeriksanya saat partner mendaftar.
-   Respons sukses 201 memakai bentuk yang sama dengan pembuatan akun
    manual. Akun langsung aktif dan dapat login lewat UI M1.
-   Audit log `USER_CREATED` mencatat `actor_name` bernilai `M3 (service)`,
    `user_id` kosong, dan IP asal request. Agar IP terbaca benar di balik
    proxy, isi `TRUSTED_PROXIES`.
-   Kunci jangan dikirim dari browser dan jangan dimasukkan ke log.

### Roles dan permissions

Setiap route dijaga slug permission (Super Admin selalu lolos).

  Method   Endpoint                    Slug                    Fungsi
  -------- --------------------------- ----------------------- ---------------------
  GET      `/roles`                    `iam.role.view`         Daftar role global.
  POST     `/roles`                    `iam.role.create`       Membuat role global.
  GET      `/roles/{id}/permissions`   `iam.role.view`         Melihat permission role.
  PUT      `/roles/{id}/permissions`   `iam.role.assign`       Mengganti permission role.
  GET      `/permissions`              `iam.permission.view`   Melihat katalog permission.

Pengguna non Super Admin hanya boleh menyertakan slug yang ia miliki
saat membuat role atau mengganti permission role, dan tidak boleh
mengubah permission role miliknya sendiri. Pelanggaran dijawab 403.

Filter daftar role:

-   `page`
-   `per_page`
-   `is_active`

Contoh membuat role:

``` json
{
  "code": "supervisor_gudang",
  "name": "Supervisor Gudang",
  "description": "Mengelola aktivitas gudang",
  "permission_codes": [
    "iam.user.view",
    "iam.audit-log.view"
  ]
}
```

Contoh mengganti permission role:

``` json
{
  "permission_codes": [
    "iam.user.view",
    "iam.audit-log.view"
  ]
}
```

Array `permission_codes` kosong diperbolehkan untuk menghapus seluruh
penetapan permission pada role.

`GET /permissions` hanya menampilkan hak akses berstatus `approved`.
Permission baru didaftarkan lewat registry (bagian berikut). Role hanya
menerima slug `approved`; slug yang tidak ada, `pending`, atau
`rejected` ditolak 422.

### Registry hak akses

Mengikuti Kontrak Standar Slug RBAC v1.2. Semua route berada di bawah
`/permission-registry` dan memerlukan permission
`iam.permission.submit`. Endpoint persetujuan, modul, dan status
domain memerlukan `iam.permission.manage`. Pemegang `manage` harus
juga memegang `submit`.

  Method   Endpoint                               Akses
  -------- -------------------------------------- ---------------------
  GET      `/reference`                           Super Admin, admin modul
  GET      `/permissions`                         Super Admin, admin modul
  POST     `/permissions`                         Super Admin, admin modul
  PATCH    `/permissions/{slug}`                  Super Admin, admin modul pemilik
  DELETE   `/permissions/{slug}`                  Super Admin, admin modul pemilik
  POST     `/permissions/{slug}/approve`          `iam.permission.manage`
  POST     `/permissions/{slug}/reject`           `iam.permission.manage`
  POST     `/domains`                             Super Admin, admin modul
  PATCH    `/domains/{code}/status`               `iam.permission.manage`
  POST     `/actions`                             Super Admin, admin modul
  POST     `/modules`                             `iam.permission.manage`
  PATCH    `/modules/{code}`                      `iam.permission.manage`
  POST     `/actions/{code}/approve`              `iam.permission.manage`
  POST     `/actions/{code}/reject`               `iam.permission.manage`

Aturan penting:

-   **Admin modul** adalah akun yang ditunjuk Super Admin lewat
    `admin_user_id` saat membuat atau mengubah modul. Ia hanya boleh
    mengelola data modulnya sendiri (selain itu 403) dan tidak bisa
    membuka `/users`, `/roles`, `/divisions`, atau `/audit-logs`.
-   **Status hak akses:** ajuan admin modul selalu `pending` sampai
    Super Admin menyetujui. Pendaftaran Super Admin dengan aksi standar
    atau aksi kustom yang sudah disetujui langsung `approved`. Hanya
    `approved` yang boleh dipasang ke role dan masuk JWT.
-   **Aksi:** 25 aksi standar kontrak langsung boleh dipakai (disimpan
    sebagai konstanta di kode). Aksi kustom bisa diusulkan lewat
    `POST /actions` atau otomatis saat mendaftarkan hak akses dengan
    aksi yang belum dikenal (`pending`), lalu harus disetujui Super
    Admin. Menyetujui aksi tidak ikut menyetujui hak akses, sedangkan
    menolak aksi ikut menolak hak akses `pending` yang memakainya.
    Aksi `rejected` boleh diajukan ulang lewat `POST /actions` (kembali
    `pending`), sedangkan aksi `pending` atau `approved` ditolak 422.
    Sinonim seperti `read` atau `remove` ditolak.
-   **Ubah dan hapus hak akses:** `PATCH` hanya mengubah `name` dan
    `description` (slug tetap). `DELETE` ditolak 409 `PERMISSION_IN_USE`
    bila masih dipakai role atau division. Hak akses `rejected` dihapus
    lalu didaftarkan ulang. Admin modul hanya boleh mengelola hak akses
    modulnya sendiri (selain itu 403).
-   **Penangguhan domain:** hanya Super Admin. Domain `suspended` tidak
    bisa dipakai mendaftarkan hak akses baru, sedangkan hak akses yang
    sudah ada tetap `approved` dan tetap masuk JWT.
-   **Domain:** satu modul satu domain, langsung `active`. Ditolak bila
    berupa kode modul, nama layanan, atau alias (`auth`, `tenant`,
    `finance`, `catalog`).
-   **Registrasi atomik:** maksimal 100 entri per request. Bila satu
    entri gagal, tidak ada yang tersimpan. Galat per entri memakai key
    `permissions.{index}.slug`. Field `version` pada payload diabaikan.
-   Seluruh perubahan dicatat di audit log (`PERMISSION_REGISTERED`,
    `PERMISSION_REVIEWED`, `PERMISSION_UPDATED`, `PERMISSION_DELETED`,
    `PERMISSION_ACTION_PROPOSED`, `PERMISSION_ACTION_REVIEWED`,
    `PERMISSION_MODULE_CREATED/UPDATED`, `PERMISSION_DOMAIN_CREATED`,
    `PERMISSION_DOMAIN_STATUS_CHANGED`).

Contoh mendaftarkan hak akses:

``` json
{
  "version": "1.0",
  "module": "logistics-management",
  "permissions": [
    {
      "slug": "logistics.shipment.view",
      "name": "View Shipment",
      "description": "Melihat daftar pengiriman",
      "domain": "logistics"
    },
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

Urutan pemakaian: Super Admin membuat akun lalu modul
(`POST /modules`), admin modul mendaftarkan domain lalu hak akses,
Super Admin menyetujui, kemudian memasang hak akses ke role lewat
`PUT /roles/{id}/permissions`. Perubahan berlaku pada request
berikutnya karena sesi dibaca ulang dari database, tetapi klaim pada
token yang sudah terbit baru berubah setelah login ulang.

**Field `app_url` pada modul.** `POST` dan `PATCH /permission-registry/modules`
menerima `app_url` (alamat aplikasi modul untuk pengalih modul), dan
`GET /permission-registry/reference` menampilkannya di `modules[].app_url`.
Aturannya: opsional, maksimal 255 karakter, URL lengkap tanpa query,
fragmen, atau `user:pass@`, wajib `https` (`http` hanya untuk `localhost`
dan `127.0.0.1`), dan garis miring di akhir dibuang. Pelanggaran dijawab
422 pada `fields.app_url`. Pada `PATCH`, `app_url` yang tidak dikirim
dianggap `null` (dikosongkan), sama seperti `admin_user_id`, jadi klien
harus mengirim ulang nilai yang ada.

### Divisions

Setiap route dijaga slug permission (Super Admin selalu lolos).

  Method   Endpoint                      Slug                  Fungsi
  -------- ----------------------------- --------------------- ------------------------------
  GET      `/divisions`                  `iam.division.view`   Daftar division global.
  POST     `/divisions`                  `iam.division.create` Membuat division global.
  GET      `/divisions/{id}/permissions` `iam.division.view`   Melihat permission division.
  PUT      `/divisions/{id}/permissions` `iam.division.assign` Mengganti permission division.

Katalog permission untuk division sama dengan role (`GET /permissions`).
Non Super Admin tidak boleh mengubah permission division miliknya
sendiri (dibandingkan lewat kode division pada token) dan hanya boleh
menambahkan slug yang ia miliki. Perubahan dicatat di audit log dengan
aksi `DIVISION_PERMISSIONS_UPDATED`. Respons: `division_id` dan
`permission_codes`.

Contoh mengganti permission division:

``` json
{
  "permission_codes": [
    "iam.user.view",
    "iam.audit-log.view"
  ]
}
```

Filter daftar division:

-   `page`
-   `per_page`
-   `is_active`

Contoh membuat division:

``` json
{
  "code": "operasional",
  "name": "Operasional"
}
```

Kode harus menggunakan huruf kecil, angka, tanda hubung, atau garis
bawah.

### Audit Logs

  ------------------------------------------------------------------------------
  Method            Endpoint                 Akses             Fungsi
  ----------------- ------------------------ ----------------- -----------------
  GET               `/audit-logs`            `iam.audit-log.   Riwayat audit
                                             view` dan         untuk partner
                                             `partner_id`      terkait.
                                             pada token

  GET               `/platform/audit-logs`   `iam.audit-log.   Riwayat audit
                                             view`             seluruh platform.
  ------------------------------------------------------------------------------

Kedua endpoint mendukung `page` dan `per_page`. Data diurutkan dari
waktu terbaru (`created_at DESC`) dan ID terbesar lebih dahulu untuk
timestamp yang sama.

Route `/audit-logs` memeriksa slug `iam.audit-log.view`, lalu menyaring
data berdasarkan `partner_id` pada token. Pemegang slug tanpa
`partner_id` mendapat 403 di route ini.

## Format Request dan Response

### Header autentikasi

Endpoint terlindungi menggunakan:

``` http
Authorization: Bearer <access_token>
Content-Type: application/json
```

Endpoint login tidak memerlukan Bearer token.

### Respons sukses satu data

``` json
{
  "success": true,
  "data": {
    "id": 25,
    "name": "Staf Operasional"
  }
}
```

### Respons sukses daftar

``` json
{
  "success": true,
  "data": [],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 0,
    "total_pages": 0
  }
}
```

Daftar kosong tetap menggunakan HTTP 200.

### Respons gagal

``` json
{
  "success": false,
  "error": {
    "code": "FORBIDDEN",
    "message": "Anda tidak memiliki akses ke fitur ini"
  }
}
```

### Respons validasi

``` json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Data yang dikirim tidak valid",
    "fields": {
      "email": "Format email tidak valid"
    }
  }
}
```

### Status HTTP dan kode error

  ------------------------------------------------------------------------------
                          HTTP Kode umum                   Penggunaan
  ---------------------------- --------------------------- ---------------------
                           200 ---                         Operasi berhasil,
                                                           termasuk daftar
                                                           kosong.

                           201 ---                         Resource berhasil
                                                           dibuat.

                           400 `BAD_REQUEST`               Format JSON atau body
                                                           tidak valid.

                           400 `INVALID_PARAMETER`         Parameter query atau
                                                           path tidak valid.

                           401 `INVALID_CREDENTIALS`       Login gagal.

                           401 `UNAUTHENTICATED`           Token tidak ada,
                                                           tidak sah,
                                                           kedaluwarsa, atau
                                                           `X-Service-Key`
                                                           salah.

                           403 `FORBIDDEN`                 Pengguna tidak
                                                           memiliki kewenangan.

                           401 `INVALID_HANDOFF_CODE`      Kode serah-terima
                                                           salah, terpakai,
                                                           kedaluwarsa, untuk
                                                           modul lain, atau
                                                           akun nonaktif.

                           403 `MODULE_NOT_ALLOWED`        Akun tidak berhak
                                                           membuka modul itu,
                                                           atau modul belum
                                                           punya `app_url`.

                           404 `USER_NOT_FOUND` /          Akun atau role tidak
                               `NOT_FOUND`                 ditemukan.

                           409 `EMAIL_DUPLICATE`           Email sudah
                                                           terdaftar.

                           409 `ROLE_CODE_DUPLICATE`       Kode role sudah
                                                           digunakan.

                           409 `DIVISION_CODE_DUPLICATE`   Kode division sudah
                                                           digunakan.

                           409 `CANNOT_DEACTIVATE_SELF`    Akun sendiri tidak
                                                           boleh dinonaktifkan.

                           409 `USER_ALREADY_ACTIVE`       Akun sudah aktif.

                           409 `USER_ALREADY_INACTIVE`     Akun sudah nonaktif.

                           409 `USER_REFERENCE_INACTIVE`   Role atau division
                                                           akun tidak aktif saat
                                                           aktivasi.

                           422 `VALIDATION_ERROR`          Field request tidak
                                                           memenuhi validasi.

                           422 `OLD_PASSWORD_INVALID`      Kata sandi lama
                                                           salah.

                           500 `INTERNAL_ERROR`            Kesalahan internal
                                                           server.

                           503 `DATABASE_UNAVAILABLE`      Database tidak dapat
                                                           diakses pada
                                                           readiness check.
  ------------------------------------------------------------------------------

Pesan error mengikuti implementasi handler. Untuk kontrak final
antarmodul, perubahan kode atau pesan error harus diselaraskan pada
OpenAPI dan disepakati dengan pemakai API.

## Audit Log

Audit log disimpan di tabel `audit_logs`.

Informasi yang disediakan oleh model audit:

-   `id`
-   `partner_id`
-   `user_id`
-   `action`
-   `resource`
-   `resource_id`
-   `old_value`
-   `new_value`
-   `ip_address`
-   `actor_name`
-   `actor_email`
-   `created_at`

Aktivitas yang dicatat pada implementasi mencakup login berhasil/gagal,
perubahan kata sandi, pembuatan dan perubahan akun, perubahan status
akun, pembuatan role, penetapan permission role, pembuatan division,
penetapan permission division (`DIVISION_PERMISSIONS_UPDATED`),
perubahan modul registry (termasuk `app_url`), pembuatan kode
serah-terima modul (`SSO_HANDOFF`), dan logout.

Untuk akun yang dibuat M3 lewat `X-Service-Key`, `user_id` kosong dan
`actor_name` bernilai `M3 (service)`. Untuk pembuatan akun manual,
pelaku diambil dari akun yang login.

Password, JWT, kunci layanan, dan secret tidak boleh dimasukkan ke nilai
audit.

## Pengujian

Jalankan perintah dari root repository.

### Formatting

``` bash
gofmt -w .
```

Jika tidak ingin memformat seluruh project, jalankan `gofmt -w` pada
file Go yang berubah.

### Unit test dan package test

``` bash
go test ./...
```

Untuk mengabaikan hasil cache:

``` bash
go test ./... -count=1
```

### Static analysis

``` bash
go vet ./...
```

### SQLC

Jika query SQL berubah:

``` bash
sqlc generate
```

Setelah generate, jalankan kembali:

``` bash
go test ./...
go vet ./...
```

Jangan menyatakan pengujian lulus sebelum perintah benar-benar
dijalankan pada lingkungan dengan versi Go yang sesuai `go.mod`.

## Dokumentasi API

Spesifikasi OpenAPI berada pada:

``` text
docs/openapi.yaml
```

File tersebut di-embed oleh `docs/embed.go` dan disajikan melalui:

``` text
GET /openapi.yaml
```

Halaman Scalar API Reference tersedia di:

``` text
GET /api/m1/v1/docs
```

Pada lingkungan lokal:

-   OpenAPI: `http://localhost:8080/openapi.yaml`
-   API Reference: `http://localhost:8080/api/m1/v1/docs`

Jika endpoint atau DTO berubah, perbarui `docs/openapi.yaml` agar
kontrak dokumentasi sesuai dengan route, handler, dan response aktual.

## Deployment

Repository menggunakan entry point `main.go` di root. Untuk deployment
Vercel:

1.  Hubungkan repository ke project Vercel.
2.  Gunakan runtime Go yang sesuai dengan `go.mod`.
3.  Isi environment variable yang diperlukan melalui dashboard hosting.
4.  Pastikan konfigurasi database dapat diakses dari lingkungan
    deployment.
5.  Pastikan `JWT_SECRET` dan `JWT_EXPIRES_IN=8h` valid.
6.  Isi `M3_SERVICE_KEY` bila integrasi M3 dipakai, lalu bagikan nilainya
    ke tim M3 lewat pengelola server bersama.
7.  Setelah deploy, uji `/health` dan `/ready`.
8.  Periksa `/openapi.yaml` dan `/api/m1/v1/docs`.

`main.go` menggunakan environment `PORT` jika tersedia; jika tidak,
aplikasi menggunakan `APP_PORT`.

## Keterbatasan Implementasi Saat Ini

Bagian ini penting agar dokumentasi tidak dianggap menyatakan fitur yang
belum ada.

1.  **Pembaruan klaim:** perubahan role, division, atau permission tidak
    mengubah klaim token yang sudah diterbitkan. Endpoint M1 membaca
    ulang dari database pada setiap request sehingga berlaku langsung,
    tetapi modul lain yang hanya membaca klaim JWT baru melihatnya
    setelah login ulang atau token kedaluwarsa.
2.  **Permission route:** seluruh route M1 dijaga `RequirePermission`
    dengan slug `iam.*`. Slug tersebut harus didaftarkan lewat registry
    sebelum bisa dipasang ke role atau division.
3.  **Permission division:** dapat diatur lewat
    `GET` dan `PUT /divisions/{id}/permissions` dengan katalog yang sama
    seperti role.
4.  **Pembatasan division:** helper `RequireDivision` tersedia, tetapi
    belum dipasang pada seluruh route bisnis yang membutuhkan pembatasan
    division.
5.  **Role:** endpoint yang tersedia hanya daftar, pembuatan, melihat
    permission role, dan mengganti permission role. Update/delete/status
    role belum tersedia.
6.  **Division:** endpoint yang tersedia adalah daftar, pembuatan, serta
    melihat dan mengganti permission division. Update/delete/status
    division belum tersedia.
7.  **Integrasi M3:** pembuatan akun partner sudah tersedia lewat
    `POST /users` dengan `X-Service-Key`. Penerimaan event dan
    sinkronisasi status partner dari M3 belum tersedia pada router saat
    ini.
8.  **Kunci layanan:** hanya M3 yang memiliki kunci, dan kunci hanya
    berlaku untuk `POST /users`. Kunci dibaca dari environment saat
    aplikasi dimulai, sehingga penggantian kunci memerlukan restart.
9.  **Pencabutan token hanya berlaku di M1.** Modul lain yang memverifikasi
    JWT sendiri tetap menerima token yang sudah di-logout sampai `exp`,
    kecuali memanggil `GET /me`.
10. **Registry hak akses:** 14 slug M1 (lihat bagian Daftar slug `iam`)
    belum di-seed; seed hanya membuat modul `identify-access` dan
    domain `iam`. Slug tersebut perlu didaftarkan Super Admin lewat
    `POST /permission-registry/permissions`. Selama belum terdaftar,
    hanya Super Admin yang dapat memakai route M1.
11. **Subset slug pada akun:** `POST /users` dan `PATCH /users/{id}`
    belum membatasi role yang boleh dipilih pemegang `iam.user.create`
    atau `iam.user.edit` ke role yang slug-nya dimiliki pelaku.
12. **Data division dan unit usaha:** rencana sinkronisasi dari M2
    belum diimplementasikan. Division masih dikelola lewat tabel lokal.
    Kendala: endpoint division M2 baru mengembalikan `id` dan `nama`
    (belum ada kode) dan butuh service key.
13. **Pengalih modul tanpa batas laju:** `POST /auth/exchange` terbuka
    tanpa token. Kode 32 byte praktis tidak bisa ditebak, tetapi batas
    laju belum ada karena penghitungnya harus disimpan di database
    (deployment serverless) dan butuh tabel baru.
14. **Sesi terpisah antar modul:** token hasil `exchange` adalah sesi
    sendiri (`jti` berbeda). Logout di M1 tidak mencabut sesi di modul
    lain, dan sebaliknya.
15. **Super Admin di modul lain:** modul tujuan menentukan sendiri apakah
    `is_super_admin: true` berarti boleh semua di modulnya. Token HS256
    mewajibkan modul yang memverifikasi sendiri memegang secret yang
    sama.