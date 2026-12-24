# Showcase SantriLink

Tangkapan layar asli dari server demo, diambil dengan Chrome headless lewat `tools/shots.mjs`. Web di 1440 × 900, ponsel di 390 × 844 dengan skala 2. Skrip gagal bila konsol browser berisi galat, jadi setiap gambar di sini juga bukti muat pertama yang bersih.

Data berasal dari seed tetap dan waktu demo dikunci di Sel, 22 Des 2026 pukul 20.15 WIB, sehingga gambar selalu sama.

## Web pengurus

| Berkas | Layar |
|---|---|
| `landing.png` | Landing: jendela aplikasi yang berganti mengikuti jam pondok, lalu simulasi piket |
| `dasbor.png` | Dasbor: keadaan pondok, terlambat kembali, izin menunggu, piket malam ini |
| `piket.png` | Grid piket malam dengan panel alasan |
| `izin.png` | Antrean izin dan surat izin |
| `santri.png` | Santri dan kamar |
| `laporan.png` | Laporan bulanan siap cetak |
| `panduan.png` | Panduan di dalam aplikasi |

## Ponsel

| Berkas | Layar |
|---|---|
| `wali.png` | PWA wali: anak di bawah lengkung, status dan musyrif, surat izin |
| `wali-ajukan.png` | PWA wali: ajukan izin |
| `gerbang.png` | PWA gerbang: pemindai |
| `dasbor-ponsel.png`, `piket-ponsel.png` | Web pengurus di lebar ponsel |
| `landing-ponsel.png` | Landing di ponsel |
| `demo.png` | Demo tiga layar di 1920 × 1080: ponsel wali, laptop pengurus, ponsel gerbang |

## Mengambil ulang

```bash
go build -o bin/santrilink.exe ./cmd/santrilink && bin/santrilink.exe   # http://localhost:8790
cd tools && npm install && node shots.mjs && node readme.mjs
```

Jalankan `shots.mjs` dari folder `tools/` (jalurnya relatif). Skrip itu juga menulis versi JPEG kecil ke `web/static/shots/` untuk landing, jadi bangun ulang server dan jalankan sekali lagi bila landing ikut berubah. `readme.mjs` menyusun gambar README di `docs/readme/` dari berkas di folder ini.
