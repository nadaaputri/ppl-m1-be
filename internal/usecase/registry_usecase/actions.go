package registry_usecase

var standardActions = [][2]string{
	{"view", "Melihat atau membaca data"}, {"create", "Membuat data baru"},
	{"edit", "Mengubah data"}, {"delete", "Menghapus data"},
	{"manage", "Mengelola keseluruhan operasi entitas"}, {"verify", "Verifikasi data atau status"},
	{"suspend", "Menangguhkan akses atau aktivitas"}, {"activate", "Mengaktifkan entitas"},
	{"deactivate", "Menonaktifkan entitas"}, {"approve", "Memberikan persetujuan"},
	{"reject", "Menolak pengajuan"}, {"submit", "Mengirimkan data atau pengajuan"},
	{"update", "Memperbarui informasi atau status"}, {"export", "Mengekspor data"},
	{"import", "Mengimpor data"}, {"pay", "Melakukan pembayaran"},
	{"checkout", "Melakukan checkout"}, {"cancel", "Membatalkan transaksi"},
	{"assign", "Memberikan penugasan"}, {"revoke", "Mencabut akses atau penugasan"},
	{"restore", "Memulihkan data"}, {"download", "Mengunduh berkas"},
	{"upload", "Mengunggah berkas"}, {"publish", "Mempublikasikan konten"},
	{"archive", "Mengarsipkan data"},
}