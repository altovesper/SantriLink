<div align="center">

<img src="docs/brand/santrilink-app-icon.png" alt="Logo SantriLink" width="88" />

# SantriLink

**Kepengurusan pondok yang tenang dan adil.**

Jadwal piket malam yang bisa dijelaskan, dan surat izin dari ponsel wali sampai gerbang pondok.<br />
Proyek [SCRIPTA Team](https://scripta.web.id).

![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
![htmx](https://img.shields.io/badge/htmx-2.0-3d72d7)
![templ](https://img.shields.io/badge/templ-0.3-4F5D2F)
![Postgres](https://img.shields.io/badge/Postgres-RLS-336791?logo=postgresql&logoColor=white)
![PWA](https://img.shields.io/badge/PWA-luring-5A0FC8?logo=pwa&logoColor=white)
![Lisensi](https://img.shields.io/badge/lisensi-MIT-4F5D2F)

</div>

![SantriLink di web pengurus dan di ponsel wali](docs/readme/hero.jpg)

| | |
|---|---|
| **Masalah** | Jadwal piket malam disusun manual dan sering dituduh pilih kasih, sementara izin santri berjalan lewat kertas dan telepon, sehingga gerbang tidak tahu izin mana yang sah. |
| **Untuk siapa** | Pengurus keamanan pondok di meja kantor, wali santri di rumah, dan petugas gerbang di pos jaga. |
| **Yang kami bawakan** | Mesin piket yang menjelaskan setiap pilihannya, dan surat izin QR bertanda tangan yang bisa diperiksa gerbang tanpa sinyal. |
| **Teknologi** | Go, templ, htmx dengan Server-Sent Events, Postgres dengan Row-Level Security, sqlc, PWA dengan service worker. |

## Masalah yang dihadapi

1. **Piket malam terasa tidak adil.** Jadwal ditulis tangan per kamar. Saat ada yang protes, pengurus tidak punya catatan siapa sudah bertugas berapa kali dan kapan terakhir.
2. **Jadwal rusak saat ada yang izin atau sakit.** Santri yang pulang tetap tercantum, dan penggantinya dicari mendadak malam itu.
3. **Izin lewat telepon dan kertas.** Wali menelepon musyrif, musyrif meneruskan ke pengasuh, dan wali tidak tahu izinnya sudah disetujui atau belum.
4. **Gerbang tidak bisa memastikan izin sah.** Petugas menerima secarik kertas atau pesan singkat, padahal sinyal di pos jaga sering hilang.
5. **Santri terlambat kembali baru ketahuan besok.** Tidak ada satu tempat yang menunjukkan siapa di pondok, siapa di luar, dan siapa lewat batas.
6. **Wali menunggu kabar.** Mereka tidak tahu kapan anaknya keluar gerbang dan kapan sampai lagi.

## Untuk siapa

| Persona | Konteks | Memakai |
|---|---|---|
| **Ustadz Fauzan, pengurus keamanan** | Laptop di kantor pengurus, menyusun piket dan memutuskan izin | Web |
| **Ibu Aminah, wali santri** | Ponsel Android, tinggal 200 km dari pondok, terbiasa WhatsApp | PWA wali |
| **Kang Ujang, petugas gerbang** | Ponsel di pos jaga, malam hari, sinyal tidak stabil | PWA gerbang |

## Yang kami bawakan

| Masalah | Jawaban di SantriLink |
|---|---|
| Piket terasa pilih kasih | **Mesin piket** memilih yang paling sedikit bertugas, lalu yang paling lama tidak bertugas. Setiap sel punya alasan yang bisa dibaca |
| Jadwal rusak karena izin | Santri yang izin, sakit, atau baru piket semalam **dikecualikan otomatis**. Kamar yang kekurangan orang mendapat saran pinjaman dari kamar yang paling longgar |
| Izin lewat telepon | Wali **mengajukan dari ponsel**, lalu melihat garis waktu status: diajukan, disetujui musyrif, disetujui pengasuh |
| Gerbang tidak yakin | **Surat izin QR bertanda tangan Ed25519**, diverifikasi di ponsel petugas dengan kunci publik pondok, tetap jalan tanpa sinyal |
| Terlambat baru ketahuan besok | **Dasbor langsung** lewat Server-Sent Events: pindai di gerbang langsung mengubah angka di pondok, izin, dan terlambat |
| Wali menunggu kabar | Kabar "keluar 13.05" dan "kembali 17.40" muncul di PWA wali, lengkap dengan nama musyrif yang mendampingi |
| Data pondok tercampur | **Row-Level Security** per pesantren; wali hanya bisa membaca data anaknya sendiri, dijaga oleh basis data |

## Satu server, tiga permukaan

Pengurus bekerja di meja dengan layar lebar; wali dan petugas gerbang bekerja dengan satu tangan di ponsel. Ketiganya dilayani satu biner Go dan memakai istilah, status, dan warna yang sama.

### Web: pengurus

<table>
  <tr>
    <td width="50%"><img src="docs/readme/web-dasbor.jpg" alt="Dasbor pengurus" /></td>
    <td width="50%"><img src="docs/readme/web-piket.jpg" alt="Grid piket malam dengan panel alasan" /></td>
  </tr>
  <tr>
    <td align="center"><sub>Dasbor: siapa di pondok, siapa terlambat, izin yang menunggu</sub></td>
    <td align="center"><sub>Piket malam: grid kamar × tanggal, alasan per sel, tukar dengan pemeriksaan bentrok</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/readme/web-izin.jpg" alt="Antrean izin" /></td>
    <td width="50%"><img src="docs/readme/web-laporan.jpg" alt="Laporan bulanan siap cetak" /></td>
  </tr>
  <tr>
    <td align="center"><sub>Izin: setujui atau tolak dengan catatan, surat langsung terbit</sub></td>
    <td align="center"><sub>Laporan bulanan satu halaman untuk rapat pengurus, siap dicetak</sub></td>
  </tr>
  <tr>
    <td width="50%"><img src="docs/readme/web-landing.jpg" alt="Landing SantriLink" /></td>
    <td width="50%"><img src="docs/readme/web-panduan.jpg" alt="Panduan di dalam aplikasi" /></td>
  </tr>
  <tr>
    <td align="center"><sub>Landing: satu hari di pondok, dari gerbang siang sampai piket malam</sub></td>
    <td align="center"><sub>Panduan: siapa memakai apa, alur satu malam, yang belum ada di demo</sub></td>
  </tr>
</table>

### Ponsel: wali, gerbang, dan pengurus yang berkeliling

<table>
  <tr>
    <td width="25%"><img src="docs/readme/mobile-wali.png" alt="Beranda wali" /></td>
    <td width="25%"><img src="docs/readme/mobile-wali-ajukan.png" alt="Ajukan izin" /></td>
    <td width="25%"><img src="docs/readme/mobile-gerbang.png" alt="Pemindai gerbang" /></td>
    <td width="25%"><img src="docs/readme/mobile-dasbor-ponsel.png" alt="Dasbor di ponsel" /></td>
  </tr>
  <tr>
    <td align="center"><sub>Beranda wali</sub></td>
    <td align="center"><sub>Ajukan izin</sub></td>
    <td align="center"><sub>Pindai di gerbang</sub></td>
    <td align="center"><sub>Dasbor di ponsel</sub></td>
  </tr>
</table>

Tampilan memakai motif **serambi**: bagian atas setiap layar adalah atap zaitun berkisi khatam, ditutup deretan lengkung lancip. Di beranda wali, nama anak berada di bawah lengkung itu, dan kartu di bawahnya menyebut musyrif yang mendampingi. Warna atap mengikuti jam: malam hari memuat bintang delapan dari logo.

## Fitur

**Web pengurus**
- Dasbor langsung: di pondok, sedang izin, terlambat kembali; daftar terlambat diurutkan dari yang paling lama; piket malam ini; izin menunggu.
- Piket malam: susun periode, grid kamar × tanggal, panel alasan per sel, tukar dengan pemeriksaan bentrok (izin, sakit, dua malam berturut-turut), terbitkan.
- Izin: antrean persetujuan, tolak dengan catatan untuk wali, surat izin QR yang bisa dicetak.
- Santri dan kamar, laporan bulanan siap cetak dengan keadilan piket per kamar.
- Panduan di dalam aplikasi, pintasan `/` untuk cari, responsif sampai lebar ponsel.

**PWA wali**
- Beranda anak dengan status saat ini dan musyrif kamar.
- Ajukan izin, garis waktu status, surat izin QR bertanda tangan, kabar keluar dan kembali.

**PWA gerbang**
- Pemindai QR (`BarcodeDetector`, cadangan zxing-wasm), layar penuh hijau atau merah dengan getar berbeda.
- Verifikasi tanda tangan di perangkat dan antrean pindai luring di IndexedDB, dikirim ulang saat sinyal kembali.

**Tahap berikutnya:** apel malam per kamar, pengaturan jenis izin dan aturan persetujuan lewat layar, pesan WhatsApp sungguhan, masuk dengan kata sandi.

## Angka

| | |
|---|---|
| Data demo | 12 kamar, 83 santri aktif, 27 izin dipakai bulan ini, seed tetap agar tangkapan layar selalu sama |
| Mesin piket | 12 kamar × 14 malam disusun dalam **1,3 ms** (`go test -bench . ./internal/duty`, Ryzen 5 240) |
| Uji | 29 uji Go, termasuk 5 uji properti rapid untuk mesin piket dan 3 uji RLS terhadap Postgres sungguhan |
| Muat pertama | Web pengurus 230 KiB, PWA wali 228 KiB, PWA gerbang 194 KiB (tanpa langkah build JavaScript) |
| Biner | Satu berkas sekitar 21 MiB berisi server, templat, CSS, huruf, dan aset |

## Teknologi

| Lapisan | Pilihan | Alasan |
|---|---|---|
| Bahasa | Go 1.27 | Satu biner statis; konkurensi bawaan untuk SSE |
| HTTP | `net/http` stdlib | Pola metode dan wildcard sudah cukup, tanpa router tambahan |
| Templat | templ | Komponen bertipe yang diperiksa kompilator dan di-escape otomatis |
| Interaktivitas | htmx 2 + ekstensi SSE | Server tetap sumber kebenaran; potongan HTML diganti tanpa kerangka SPA |
| Data | PostgreSQL, pgx v5, sqlc, goose | SQL ditulis tangan dan dibangkitkan jadi kode bertipe; RLS per pesantren |
| Surat izin | `crypto/ed25519` + WebCrypto | Gerbang cukup memegang kunci publik untuk memverifikasi tanpa sinyal |
| PWA | Service worker tulis tangan, `idb` | Antrean luring yang bisa dijelaskan baris per baris |
| Uji | `testing`, rapid, Playwright | Uji properti mesin piket, uji RLS, tangkapan layar yang gagal bila konsol berisi galat |
| Gaya | CSS biasa dengan custom properties, Lucide | Tanpa langkah build Node di produksi |

## Menjalankan

Butuh Go 1.27, PostgreSQL 18 atau lebih baru, `templ`, dan `sqlc`.

```bash
# Postgres lokal di port 54329 dengan peran pemilik "santrilink"
initdb -D .pg -U santrilink && pg_ctl -D .pg -o "-p 54329" start
createdb -p 54329 -U santrilink santrilink

go run ./cmd/seed          # migrasi, kunci surat izin di ~/.santrilink, data demo
go run ./cmd/santrilink    # http://localhost:8790

go test ./...              # uji RLS jalan bila SANTRILINK_TEST_OWNER dan SANTRILINK_TEST_APP diisi
```

Buka `/demo` untuk melihat ponsel wali, laptop pengurus, dan ponsel gerbang berdampingan; tiap layar masuk sebagai orangnya sendiri, jadi satu surat izin bisa diikuti dari pengajuan sampai dipindai. Atau masuk sebagai satu peran dari halaman Masuk. Waktu demo dikunci di Sel, 22 Des 2026 pukul 20.15 WIB; jalankan dengan `-live-clock` untuk memakai jam sungguhan.

Setelah mengubah templat atau kueri: `templ generate` dan `sqlc generate`. Alat pengembangan (aset vendor, ikon, tangkapan layar) ada di `tools/` dan butuh Node.

## Struktur

```
cmd/santrilink     server: web pengurus, PWA wali, PWA gerbang, landing
cmd/seed           migrasi dan data demo tetap
internal/duty      mesin piket murni + uji properti
internal/leave     mesin status izin
internal/pass      token surat izin Ed25519
internal/store     pgx + RLS per transaksi, kueri sqlc
internal/web       handler, sesi dan peran, hub SSE
web/templates      komponen templ
web/static         CSS, JS PWA, service worker, ornamen, huruf
migrations         skema, enum, RLS, tampilan turunan
tools              aset vendor, ikon, tangkapan layar (Node, hanya pengembangan)
```

| Dokumen | Isi |
|---|---|
| [docs/RISET_PASAR.md](docs/RISET_PASAR.md) | Masalah, pembanding, matriks fitur |
| [docs/ERD.md](docs/ERD.md) | Model data dan aturan integritas |
| [docs/FONDASI.md](docs/FONDASI.md) | Persona, alur, bahasa, dan base design |
| [docs/VALIDASI.md](docs/VALIDASI.md) | Validasi awal terhadap produk sejenis |
| [docs/brand/](docs/brand/README.md) | Logo, ikon aplikasi, warna, motif serambi |
| [docs/showcase/](docs/showcase/README.md) | Tangkapan layar asli web dan ponsel |

## Dibuat oleh

<a href="https://scripta.web.id"><img src="web/static/scripta.png" alt="SCRIPTA Team" width="44" align="left" /></a>

SantriLink adalah proyek **SCRIPTA Team**: riset, model data, desain, sampai aplikasi web dan PWA. Punya pondok atau ide aplikasi yang mirip?<br />
[scripta.web.id](https://scripta.web.id) · works.scripta@gmail.com

## Lisensi

[MIT](LICENSE). Huruf Fraunces, Hanken Grotesk, dan IBM Plex Mono berlisensi SIL Open Font License; ikon dari [Lucide](https://lucide.dev) (ISC).
