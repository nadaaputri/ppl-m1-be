# Aturan Integrasi M1 dan M3: Registrasi Partner

| Atribut | Keterangan |
|---|---|
| Platform | Araya Business Hub |
| Modul | M1 (Identitas dan Hak Akses) dan M3 (Partner) |
| Versi | 1.0 (11 Desember 2026) |
| Status | **Usulan dari M1.** Endpoint M1 sudah dibuat dan diuji. Perlu disepakati tertulis dengan M3 |

---

## 1. Ringkasan singkat

- **M1 menyimpan akun dan izin**: siapa orangnya, bisa login atau tidak, perannya apa.
- **M3 menyimpan data partner**: profil usaha, unit usaha yang dipilih, dan status pendaftarannya.
- Seseorang **membuat akun di M1 dulu**, lalu **mendaftar sebagai partner di M3**.
- Saat admin M3 **menyetujui** pendaftaran, server M3 **memberi tahu M1**. M1 lalu mengubah peran akun itu dari `customer` menjadi `partner`.
- M3 dan M1 **tidak berbagi database**. Keduanya hanya saling mengenali lewat **`user_id`** (dari M1) dan **`partner_id`** (dari M3).

Analoginya: M1 adalah **bagian kepegawaian yang mencetak kartu identitas**, M3 adalah **bagian kemitraan yang menerima pendaftaran mitra**. Setelah kemitraan menyetujui, bagian kemitraan menelepon bagian kepegawaian supaya kartu identitas orang itu diganti menjadi kartu partner.

---

## 2. Istilah

| Istilah | Arti | Disimpan di |
|---|---|---|
| Akun | Identitas login (email, kata sandi, peran) | M1 |
| `user_id` | Nomor akun di M1. Ada di dalam token login | M1 |
| Peran `customer` | Peran awal setiap orang yang mendaftar sendiri | M1 |
| Peran `partner` | Peran akun yang pendaftaran partnernya disetujui | M1 |
| Pendaftaran partner | Form yang diisi calon partner di M3 | M3 |
| `partner_id` | Nomor data partner di M3 | M3 (disalin ke akun M1) |
| `unit_usaha_id` | Nomor unit usaha yang dipilih partner. Asalnya dari M2; selama M2 belum siap, M3 boleh memakai data sementara | M2/M3 (disalin ke akun M1) |
| Token (JWT) | "Kartu identitas digital" yang didapat saat login di M1, dikirim di setiap request | Dibuat M1 |
| Kunci layanan (`M3_SERVICE_KEY`) | Kata sandi rahasia **antar-server**, dipakai server M3 saat memanggil M1 | `.env` M1 dan `.env` server M3 |

---

## 3. Gambaran alur

```
  Calon partner          Aplikasi M3                 M1
       │                     │                        │
  1.   │── daftar akun ──────────────────────────────▶│  POST /auth/registrations
       │                     │                        │  (peran: customer)
  2.   │── login ────────────────────────────────────▶│  POST /auth/login
       │◀──────────────────────────────── token ──────│
       │                     │                        │
  3.   │── isi form partner ▶│  (kirim token)         │
       │   + pilih unit usaha│  ambil user_id dari    │
       │                     │  token, simpan status  │
       │                     │  "pending"             │
       │                     │                        │
  4.   │                     │  Admin M3 menyetujui   │
       │                     │── PUT partner-accounts ▶│  peran → partner
       │                     │   (X-Service-Key)      │  isi partner_id, unit_usaha_id
       │                     │◀────────── 200 OK ──────│
       │                     │  baru ubah status M3   │
       │                     │  menjadi "approved"    │
       │                     │                        │
  5.   │── login ulang ──────────────────────────────▶│  token baru berisi
       │◀──────────── token (role: partner) ──────────│  role partner + partner_id
```

---

## 4. Alur langkah demi langkah

### 4.1 Membuat akun (di M1)

1. Calon partner mendaftar di aplikasi: `POST /api/m1/v1/auth/registrations` dengan `name`, `email`, `password` (minimal 8 karakter).
2. M1 membuat akun dengan peran **`customer`**.
3. Calon partner login: `POST /api/m1/v1/auth/login`. Ia mendapat `access_token`.

> Frontend M3 boleh memanggil kedua endpoint ini langsung, atau mengarahkan pengguna ke halaman daftar/login milik M1. Yang penting: **akun selalu dibuat di M1**, M3 tidak menyimpan kata sandi.

### 4.2 Mengisi pendaftaran partner (di M3)

1. Calon partner membuka form pendaftaran partner di aplikasi M3. Setiap request membawa header `Authorization: Bearer <access_token>`.
2. Server M3 **memeriksa token** (lihat [bagian 6](#6-cara-m3-memeriksa-token-m1)) lalu mengambil `user_id` **dari token**, bukan dari isian form. Ini mencegah orang mendaftarkan akun milik orang lain.
3. Calon partner mengisi profil usaha dan **memilih satu unit usaha**.
4. M3 menyimpan pendaftaran dengan status **`pending`**. **M1 belum dipanggil.**
5. Calon partner bisa melihat status pendaftarannya di M3 dengan token yang sama.

### 4.3 Pendaftaran disetujui

1. Admin M3 menekan "Setujui".
2. Server M3 **memanggil M1 lebih dulu**:
   `PUT /api/m1/v1/integrations/m3/partner-accounts/{user_id}` dengan `status: "active"`.
3. Kalau M1 menjawab **200**, barulah M3 mengubah statusnya menjadi `approved`.
4. Kalau M1 menjawab **error**, M3 **tidak mengubah** statusnya dan menampilkan pesan error ke admin. Dengan begitu data M1 dan M3 tidak pernah berbeda.
5. Partner **login ulang** untuk mendapat token baru yang berisi `role: partner`, `partner_id`, dan `unit_usaha_id`. M3 sebaiknya menampilkan pesan: *"Pendaftaran disetujui. Silakan login ulang."*

### 4.4 Pendaftaran ditolak

- Admin M3 menekan "Tolak" dan mengisi alasan.
- **M1 tidak perlu dipanggil.** Akun tetap `customer`.
- Alasan penolakan disimpan dan ditampilkan oleh M3.

### 4.5 Partner ditangguhkan

1. Admin M3 menekan "Tangguhkan".
2. Server M3 memanggil M1 dengan `status: "suspended"`.
3. M1 mengubah peran kembali menjadi `customer` dan mengosongkan `partner_id` serta `unit_usaha_id`.
4. Akun **tetap bisa login**, supaya partner masih bisa membaca alasan penangguhan di M3. Ia hanya kehilangan izin partner.
5. Setelah M1 menjawab 200, M3 mengubah statusnya menjadi `suspended`.

### 4.6 Partner diaktifkan kembali atau pindah unit usaha

- Panggil endpoint yang sama dengan `status: "active"` dan `unit_usaha_id` yang berlaku.
- Untuk **pindah unit usaha**, kirim `status: "active"` dengan `unit_usaha_id` yang baru.

---

## 5. Kontrak endpoint M1 untuk M3

### 5.1 Ringkasan

| | |
|---|---|
| Method dan path | `PUT /api/m1/v1/integrations/m3/partner-accounts/{user_id}` |
| Dipanggil oleh | **Server (backend) M3 saja.** Jangan pernah dari browser atau frontend |
| Autentikasi | Header `X-Service-Key: <M3_SERVICE_KEY>` (bukan token login) |
| Dokumentasi lengkap | `http://localhost:8080/api/m1/v1/docs` (Swagger) |

### 5.2 Request

```http
PUT /api/m1/v1/integrations/m3/partner-accounts/42
X-Service-Key: <kunci rahasia, minimal 32 karakter>
Content-Type: application/json

{
  "partner_id": 7,
  "unit_usaha_id": 3,
  "status": "active"
}
```

| Field | Wajib | Keterangan |
|---|---|---|
| `{user_id}` (di URL) | Ya | `user_id` dari token calon partner, yang disimpan M3 saat pendaftaran |
| `partner_id` | Ya | ID partner di database M3, angka ≥ 1 |
| `unit_usaha_id` | Wajib bila `status: "active"` | ID unit usaha yang dipilih, angka ≥ 1 |
| `status` | Ya | `"active"` (disetujui/diaktifkan) atau `"suspended"` (ditangguhkan) |

### 5.3 Response berhasil (200)

```json
{
  "success": true,
  "data": {
    "user_id": 42,
    "role": "partner",
    "partner_id": 7,
    "unit_usaha_id": 3,
    "changed": true
  }
}
```

`changed: false` berarti akun **sudah** dalam keadaan yang diminta, jadi M1 tidak mengubah apa pun. Ini tetap dianggap berhasil.

### 5.4 Response gagal

Bentuk umum:

```json
{ "success": false, "error": { "code": "PARTNER_ALREADY_LINKED", "message": "Partner sudah terhubung ke akun lain" } }
```

| HTTP | `error.code` | Artinya | Yang harus dilakukan M3 |
|---|---|---|---|
| 401 | `SERVICE_KEY_INVALID` | Kunci layanan salah atau tidak dikirim | Cek `M3_SERVICE_KEY` di `.env` M3 |
| 503 | `INTEGRATION_DISABLED` | M1 belum mengisi `M3_SERVICE_KEY` | Hubungi tim M1 |
| 404 | `USER_NOT_FOUND` | `user_id` tidak ada di M1 | Cek `user_id` yang tersimpan |
| 409 | `ACCOUNT_NOT_ELIGIBLE` | Akun nonaktif, atau bukan akun `customer`/`partner` (mis. akun staf atau super admin) | Tolak pendaftaran, tampilkan pesannya ke admin |
| 409 | `PARTNER_ALREADY_LINKED` | Akun sudah terhubung ke partner lain, atau partner ini sudah terhubung ke akun lain | Cek data ganda di M3 |
| 422 | `VALIDATION_ERROR` | Isian salah, rinciannya di `error.fields` (mis. `unit_usaha_id` kosong saat `active`) | Perbaiki request |
| 500 | `INTERNAL_ERROR` | Gangguan di M1 | Coba lagi nanti, jangan ubah status di M3 |

### 5.5 Aturan penting

- **Satu akun hanya untuk satu partner, dan satu partner hanya untuk satu akun.**
- **Aman dipanggil berulang.** Kalau koneksi putus dan M3 tidak yakin request pertama berhasil, kirim ulang request yang sama.
- Setiap perubahan dicatat di **audit log M1** (`PARTNER_ACCOUNT_ACTIVATED` atau `PARTNER_ACCOUNT_SUSPENDED`, pelaku "Layanan M3").
- Di M1 perubahan langsung berlaku. **Token lama** masih berisi data lama sampai partner login ulang.

---

## 6. Cara M3 memeriksa token M1

Setiap request dari pengguna ke M3 membawa token M1. Server M3 wajib memeriksanya sebelum memercayai isinya.

| Pemeriksaan | Nilai |
|---|---|
| Algoritma | `HS256` saja (tolak algoritma lain) |
| Kunci | `JWT_SECRET`, **sama persis** dengan `.env` M1 |
| `iss` (penerbit) | `araya-business-hub` (nilai `APP_NAME` M1) |
| `exp` | Wajib ada dan belum lewat |

Isi token yang dipakai M3:

```json
{
  "user_id": 42,
  "name": "Siti",
  "role": "partner",
  "permissions": ["partner.profile.view", "partner.profile.edit"],
  "division": null,
  "partner_id": 7,
  "unit_usaha_id": 3,
  "is_super_admin": false,
  "iss": "araya-business-hub",
  "exp": 1765500000
}
```

- **Siapa orangnya:** `user_id`.
- **Boleh membuka fitur apa:** cek slug di `permissions` (mis. `partner.registration.approve`). Jangan memeriksa nama peran saja.
- **Data siapa yang boleh dilihat:** saring dengan `partner_id`. Partner hanya boleh melihat data dengan `partner_id` miliknya.

Contoh di Node.js (`jsonwebtoken`):

```js
const claims = jwt.verify(token, process.env.JWT_SECRET, {
  algorithms: ['HS256'],
  issuer: 'araya-business-hub',
});
```

> Kalau M3 perlu memastikan akun belum logout atau belum dinonaktifkan, M3 bisa memanggil `GET /api/m1/v1/me` dengan token yang sama. Untuk tugas kuliah, cukup dipakai di langkah penting (mis. sebelum menyimpan pendaftaran).

---

## 7. Pembagian tugas

### 7.1 Tugas M1

| No | Tugas | Status |
|---|---|---|
| 1 | Endpoint daftar akun, login, dan `/me` | Selesai |
| 2 | Token berisi `user_id`, `role`, `permissions`, `partner_id`, `unit_usaha_id` | Selesai |
| 3 | Config `M3_SERVICE_KEY` dan pemeriksa kunci layanan | Selesai |
| 4 | Endpoint `PUT /integrations/m3/partner-accounts/{user_id}` beserta aturan dan audit log | Selesai |
| 5 | Peran `partner` di seed | Selesai |
| 6 | Katalog hak akses: M3 bisa mendaftarkan izinnya sendiri, lalu super admin menyetujui | Selesai |
| 7 | Membagikan `JWT_SECRET` dan `M3_SERVICE_KEY` ke M3 lewat **chat pribadi** | Belum |
| 8 | Memasang izin M3 yang disetujui ke peran `partner` dan peran admin M3 | Setelah M3 mendaftarkan izinnya |

### 7.2 Tugas M3

| No | Tugas |
|---|---|
| 1 | Simpan `JWT_SECRET` dan `M3_SERVICE_KEY` di `.env` server M3. **Jangan di-commit**, jangan dipakai di frontend |
| 2 | Buat pemeriksa token M1 di server M3 ([bagian 6](#6-cara-m3-memeriksa-token-m1)) |
| 3 | Buat tabel pendaftaran partner yang menyimpan `user_id` (dari token), `unit_usaha_id`, status (`pending`, `approved`, `rejected`, `suspended`), dan alasan |
| 4 | Buat form pendaftaran dan daftar pilihan unit usaha (data sementara selama M2 belum siap) |
| 5 | Buat aksi setujui, tolak, tangguhkan, dan aktifkan kembali untuk admin M3 |
| 6 | Saat setujui, tangguhkan, atau aktifkan kembali: **panggil M1 dulu**, ubah status M3 hanya bila M1 menjawab 200 |
| 7 | Setelah disetujui, minta partner **login ulang** |
| 8 | Saring data partner memakai `partner_id` dari token |
| 9 | Minta akun admin modul ke super admin M1, lalu daftarkan domain dan izin M3 lewat Katalog Hak Akses (mis. `partner.registration.view`, `partner.registration.approve`) |

### 7.3 Disepakati bersama

1. Bentuk request, response, dan kode error di [bagian 5](#5-kontrak-endpoint-m1-untuk-m3).
2. Cara bertukar kunci rahasia (chat pribadi, bukan repo atau grup).
3. Aturan **satu partner hanya untuk satu unit usaha**.
4. Daftar nama izin M3 dan peran yang menerimanya.
5. Alamat server M1 yang dipakai M3 saat pengujian bersama dan saat deploy.

---

## 8. Daftar periksa uji bersama

- [ ] Calon partner bisa mendaftar dan login di M1, lalu token-nya diterima server M3.
- [ ] Token yang diubah sedikit atau kedaluwarsa ditolak server M3.
- [ ] Pendaftaran partner tersimpan dengan `user_id` dari token, status `pending`.
- [ ] Admin M3 menyetujui → M1 menjawab 200 → status M3 `approved`.
- [ ] Partner login ulang → token berisi `role: partner`, `partner_id`, `unit_usaha_id`.
- [ ] Menyetujui dua kali → M1 menjawab 200 dengan `changed: false`.
- [ ] Kunci layanan salah → 401 `SERVICE_KEY_INVALID`, status M3 tidak berubah.
- [ ] Partner yang sama dihubungkan ke akun lain → 409 `PARTNER_ALREADY_LINKED`.
- [ ] Ditangguhkan → token baru berperan `customer`, akun masih bisa login dan melihat alasan di M3.
- [ ] Diaktifkan kembali → peran kembali `partner`.
- [ ] Audit log M1 mencatat setiap perubahan dengan pelaku "Layanan M3".

---

## 9. Pertanyaan yang sering muncul

**Kenapa akun tidak dibuat oleh M3 saja?**
Karena login dan kata sandi dikelola M1 untuk semua modul. Kalau setiap modul membuat akun sendiri, satu orang akan punya banyak akun dan banyak kata sandi.

**Kenapa M3 harus memanggil M1 dulu sebelum mengubah statusnya sendiri?**
Supaya kedua data tidak pernah berbeda. Kalau M3 mengubah status dulu lalu panggilan ke M1 gagal, M3 akan menganggap orang itu partner padahal di M1 masih `customer`.

**Kenapa memakai kunci layanan, bukan token admin M3?**
Token admin bisa kedaluwarsa dan terikat ke satu orang. Kunci layanan menandakan bahwa yang memanggil adalah **server M3**, dan hanya bisa dipakai untuk endpoint integrasi ini.

**Kenapa partner harus login ulang?**
Isi token dibuat saat login. Token lama masih menyimpan `role: customer` sampai diganti token baru.

**Bagaimana kalau M2 (unit usaha) belum siap?**
M3 boleh memakai daftar unit usaha sementara dengan ID tetap. Saat M2 siap, cukup pastikan ID-nya sama, atau buat pemetaan.

**Apakah M1 perlu tahu profil usaha partner?**
Tidak. M1 hanya menyimpan `partner_id` dan `unit_usaha_id`. Profil, dokumen, dan alasan persetujuan tetap di M3.
