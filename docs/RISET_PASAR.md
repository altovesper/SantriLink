# SantriLink: riset pasar dan perbandingan fitur

Dicari 15 dan 20 Des 2026 lewat pencarian web. Melengkapi `VALIDASI.md`.

**Batasan jujur:** pembanding lokal kebanyakan skripsi; produk komersial (ePesantren, Elsantri, PesantrenQu) hanya terlihat dari deskripsi toko aplikasi. Pembanding global (Orah, untuk sekolah berasrama) terdokumentasi lebih baik dan menjadi acuan kematangan.

## Ringkasan untuk portofolio

**Kalimat kartu portofolio:** SantriLink membantu pengurus pesantren membuat jadwal piket malam yang adil dan bisa dijelaskan, serta mengurus izin santri dari pengajuan wali sampai pindai QR di gerbang.

### Masalah yang dihadapi
1. **Skala besar, kerja manual.** Kemenag mencatat sekitar 42.391 pondok pesantren dengan sekitar 1,6 juta santri per Oktober 2025 ([Indonesia Baik](https://indonesiabaik.id/infografis/16-juta-santri-mewarnai-nusantara-di-mana-paling-banyak), [GoodStats](https://data.goodstats.id/statistic/10-provinsi-dengan-pondok-pesantren-terbanyak-2025-LlZsK)). Angka santri berbeda-beda antarsumber karena cakupannya berbeda; pakai "sekitar 42 ribu pesantren" saja.
2. **Perizinan lewat kertas dan telepon.** Riset lokal menemukan wali sering datang meminta izin di luar jadwal dan keamanan pondok kesulitan memantau izin; sistem digital dan pemindai QR diusulkan sebagai solusi ([Polije](https://sipora.polije.ac.id/43197/2/bab%201.pdf), [UNUJA](https://repository.unuja.ac.id/239/2/skripsi-17010087-bab2.pdf)).
3. **Piket dianggap tidak adil.** Jadwal dibuat tangan, sehingga mudah dituduh pilih kasih dan sulit menyesuaikan saat santri izin atau sakit. Tidak ditemukan produk pembanding yang menangani piket.
4. **Wali tidak dapat kabar** kapan anaknya keluar dan kembali.

### Solusi kami
| Masalah | Solusi SantriLink |
|---|---|
| Piket tidak adil | **Mesin piket otomatis** yang deterministik, dengan alasan pemilihan per santri dan grafik keadilan |
| Izin kertas | Pengajuan izin dari aplikasi wali, persetujuan berlapis, **surat izin QR** |
| Gerbang tidak terpantau | Aplikasi gerbang memindai QR (bisa luring), mencatat jam keluar dan kembali, menandai terlambat |
| Wali tanpa kabar | Kabar otomatis: izin disetujui, keluar, kembali, terlambat |
| Dasbor tidak ada | Siapa di pondok, siapa izin, siapa terlambat, siapa piket malam ini |

### Teknologi yang digunakan
Diperbarui 22 Des 2026 (sebelumnya TypeScript, Next.js, dan Expo).
- **Web:** Go (`net/http`), templ, htmx; dasbor diperbarui lewat Server-Sent Events.
- **Ponsel:** PWA untuk wali dan petugas gerbang, pemindai `BarcodeDetector` dengan cadangan zxing-wasm, antrean luring di IndexedDB.
- **Keamanan QR:** token bertanda tangan Ed25519, diverifikasi luring di gerbang.
- **Data:** PostgreSQL + sqlc + pgx, RLS sehingga wali hanya melihat anaknya.
- **Algoritma:** mesin piket sebagai paket Go murni, uji properti dengan rapid.
- **Laporan:** halaman siap cetak dengan CSS print.

## 1. Pembanding

| Produk | Pasar | Yang terverifikasi | Sumber |
|---|---|---|---|
| ePesantren Kepengasuhan | Indonesia | Kesehatan, progres tahfidz, konseling, catatan kunjungan wali | [App Store](https://apps.apple.com/id/app/epesantren-kepengasuhan/id6752682534) |
| Elsantri | Indonesia | Aplikasi pesantren (rincian tidak ditemukan) | [App Store](https://apps.apple.com/ca/app/elsantri/id6749019347) |
| PesantrenQu | Indonesia | Keuangan pesantren | [NU Online](https://nu.or.id/nasional/aplikasi-pesantrenqu-wujud-kemandirian-pesantren-dalam-pengelolaan-keuangan-Z65KN) |
| Riset perizinan santri | Indonesia | Izin keluar dan pulang, **pemindai QR**, jadwal izin untuk wali dan keamanan, chat wali-pengurus | [Polije](https://sipora.polije.ac.id/43197/2/bab%201.pdf), [UNUJA](https://repository.unuja.ac.id/239/2/skripsi-17010087-bab2.pdf) |
| **Orah** | Global (500+ sekolah berasrama) | Izin (*pass*) diajukan siswa, staf, atau orang tua; disetujui orang tua atau staf; aturan **persetujuan otomatis**; tanda keluar dan masuk; **roll call** dan *emergency roll*; check-in NFC; aplikasi staf, siswa, dan *checkpoint* | [Orah passes](https://www.orah.com/features/passes), [App Store staf](https://apps.apple.com/us/app/id1115908591), [G2](https://www.g2.com/products/orah) |

## 2. Matriks fitur

| Fitur | SantriLink | ePesantren | Riset lokal | Orah | Keputusan |
|---|---|---|---|---|---|
| Data santri, kamar, wali | Ada | Ada | Ada | Ada | Setara |
| Izin diajukan wali | Ada | ? | Ada | Ada (orang tua menyetujui) | Setara |
| Persetujuan berlapis (musyrif lalu pengasuh) | **Ditambah** | ? | ? | Ya | **Tiru** |
| Aturan persetujuan otomatis | **Ditambah** (mis. izin berobat < 3 jam) | ? | ? | Ya | **Tiru** dari Orah |
| QR di gerbang, jam keluar dan kembali | Ada | ? | Ada (riset) | Tanda keluar/masuk, NFC | Setara dengan riset; **QR bertanda tangan yang bisa dicek luring** sebagai sisi rekayasa |
| Tanda terlambat kembali + kabar ke wali | Ada | ? | ? | Ya | Setara |
| **Piket malam otomatis dan bisa dijelaskan** | **Ada** | Tidak ditemukan | Tidak ditemukan | Tidak ditemukan | **Pembeda utama** |
| Apel / roll call malam | **Ditambah** (ringan) | ? | Absensi | Ya, termasuk darurat | **Tiru**: cocok dengan piket malam |
| Pelanggaran ringan | Ditambah, terhubung ke kelayakan piket | ? | Ada | ? | Tiru minimal |
| Tahfidz, kesehatan, keuangan | Tidak | Ada | Ada | Sebagian | **Tidak dibuat**: fokus pada kepengurusan harian |

## 3. Kesimpulan untuk desain

1. **Piket malam yang bisa dijelaskan** tetap pembeda utama; tidak ada pembanding yang membahasnya.
2. Orah menunjukkan wujud produk matang untuk perizinan: tiga aplikasi (staf, siswa, checkpoint) dan aturan otomatis. SantriLink meniru polanya dengan versi pesantren: aplikasi **wali**, aplikasi **pengurus/gerbang**, dasbor **web**.
3. **Apel malam** ditambah karena alami dengan piket malam dan dasbor "siapa di pondok".
4. Posisikan sebagai alat kepengurusan harian yang fokus, bukan sistem pesantren lengkap.

## 4. Yang belum dicek

Fitur perizinan ePesantren dan Elsantri secara langsung; wawancara pengurus pesantren sungguhan untuk aturan piket dan izin.
