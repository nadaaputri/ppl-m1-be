**ARAYA BUSINESS HUB PLATFORM | STANDAR TEKNIS RBAC**

# Kontrak Standar Penulisan Slug Hak Akses (RBAC) Antar Modul

##### API / RBAC TECHNICAL STANDARD

| Atribut Dokumen | Keterangan |
|---|---|
| Nama Dokumen | Kontrak Standar Penulisan Slug Hak Akses (RBAC) Antar Modul |
| Platform | Araya Business Hub Platform |
| Versi | **1.2** (menggantikan 1.1) |
| Status | Standar Teknis Wajib |
| Audiens | Seluruh Tim Pengembang Modul |
| Komponen Integrasi | Central Auth/Admin Service (Modul M1) |
| Bahasa | Bahasa Indonesia |

> **Ringkasan perubahan v1.2.** Domain bisnis tidak lagi berupa daftar tetap. Setiap modul **mendaftarkan sendiri** domain, aksi kustom, dan hak aksesnya lewat **Katalog Hak Akses** di M1, dengan pengawasan super admin. Daftar lengkap perubahan ada di [Bagian 9](#9-riwayat-perubahan).

---

## Daftar isi

1. [Tujuan dan ruang lingkup](#1-tujuan-dan-ruang-lingkup)
2. [Format dan aturan penulisan slug](#2-format-dan-aturan-penulisan-slug)
3. [Domain bisnis](#3-domain-bisnis)
4. [Peran dan alur registrasi mandiri](#4-peran-dan-alur-registrasi-mandiri)
5. [Format JSON dan ketentuan validasi registrasi](#5-format-json-dan-ketentuan-validasi-registrasi)
6. [Checklist sebelum mendaftarkan](#6-checklist-sebelum-mendaftarkan)
7. [Integrasi lintas modul (kontrak JWT)](#7-integrasi-lintas-modul-kontrak-jwt)
8. [Ketentuan penutup dan kepatuhan](#8-ketentuan-penutup-dan-kepatuhan)
9. [Riwayat perubahan](#9-riwayat-perubahan)

---

## 1. Tujuan dan ruang lingkup

### 1.1 Tujuan

Dokumen ini menetapkan standar penamaan, pendaftaran, dan pemeriksaan **permission slug** yang wajib diikuti seluruh tim pengembang modul di Araya Business Hub Platform. Tujuannya:

- Mencegah konflik penamaan hak akses antar modul yang memiliki entitas atau aksi serupa.
- Menyeragamkan struktur hak akses agar dapat dikenali dan dikelola oleh Central Auth/Admin Service (M1).
- Memungkinkan setiap modul **mendaftarkan hak aksesnya sendiri** tanpa harus menunggu M1 mengetahui fitur modul tersebut.
- Mempermudah integrasi antar layanan melalui identifikasi hak akses berdasarkan domain bisnis.
- Mendukung penambahan modul dan fitur baru tanpa mengubah kontrak.
- Mempermudah pengelolaan Role-Based Access Control (RBAC): pemberian, pencabutan, dan evaluasi hak akses pengguna.

### 1.2 Ruang lingkup

Ketentuan ini berlaku untuk:

- Seluruh modul internal maupun eksternal yang terintegrasi dengan Araya Business Hub Platform.
- Seluruh domain bisnis, aksi kustom, dan hak akses baru yang didaftarkan ke Central Auth/Admin Service.
- Hak akses untuk autentikasi, otorisasi, pengelolaan data, transaksi, dan operasional bisnis.
- Registrasi melalui **Katalog Hak Akses** di M1 (form maupun impor JSON) dan melalui API.

### 1.3 Prinsip dasar

1. **Domain bisnis, bukan identitas teknis.** Segmen pertama slug adalah fungsi bisnis (`partner`), bukan kode modul (`m3`), nama repositori, atau nama layanan. Contoh benar: `partner.vendor.verify`. Contoh salah: `m3.vendor.verify`, `partner-service.vendor.verify`.
2. **Satu slug, satu makna** di seluruh platform. Slug adalah identitas global dan tidak dapat diubah setelah terdaftar.
3. **Kepemilikan jelas.** Setiap domain dimiliki tepat satu modul. Hanya modul pemilik yang boleh mendaftarkan hak akses di domain tersebut.
4. **Daftar sendiri, diawasi terpusat.** Modul mendaftarkan kebutuhannya sendiri; super admin M1 mengawasi, menyetujui aksi kustom, dan dapat menangguhkan domain yang melanggar.
5. Hak akses yang tidak memenuhi kontrak ini **tidak boleh** didaftarkan atau dipakai sebagai dasar pengecekan akses.

---

## 2. Format dan aturan penulisan slug

### 2.1 Format utama

Setiap hak akses wajib memakai **tiga segmen** yang dipisahkan titik:

```
domain.entitas.aksi
```

| Segmen | Nama | Definisi | Contoh |
|---|---|---|---|
| 1 | domain | Domain bisnis pemilik hak akses (terdaftar di registry, [Bagian 3](#3-domain-bisnis)). | `partner` |
| 2 | entitas | Objek atau sumber daya yang diakses. | `vendor` |
| 3 | aksi | Operasi yang diperbolehkan ([Bagian 2.5](#25-kosakata-aksi)). | `verify` |

### 2.2 Aturan penulisan karakter

| Aturan | Ketentuan | Contoh salah |
|---|---|---|
| Huruf | Wajib huruf kecil (lowercase). | `Partner.vendor.view` |
| Pemisah segmen | Titik (`.`). | `partner/vendor/view` |
| Pemisah kata | Tanda hubung (`-`). | `service_request`, `service request` |
| Karakter lain | Hanya huruf kecil, angka, titik, dan tanda hubung. | `vendor@verify` |
| Jumlah segmen | Tepat tiga. | `partner.vendor.view.detail` |
| Tanda hubung | **Disarankan** tidak di awal/akhir segmen dan tidak berurutan. | `partner.-vendor.view`, `audit--log` |

Angka diperbolehkan bila memang bagian dari nama, selama lolos regex.

### 2.3 Regex validasi

Sintaks slug divalidasi dengan regex berikut (tidak berubah dari v1.1):

```
^[a-z0-9-]+\.[a-z0-9-]+\.[a-z0-9-]+$
```

**Kode domain, kode aksi kustom, dan kode modul** memakai aturan yang lebih ketat (baru di v1.2), maksimal **30 karakter**:

```
^[a-z0-9]+(-[a-z0-9]+)*$
```

Regex hanya memeriksa bentuk. Makna bisnis (domain terdaftar dan milik modul pengaju, aksi termasuk kosakata) tetap diperiksa oleh registry ([Bagian 5.3](#53-ketentuan-validasi-registrasi)).

### 2.4 Contoh hasil validasi

| Slug | Status | Keterangan |
|---|---|---|
| `iam.user.view` | VALID | Format sesuai. |
| `organization.business-unit.create` | VALID | Pemisah kata memakai tanda hubung. |
| `partner.vendor.verify` | VALID | Format sesuai. |
| `billing.invoice.create` | VALID | Format sesuai. |
| `storefront.catalog.view` | VALID | Format sesuai. |
| `M1.user.view` | INVALID | Huruf kapital dan memakai kode modul. |
| `partner.vendor_list.view` | INVALID | Mengandung underscore. |
| `partner.vendor.view.detail` | INVALID | Empat segmen. |
| `partner vendor view` | INVALID | Mengandung spasi. |
| `partner.vendor.remove` | INVALID | `remove` adalah sinonim; gunakan `delete`. |
| `logistics.shipment.view` | VALID bersyarat | Hanya bila domain `logistics` terdaftar dan dimiliki modul pengaju. |

### 2.5 Kosakata aksi

#### 2.5.1 Aksi standar

Ke-25 aksi berikut **langsung boleh dipakai** semua modul:

| Aksi | Definisi |
|---|---|
| `view` | Melihat atau membaca data (termasuk mencari dan memfilter). |
| `create` | Membuat data atau entitas baru. |
| `edit` | Mengubah data yang sudah ada. |
| `delete` | Menghapus data. |
| `manage` | Mengelola keseluruhan operasi suatu entitas (lihat 2.5.3). |
| `verify` | Melakukan verifikasi data atau status. |
| `suspend` | Menangguhkan akses atau aktivitas. |
| `activate` | Mengaktifkan akun, layanan, atau entitas. |
| `deactivate` | Menonaktifkan akun, layanan, atau entitas. |
| `approve` | Memberikan persetujuan. |
| `reject` | Menolak permintaan atau pengajuan. |
| `submit` | Mengirimkan data atau pengajuan. |
| `update` | Memperbarui informasi atau status (lihat 2.5.3). |
| `export` | Mengekspor data. |
| `import` | Mengimpor data. |
| `pay` | Melakukan pembayaran. |
| `checkout` | Melakukan proses checkout. |
| `cancel` | Membatalkan transaksi atau permintaan. |
| `assign` | Menetapkan atau memberikan penugasan. |
| `revoke` | Mencabut akses, hak, atau penugasan. |
| `restore` | Memulihkan data atau entitas. |
| `download` | Mengunduh berkas atau dokumen. |
| `upload` | Mengunggah berkas atau dokumen. |
| `publish` | Mempublikasikan konten atau layanan. |
| `archive` | Mengarsipkan data. |

#### 2.5.2 Sinonim yang dilarang

Kata berikut **selalu ditolak**, karena sudah ada aksi standar dengan makna yang sama:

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

#### 2.5.3 Aturan pemakaian

- Gunakan **satu kata kerja** per hak akses; satu aksi untuk satu makna.
- **`edit` vs `update`:** gunakan `edit` untuk perubahan data umum oleh pengguna. Gunakan `update` hanya untuk pembaruan status/informasi yang dibedakan secara bisnis dari `edit`, misalnya `billing.order.update` untuk memperbarui status order. Satu entitas sebaiknya tidak memakai keduanya untuk hal yang sama.
- **`manage` adalah hak akses tersendiri, bukan gabungan.** Karena pencocokan memakai *exact match* ([Bagian 7.2](#72-struktur-payload-jwt)), memiliki `partner.partnership.manage` **tidak** otomatis memberi `partner.partnership.view`. Kalau sebuah fitur butuh keduanya, daftarkan dan berikan keduanya.
- Gunakan aksi spesifik (`approve`, `verify`, `suspend`) untuk proses bisnis yang konsekuensi otorisasinya berbeda.

#### 2.5.4 Aksi kustom (baru di v1.2)

Bila tidak ada aksi standar yang setara, modul boleh **mengusulkan aksi kustom**, misalnya `dispatch` untuk memberangkatkan pengiriman.

- Diusulkan lewat tab **Aksi → Usulkan aksi**, lewat opsi **"Usulkan aksi baru"** saat menambah hak akses, atau lewat impor JSON dengan field `action_description`.
- Wajib menyertakan **arti aksi** untuk ditinjau super admin.
- Selama belum disetujui, aksi berstatus **menunggu**, dan hak akses yang memakainya juga **menunggu** (belum bisa dipasang ke peran dan tidak masuk JWT).
- **Disetujui:** aksi bisa dipakai semua modul. Hak akses yang memakainya **tetap menunggu** sampai disetujui super admin satu per satu ([Bagian 4.3](#43-status)).
- **Ditolak:** hak akses yang memakainya ikut ditolak, dan kode aksi itu tidak dapat diusulkan ulang.
- Usulan ditolak otomatis bila berupa sinonim (2.5.2), sudah ada (standar maupun kustom), atau tidak memenuhi pola kode (2.3).

---

## 3. Domain bisnis

### 3.1 Domain didaftarkan oleh modul (baru di v1.2)

Pada v1.1 domain berupa lima nama tetap. Mulai v1.2, **setiap modul mendaftarkan sendiri domain bisnisnya** di Katalog Hak Akses, karena M1 tidak dapat mengetahui lebih dahulu fungsi bisnis seluruh modul.

- **Satu modul hanya memiliki satu domain**, dan satu domain hanya dimiliki **satu** modul. Pendaftaran domain kedua untuk modul yang sama ditolak. Pilih nama domain yang mencakup seluruh fungsi bisnis modul (lihat domain referensi di 3.2).
- Domain **langsung aktif** bila lolos validasi (3.3).
- **Super admin dapat menangguhkan** domain yang melanggar kontrak. Domain yang ditangguhkan tidak dapat dipakai untuk mendaftarkan hak akses baru; hak akses yang sudah ada tidak berubah.
- Pilih nama berdasarkan **fungsi bisnis** hak akses, bukan nama modul atau struktur repositori.

### 3.2 Domain referensi

Nama-nama berikut adalah **domain referensi**. Modul yang fungsinya sesuai **wajib memakai nama ini**, bukan nama lain yang bermakna sama:

| Domain | Cakupan fungsi | Status |
|---|---|---|
| `iam` | Identitas, autentikasi, akun, peran, hak akses, audit log | Sudah dimiliki M1 (`identity-access`) |
| `organization` | Organisasi, profil perusahaan, tenant, unit usaha | Belum dimiliki |
| `partner` | Kemitraan, pendaftaran dan verifikasi vendor | Belum dimiliki |
| `billing` | Quotation, invoice, pembayaran, order | Belum dimiliki |
| `storefront` | Etalase publik, katalog layanan, permintaan layanan, keranjang | Belum dimiliki |

Fungsi bisnis yang tidak tercakup di atas didaftarkan sebagai domain baru, misalnya `logistics`, `inventory`, atau `hr`.

### 3.3 Aturan nama domain

Domain baru ditolak bila:

| No. | Aturan | Contoh ditolak |
|---|---|---|
| 1 | Tidak memenuhi pola kode (2.3) atau lebih dari 30 karakter. | `Logistik`, `logistics_`, `-logistics` |
| 2 | Berupa kode modul. | `m3`, `m10` |
| 3 | Berupa nama repositori/layanan (berakhiran `-service`, `-svc`, `-api`, `-app`, `-fe`, `-be`, `-frontend`, `-backend`, `-repo`, `-module`). | `finance-service` |
| 4 | Berupa **alias** domain referensi. Alias v1.1 tidak lagi diperbolehkan. | `auth` (gunakan `iam`), `tenant` (`organization`), `finance` (`billing`), `catalog` (`storefront`) |
| 5 | Sudah dimiliki modul lain. | `iam` |

Nama yang **mirip** domain lain (misalnya `partners` dan `partner`) diberi peringatan. Pastikan memang fungsi bisnis yang berbeda sebelum melanjutkan.

### 3.4 Contoh per domain referensi

Contoh di bawah adalah **pola penamaan**. Daftarkan hanya hak akses yang benar-benar dipakai modul Anda.

#### `iam`: Identity & Access Management (milik M1)

| Entitas | Contoh |
|---|---|
| user | `iam.user.view`, `iam.user.create`, `iam.user.edit`, `iam.user.deactivate` |
| role | `iam.role.view`, `iam.role.create`, `iam.role.assign` |
| permission | `iam.permission.submit`, `iam.permission.manage` |
| audit-log | `iam.audit-log.view` |
| session | `iam.session.revoke` |

| Benar | Salah |
|---|---|
| `iam.user.view` | `m1.user.view`, `m1.users.read` |
| `iam.role.assign` | `iam.role_assignment.create` |
| `iam.audit-log.view` | `iam.audit_log.view` |

#### `organization`

| Entitas | Contoh |
|---|---|
| organization | `organization.organization.view`, `organization.organization.edit` |
| profile | `organization.profile.view`, `organization.profile.edit` |
| business-unit | `organization.business-unit.create`, `organization.business-unit.delete`, `organization.business-unit.manage` |
| member | `organization.member.assign`, `organization.member.revoke` |

| Benar | Salah |
|---|---|
| `organization.profile.view` | `m2.profile.view` |
| `organization.business-unit.create` | `organization.business_unit.create` |
| `organization.member.assign` | `organization.member.assign-access` |

#### `partner`

| Entitas | Contoh |
|---|---|
| vendor | `partner.vendor.view`, `partner.vendor.create`, `partner.vendor.verify`, `partner.vendor.approve`, `partner.vendor.reject`, `partner.vendor.suspend` |
| registration | `partner.registration.submit`, `partner.registration.approve` |
| partnership | `partner.partnership.manage` |

| Benar | Salah |
|---|---|
| `partner.vendor.verify` | `m3.vendor.verify` |
| `partner.registration.submit` | `partner.registration_submit` |
| `partner.partnership.manage` | `partner.manage.partnership` |

#### `billing`

| Entitas | Contoh |
|---|---|
| quotation | `billing.quotation.view`, `billing.quotation.create`, `billing.quotation.approve` |
| invoice | `billing.invoice.view`, `billing.invoice.create`, `billing.invoice.export` |
| payment | `billing.payment.view`, `billing.payment.pay`, `billing.payment.verify` |
| order | `billing.order.view`, `billing.order.update`, `billing.order.cancel` |

| Benar | Salah |
|---|---|
| `billing.invoice.create` | `m4.invoice.create` |
| `billing.payment.pay` | `billing.payment.pay-now` |
| `billing.quotation.approve` | `billing.quotation_approve` |

#### `storefront`

| Entitas | Contoh |
|---|---|
| catalog | `storefront.catalog.view` (termasuk pencarian katalog) |
| product | `storefront.product.view`, `storefront.product.create` |
| service-request | `storefront.service-request.create`, `storefront.service-request.view` |
| cart | `storefront.cart.view`, `storefront.cart.create`, `storefront.cart.delete`, `storefront.cart.checkout` |

| Benar | Salah |
|---|---|
| `storefront.catalog.view` | `m5.catalog.view`, `storefront.catalog.search` |
| `storefront.service-request.create` | `storefront.service_request.create` |
| `storefront.cart.delete` | `storefront.cart.remove` |
| `storefront.cart.checkout` | `storefront.checkout.checkout` |

---

## 4. Peran dan alur registrasi mandiri

### 4.1 Peran

| Peran | Wewenang di Katalog Hak Akses |
|---|---|
| **Super admin M1** | Membuat **modul pengaju** dan menunjuk admin modulnya. Melihat dan mengelola seluruh data. Menangguhkan/mengaktifkan domain. Menyetujui/menolak aksi kustom **dan hak akses yang diajukan admin modul**. Hak akses yang ia daftarkan sendiri langsung disetujui. Memasang hak akses yang disetujui ke peran. |
| **Admin modul** | Akun yang ditunjuk super admin untuk satu modul. Hanya dapat membuka Katalog Hak Akses. Mendaftarkan domain, aksi kustom, dan hak akses **untuk modulnya sendiri**. Dapat **melihat** seluruh katalog agar memakai ulang slug yang sudah ada, tetapi hanya dapat mengubah/menghapus milik modulnya. |

### 4.2 Alur

1. **Super admin** membuat akun untuk perwakilan tim modul (menu Pengguna).
2. **Super admin** membuat modul pengaju (mis. `logistics-management`) dan menunjuk akun tersebut sebagai **admin modul** (Katalog Hak Akses → tab Modul).
3. **Admin modul** login dan langsung diarahkan ke Katalog Hak Akses.
4. **Admin modul** mendaftarkan domain bisnis modulnya (tab Domain, atau tombol "+ Domain baru" di form hak akses).
5. **Admin modul** mendaftarkan hak akses, satu per satu lewat form atau sekaligus lewat **impor JSON** ([Bagian 5](#5-format-json-dan-ketentuan-validasi-registrasi)).
6. **Super admin** meninjau aksi kustom yang diusulkan (tab Aksi).
7. **Super admin** meninjau hak akses yang diajukan (tab Hak akses, baris berstatus Menunggu): setujui atau tolak.
8. **Super admin** memasang hak akses yang **disetujui** ke peran (menu Peran & hak akses).
9. Pengguna dengan peran tersebut menerima slug-nya di klaim `permissions` JWT ([Bagian 7](#7-integrasi-lintas-modul-kontrak-jwt)).

Perubahan akses (penunjukan admin modul, penetapan izin peran, persetujuan aksi) berlaku **setelah pengguna login ulang**, karena hak akses dibawa di dalam token.

### 4.3 Status

| Objek | Status | Arti |
|---|---|---|
| Domain | **Aktif** | Dapat dipakai modul pemilik untuk mendaftarkan hak akses. |
| | **Ditangguhkan** | Tidak dapat dipakai untuk hak akses baru; hak akses yang ada tetap berlaku. |
| Aksi kustom | **Menunggu** → **Disetujui** / **Ditolak** | Ditinjau super admin. Ditolak bersifat final. |
| Hak akses | **Menunggu** → **Disetujui** / **Ditolak** | Semua pengajuan admin modul berstatus Menunggu sampai ditinjau super admin. Hak akses yang didaftarkan super admin dengan aksi standar atau kustom yang disetujui langsung Disetujui. Hak akses dengan aksi kustom yang belum disetujui baru bisa disetujui setelah aksinya disetujui. |
| | **Disetujui** | Dapat dipasang ke peran/divisi dan masuk JWT. |
| | **Ditolak** | Ditolak super admin, atau aksinya ditolak. Boleh dihapus lalu diajukan ulang. |

**Hanya hak akses berstatus Disetujui** yang boleh dipasang ke peran, dikirim di JWT, dan dipakai sebagai dasar pengecekan akses.

### 4.4 Perubahan dan penghapusan

- **Slug tidak dapat diubah.** Yang dapat diubah hanya nama dan deskripsi.
- Hak akses yang **masih dipakai peran tidak dapat dihapus**. Cabut dari semua peran terlebih dahulu.
- Menghapus hak akses yang masih diperiksa di kode modul membuat pengecekan itu selalu menolak akses (HTTP 403). Koordinasikan dengan tim terkait sebelum menghapus.

---

## 5. Format JSON dan ketentuan validasi registrasi

### 5.1 Field payload

| Field | Tingkat | Tipe | Wajib | Keterangan |
|---|---|---|---|---|
| `version` | payload | String | Ya | Versi format payload, saat ini `"1.0"`. |
| `module` | payload | String | Ya | Kode modul pengaju yang **terdaftar**. Admin modul hanya boleh mengisi kode modulnya sendiri. |
| `permissions` | payload | Array | Ya | Daftar hak akses, minimal satu. |
| `slug` | entri | String | Ya | Slug sesuai kontrak. |
| `name` | entri | String | Ya | Nama yang mudah dibaca, mis. `Verify Vendor`. |
| `description` | entri | String | Ya | Penjelasan fungsi hak akses. |
| `domain` | entri | String | Ya | Harus sama dengan segmen pertama `slug`. |
| `action_description` | entri | String | Bila aksi kustom baru | Arti aksi untuk ditinjau super admin. |

### 5.2 Contoh payload

Satu payload berisi hak akses modul pengaju, semuanya di domain milik modul itu:

```json
{
  "version": "1.0",
  "module": "logistics-management",
  "permissions": [
    {
      "slug": "logistics.shipment.view",
      "name": "View Shipment",
      "description": "Melihat daftar dan detail pengiriman",
      "domain": "logistics"
    },
    {
      "slug": "logistics.shipment.create",
      "name": "Create Shipment",
      "description": "Membuat data pengiriman baru",
      "domain": "logistics"
    },
    {
      "slug": "logistics.shipment.dispatch",
      "name": "Dispatch Shipment",
      "description": "Memberangkatkan pengiriman ke kurir",
      "domain": "logistics",
      "action_description": "Memberangkatkan barang ke pihak pengirim"
    },
    {
      "slug": "logistics.stock.export",
      "name": "Export Stock",
      "description": "Mengekspor data stok gudang",
      "domain": "logistics"
    }
  ]
}
```

Pada contoh ini modul `logistics-management` memiliki domain `logistics`. Stok gudang dicatat sebagai entitas `stock` di domain yang sama, bukan domain baru. Entri `dispatch` adalah aksi kustom baru, sehingga hak akses itu berstatus **menunggu**.

### 5.3 Ketentuan validasi registrasi

| No. | Validasi | Kriteria |
|---|---|---|
| 1 | Format slug | Lolos regex 2.3, tepat tiga segmen. |
| 2 | Metadata | `name`, `description`, `domain` terisi; `version` dan `module` terisi. |
| 3 | Konsistensi domain | Field `domain` sama dengan segmen pertama slug. |
| 4 | Domain terdaftar | Domain ada di registry dan berstatus aktif. |
| 5 | Kepemilikan | Domain **dimiliki modul pengaju**; admin modul hanya mengirim atas nama modulnya. |
| 6 | Aksi | Pengajuan admin modul → menunggu. Pendaftaran super admin dengan aksi standar atau kustom yang disetujui → disetujui. Kustom menunggu/baru → menunggu. Sinonim atau kustom ditolak → **ditolak**. |
| 7 | Duplikasi | Slug belum terdaftar dan tidak berulang dalam payload. |
| 8 | Entitas | Nama entitas merepresentasikan objek bisnis yang benar (diperiksa saat peninjauan). |

**Registrasi bersifat atomik:** bila satu entri gagal, seluruh payload ditolak dan dikembalikan untuk diperbaiki. Katalog Hak Akses menampilkan hasil validasi per entri sebelum payload dikirim.

### 5.4 Penanganan duplikasi

1. Slug adalah identitas unik **global**.
2. Modul berbeda tidak boleh mendaftarkan slug yang sama, dan hal ini tercegah dengan sendirinya karena domain hanya dimiliki satu modul.
3. Bila hak akses yang dibutuhkan **sudah ada** dengan makna dan cakupan yang sama (termasuk milik modul lain), **pakai yang sudah ada**; jangan membuat slug baru.
4. Bila dibutuhkan hak akses baru, daftarkan slug baru sesuai kontrak.

---

## 6. Checklist sebelum mendaftarkan

### 6.1 Teknis

- [ ] Semua slug memakai format `domain.entitas.aksi`.
- [ ] Segmen pertama adalah domain bisnis **milik modul Anda** yang sudah terdaftar dan aktif, bukan kode modul atau nama repositori.
- [ ] Hanya huruf kecil, angka, titik, dan tanda hubung.
- [ ] Pemisah kata memakai tanda hubung, bukan underscore atau spasi.
- [ ] Aksi memakai kosakata standar. Aksi kustom hanya bila memang tidak ada padanannya, dan sudah disertai `action_description`.
- [ ] Tidak ada sinonim aksi standar (2.5.2).
- [ ] Nama entitas merepresentasikan objek bisnis yang benar.
- [ ] Tidak ada slug duplikat dalam payload.
- [ ] Field `domain` sama dengan segmen pertama slug.
- [ ] Hak akses dengan makna yang sama belum ada di katalog (cek dulu di tab Hak akses).

### 6.2 Administratif

- [ ] Modul Anda sudah terdaftar dan memiliki admin modul.
- [ ] Domain yang dibutuhkan sudah didaftarkan.
- [ ] Setiap hak akses memiliki nama dan deskripsi yang jelas.
- [ ] Daftar hak akses sudah diperiksa internal oleh tim modul.
- [ ] Payload JSON sudah lolos validasi di Katalog Hak Akses.

---

## 7. Integrasi lintas modul (kontrak JWT)

Modul dapat dikembangkan pada repositori, framework, bahasa, domain, dan server yang berbeda. Bagian ini menetapkan kontrak agar slug dapat diperiksa secara konsisten oleh semua modul melalui JWT yang diterbitkan M1.

### 7.1 Sifat agnostik

Slug adalah string biasa (UTF-8) di dalam JSON/JWT. Tidak butuh library atau format khusus.

| Stack | Representasi | Keterangan |
|---|---|---|
| Laravel (PHP) | `array` of string | Hasil decode JWT berupa array/objek PHP. |
| Node.js / Express | `string[]` | |
| Python / Django / FastAPI | `list[str]` | |
| Go | `[]string` | Atau `[]interface{}` pada `MapClaims`. |
| React / Next.js / Vue | `string[]` | Hanya untuk tampilan UI; **penegakan otorisasi wajib di backend**. |

### 7.2 Struktur payload JWT

```json
{
  "sub": "101",
  "role": "finance_staff",
  "permissions": [
    "organization.business-unit.manage",
    "billing.invoice.create"
  ],
  "iss": "araya-m1",
  "aud": ["araya-billing"],
  "iat": 1764900000,
  "exp": 1764903600
}
```

| Klaim | Tipe | Wajib | Ketentuan |
|---|---|---|---|
| `sub` | String | Ya | Identitas unik pengguna. |
| `role` | String | Ya | Kode peran aktif; **informatif saja**, tidak dipakai sebagai dasar pengecekan akses. |
| `permissions` | Array of String | Ya | Slug hak akses pengguna. Nama klaim wajib persis `permissions`. |
| `iss`, `aud`, `iat`, `exp` | Standar JWT (RFC 7519) | Direkomendasikan | Lihat 7.4. |

Ketentuan klaim `permissions`:

- Hanya berisi slug berstatus **Disetujui**.
- Setiap elemen lolos regex 2.3.
- Pengguna tanpa hak akses menerima **`[]`**, bukan `null` dan bukan klaim yang dihilangkan.
- Tidak ada slug duplikat.
- **Tidak ada wildcard** atau pencocokan sebagian; pencocokan selalu **exact match**.
- Untuk v1.2, hak akses bersifat **global** (tidak dibedakan per partner/tenant). Lihat Catatan implementasi.

### 7.3 Verifikasi mandiri (stateless)

Modul penerima memverifikasi JWT **sendiri** memakai kunci resmi dari M1 dan **dilarang** query ke database M1 saat memeriksa akses.

| No. | Langkah | Ketentuan |
|---|---|---|
| 1 | Ekstraksi token | Ambil dari header `Authorization: Bearer <token>`. Tidak ada / format salah → **401**. |
| 2 | Verifikasi tanda tangan | Validasi signature dan batasi algoritma yang diterima. Signature salah atau token kedaluwarsa → **401**. |
| 3 | Validasi `iss` dan `aud` | Bila klaim tersedia, tolak token yang bukan dari M1 atau bukan untuk modul Anda → **401**. |
| 4 | Pembacaan klaim | Pastikan `permissions` bertipe array. |
| 5 | Pencocokan slug | Cocokkan slug yang dibutuhkan endpoint secara exact match. Tidak ditemukan → **403**. |

Perubahan peran/hak akses baru berlaku setelah token baru diterbitkan (login ulang).

#### Contoh 1: PHP / Laravel (middleware, `firebase/php-jwt`)

```php
use Firebase\JWT\JWT;
use Firebase\JWT\Key;

public function handle($request, Closure $next, string $slug)
{
    try {
        $claims = JWT::decode($request->bearerToken(), new Key(config('auth.jwt_key'), config('auth.jwt_alg')));
    } catch (\Throwable $e) {
        return response()->json(['message' => 'Unauthenticated'], 401);
    }
    $permissions = (array) ($claims->permissions ?? []);
    if (!in_array($slug, $permissions, true)) {
        return response()->json(['message' => 'Forbidden'], 403);
    }
    return $next($request);
}

// Pemakaian:
// Route::post('/invoices', ...)->middleware('perm:billing.invoice.create');
```

#### Contoh 2: Node.js / Express (`jsonwebtoken`)

```js
const jwt = require("jsonwebtoken");

function requirePermission(slug) {
  return (req, res, next) => {
    const token = (req.headers.authorization || "").replace(/^Bearer\s+/i, "");
    let claims;
    try {
      claims = jwt.verify(token, process.env.AUTH_KEY, { algorithms: [process.env.AUTH_ALG] });
    } catch {
      return res.status(401).json({ message: "Unauthenticated" });
    }
    if (!Array.isArray(claims.permissions) || !claims.permissions.includes(slug)) {
      return res.status(403).json({ message: "Forbidden" });
    }
    req.user = claims;
    next();
  };
}

// Pemakaian:
// app.post("/invoices", requirePermission("billing.invoice.create"), handler);
```

#### Contoh 3: Python (`PyJWT`; dapat dibungkus decorator Django/FastAPI)

```python
import jwt  # PyJWT

def has_permission(token: str, slug: str) -> bool:
    # Melempar jwt.InvalidTokenError bila signature salah atau token kedaluwarsa → HTTP 401
    claims = jwt.decode(token, AUTH_KEY, algorithms=[AUTH_ALG])
    return slug in claims.get("permissions", [])

# has_permission(...) bernilai False → HTTP 403
```

#### Contoh 4: Go (`golang-jwt/jwt/v5`)

```go
func HasPermission(tokenStr, slug string, key any, alg string) (bool, error) {
	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(tokenStr, claims,
		func(t *jwt.Token) (interface{}, error) { return key, nil },
		jwt.WithValidMethods([]string{alg}))
	if err != nil {
		return false, err // token tidak valid → HTTP 401
	}
	perms, _ := claims["permissions"].([]interface{})
	for _, p := range perms {
		if s, ok := p.(string); ok && s == slug {
			return true, nil
		}
	}
	return false, nil // tidak ditemukan → HTTP 403
}
```

Contoh kode bersifat ilustratif. Setiap tim bebas memakai library JWT yang setara selama langkah verifikasi 7.3 terpenuhi. Nilai `AUTH_KEY`/`AUTH_ALG` mengikuti konfigurasi yang dibagikan resmi oleh M1.

### 7.4 Kunci dan masa berlaku

- **Direkomendasikan RS256** (asimetris): hanya M1 yang memegang private key, modul lain cukup public key. Idealnya M1 menyediakan endpoint JWKS dengan `kid` agar kunci dapat dirotasi.
- Bila memakai **HS256** (simetris), secret wajib disimpan di environment variable atau secret manager dan **tidak boleh** ditulis di repositori. Pemegang secret juga dapat menerbitkan token, jadi bagikan seminimal mungkin.
- Klaim `iss` dan `aud` **direkomendasikan kuat** agar token untuk satu modul tidak dapat dipakai di modul lain.
- Masa berlaku (`exp`) **sebaiknya singkat**, karena perubahan hak akses baru berlaku saat token baru diterbitkan dan modul lain tidak membaca daftar token yang dicabut (logout) di M1.

### 7.5 Isolasi namespace antar repositori

Setiap modul dikerjakan di repositori terpisah. Pada v1.2, tabrakan nama dicegah oleh **kepemilikan domain di registry**: satu domain hanya dimiliki satu modul.

- Setiap slug wajib diawali **domain yang terdaftar dan dimiliki modul pemiliknya**, bukan nama repositori, nama layanan, atau kode modul.
- Satu slug hanya memiliki satu makna otorisasi di seluruh platform.
- Modul hanya mendaftarkan slug di domain miliknya. Modul **boleh memeriksa** slug milik modul lain, asalkan slug tersebut sudah terdaftar dan disetujui.
- Slug yang belum terdaftar atau belum disetujui **tidak boleh** dipakai sebagai dasar pengecekan akses.

| Contoh slug | Status | Keterangan |
|---|---|---|
| `billing.invoice.create` | VALID | Domain terdaftar dan dimiliki modul pengaju. |
| `finance-service.invoice.create` | INVALID | Nama layanan sebagai domain. |
| `m4.invoice.create` | INVALID | Kode modul sebagai domain. |
| `billing.invoice.create` didaftarkan modul yang bukan pemilik `billing` | DITOLAK | Domain milik modul lain. |

---

## 8. Ketentuan penutup dan kepatuhan

1. Seluruh hak akses baru wajib memakai format `domain.entitas.aksi`.
2. Setiap modul wajib memakai domain bisnis yang sesuai fungsinya dan terdaftar atas nama modul tersebut.
3. Kode modul, nama repositori, atau nama layanan tidak boleh dipakai sebagai domain.
4. Aksi di luar kosakata standar hanya boleh dipakai setelah disetujui super admin M1.
5. Perubahan terhadap kontrak ini (format, kosakata aksi standar, aturan domain) harus disetujui pengelola Central Auth/Admin Service.
6. Seluruh hak akses yang terdaftar menjadi bagian dari tata kelola otorisasi terpusat platform.
7. Seluruh modul yang menerima request lintas layanan wajib menerapkan kontrak JWT pada Bagian 7, termasuk verifikasi mandiri tanpa query ke database M1.
8. Hak akses yang sudah ada dan belum sesuai kontrak (mis. kode `m1.*` lama) wajib dimigrasikan ke format v1.2.

#### ONE PLATFORM, ONE PERMISSION STANDARD

### `domain.entitas.aksi`

Satu standar penamaan, kepemilikan domain yang jelas, pendaftaran mandiri, dan pengawasan terpusat.

> **Catatan implementasi.**
> - Endpoint API Katalog Hak Akses beserta skema request/response, kode galat, dan aturan otorisasinya dijabarkan di [`docs/catatan-backend.md`](./catatan-backend.md). Sampai disahkan bersama tim backend, endpoint tersebut berstatus **usulan**.
> - Format payload registrasi (Bagian 5) sudah dipakai oleh form dan impor JSON di Katalog Hak Akses.
> - Hak akses masih bersifat **global**. Kebutuhan hak akses per partner/tenant (mis. boleh melihat invoice partner A tetapi tidak partner B) belum tercakup dan akan dibahas pada versi berikutnya.

---

## 9. Riwayat perubahan

### Versi 1.2

| Bagian | Perubahan |
|---|---|
| 2.5, 4.1–4.3, 5.3 | **Revisi 11 Desember 2026:** hak akses yang diajukan admin modul tidak lagi otomatis disetujui; super admin harus menyetujui atau menolaknya. Pendaftaran oleh super admin tetap langsung disetujui. Menyetujui aksi kustom tidak lagi ikut menyetujui hak akses yang memakainya. |
| 3.1, 5.2 | **Revisi 11 Desember 2026 (keputusan tim):** satu modul hanya memiliki satu domain. Contoh payload multi-domain diganti contoh satu domain. |
| 1.3 | Menambah prinsip kepemilikan domain dan pendaftaran mandiri dengan pengawasan terpusat. |
| 2.3 | Menambah aturan kode domain/aksi kustom/modul: pola `^[a-z0-9]+(-[a-z0-9]+)*$`, maks. 30 karakter. Regex slug tidak berubah. |
| 2.4 | Menambah contoh sinonim aksi dan slug dengan domain hasil pendaftaran. |
| 2.5 | Menambah daftar **sinonim terlarang**, memperjelas `edit` vs `update`, menegaskan bahwa `manage` adalah hak akses tersendiri (bukan gabungan), dan menambah **aksi kustom** dengan persetujuan super admin. |
| 3 | Domain **tidak lagi daftar tetap**: didaftarkan modul, satu modul boleh banyak domain, satu domain satu pemilik, dapat ditangguhkan. Lima domain v1.1 menjadi **domain referensi**. **Alias tidak lagi diperbolehkan.** |
| 3.4 | Memperbaiki contoh yang melanggar kontrak sendiri: `storefront.catalog.search` → `storefront.catalog.view` (`search` bukan aksi standar), `storefront.checkout.checkout` → `storefront.cart.checkout`. |
| 4 (baru) | Peran super admin dan admin modul, alur registrasi mandiri, status domain/aksi/hak akses, aturan ubah dan hapus. |
| 5.1 | Memisahkan field tingkat payload (`version`, `module`) dan tingkat entri; menambah `action_description`. |
| 5.2 | Contoh payload multi-domain kini konsisten dengan aturan kepemilikan (v1.1 menunjukkan satu modul mendaftarkan domain milik modul lain). |
| 5.3 | Menambah validasi domain terdaftar, kepemilikan, dan status aksi. Registrasi ditegaskan **atomik**. |
| 7.2 | Contoh JWT diperbaiki (`organization.unit.manage` → `organization.business-unit.manage`, sesuai entitas di Bagian 3). Hanya slug **disetujui** yang masuk klaim. |
| 7.3 | Menambah langkah validasi `iss`/`aud`. Contoh kode tidak lagi mengikat ke RS256 saja. |
| 7.5 | Isolasi namespace kini ditegakkan oleh kepemilikan domain di registry. |
| 8 | Menambah kewajiban persetujuan aksi kustom dan migrasi hak akses lama. |

### Versi 1.1

Versi awal: format tiga segmen, regex, kosakata aksi standar, lima domain kanonis beserta alias, format JSON registrasi, dan kontrak JWT multi-service.

---

Dokumen Standar Teknis Internal • Versi 1.2
