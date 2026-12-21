# Panduan Pengalih Modul (SSO ringan dari M1)

Dokumen ini untuk tim modul lain (M2–M5) yang ingin aplikasinya bisa dibuka dari menu
**Pindah modul** di aplikasi M1 tanpa pengguna login ulang.

## Gambaran alur

```
Pengguna di M1 ── klik "Manajemen Partner" ──► POST /auth/handoff {module}
                                                │  (M1 memeriksa hak akses, membuat kode 60 detik)
                                                ▼
Browser dibawa ke  https://<app_url>/sso/callback?code=<kode>
                                                │
Aplikasi modul ── POST /auth/exchange {code, module} ──► token M1 baru
                                                │
                       simpan token, lalu arahkan ke halaman utama modul
```

- Token M1 **tidak pernah** dikirim lewat URL. Yang lewat URL hanya kode sekali pakai.
- Kode berlaku 60 detik, hanya bisa ditukar sekali, dan hanya oleh modul yang sama
  dengan saat kode dibuat.
- Token hasil penukaran sama persis dengan token dari `POST /auth/login`: klaim, masa
  berlaku, dan cara verifikasinya sama.

## Syarat agar modul muncul di menu

1. Modul sudah terdaftar di Katalog Hak Akses (tab **Modul**).
2. Super admin mengisi **Alamat aplikasi** modul itu, misalnya `https://m3.araya.id`.
   Wajib https (http hanya untuk `localhost`), tanpa query atau fragmen.
3. Akun pengguna adalah super admin, admin modul tersebut, atau memegang minimal satu
   hak akses **approved** milik modul itu lewat peran atau divisinya.
4. Origin aplikasi modul ada di `CORS_ALLOWED_ORIGINS` backend M1, karena
   `POST /auth/exchange` dipanggil dari browser.

## Yang perlu dibuat tim modul: halaman `/sso/callback`

Contoh React (sesuaikan penyimpanan token dengan aplikasi Anda):

```tsx
// Route: /sso/callback
const MODULE_CODE = "m3-partner"; // kode modul Anda di Katalog Hak Akses
const M1_API = "https://ppl-m1-be.vercel.app/api/m1/v1";

export default function SsoCallback() {
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const code = new URLSearchParams(window.location.search).get("code");
    // Hapus kode dari address bar & riwayat browser secepatnya.
    window.history.replaceState(null, "", "/sso/callback");
    if (!code) return setError("Kode tidak ditemukan.");

    fetch(`${M1_API}/auth/exchange`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ code, module: MODULE_CODE }),
    })
      .then((r) => r.json())
      .then((res) => {
        if (!res.success) throw new Error(res.error?.message);
        saveToken(res.data.access_token); // cara penyimpanan milik aplikasi Anda
        window.location.replace("/");
      })
      .catch(() => setError("Sesi dari M1 tidak valid atau kedaluwarsa. Silakan buka lagi dari M1."));
  }, []);

  return error ? <p>{error}</p> : <p>Menghubungkan akun…</p>;
}
```

Catatan:

- Di React StrictMode (mode dev), `useEffect` berjalan dua kali. Penukaran kedua akan
  ditolak karena kode sekali pakai. Simpan penanda di `useRef` agar penukaran hanya
  dijalankan sekali.
- Setelah mendapat token, panggil `GET /me` bila butuh profil dan daftar `permissions`
  terbaru.

## Endpoint

| Endpoint | Pemanggil | Keterangan |
|---|---|---|
| `GET /me/modules` | Frontend M1 (Bearer) | Daftar `{code, name, app_url}` yang boleh dibuka akun ini |
| `POST /auth/handoff` | Frontend M1 (Bearer) | Body `{module}` → `{code, expires_in, redirect_url}`; 403 `MODULE_NOT_ALLOWED` |
| `POST /auth/exchange` | Aplikasi modul (tanpa token) | Body `{code, module}` → sama dengan respons login; 401 `INVALID_HANDOFF_CODE` |

Detail lengkap ada di `docs/openapi.yaml` (tag **Pengalih Modul**).

## Catatan keamanan

- Kode disimpan di database sebagai hash SHA-256, bukan kode aslinya.
- Respons `handoff` dan `exchange` memakai `Cache-Control: no-store`.
- Status akun, peran, dan divisi diperiksa ulang saat penukaran. Akun yang dinonaktifkan
  di antara kedua langkah itu ditolak.
- Setiap serah-terima tercatat di audit log sebagai `SSO_HANDOFF`, dan penukarannya
  tercatat sebagai `LOGIN_SUCCESS`.
- Super admin bisa membuka semua modul yang punya `app_url`. Modul tujuan tetap harus
  memutuskan sendiri apakah `is_super_admin: true` berarti boleh semua di modulnya.
