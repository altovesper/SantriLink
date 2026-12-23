# SantriLink: fondasi produk

## 1. Posisi

**Yang kami tawarkan:** "Kepengurusan pondok yang tenang dan adil." Pengurus tahu siapa di pondok, siapa izin, dan siapa piket malam ini, lengkap dengan alasannya. Wali tidak perlu menelepon untuk tahu kabar izin anaknya.

**Yang bisa dilakukan:**
1. Membuat jadwal piket malam otomatis untuk semua kamar, dengan alasan pemilihan dan grafik keadilan.
2. Mengurus izin dari pengajuan wali sampai pindai QR di gerbang, termasuk tanda terlambat.
3. Melihat keadaan pondok saat ini: di pondok, izin, terlambat, apel malam.

## 2. Persona

| Persona | Konteks | Tujuan | Ketakutan |
|---|---|---|---|
| **Ustadz Fauzan, 29, pengurus keamanan** | Laptop di kantor pengurus, ponsel saat keliling | Jadwal piket beres dalam menit, izin tidak menumpuk | Dituduh pilih kasih soal piket |
| **Ibu Aminah, 45, wali santri** | Ponsel Android, terbiasa WhatsApp, tinggal 200 km dari pondok | Mengajukan izin pulang anaknya, tahu kapan anaknya keluar dan sampai lagi | Formulir rumit, tidak ada kabar |
| **Kang Ujang, 38, petugas gerbang** | Ponsel di pos jaga, sinyal tidak stabil, malam hari | Pindai cepat, tahu izin sah atau tidak | Aplikasi macet saat santri antre |

Pendukung: **KH. Abdullah, pengasuh** (menyetujui izin level 2, membaca laporan bulanan cetak).

## 3. Peran per permukaan

Diperbarui 22 Des 2026: aplikasi mobile native diganti **PWA** (Progressive Web App) yang dipasang dari browser, dilayani server Go yang sama dengan web aplikasi. Alasannya: wali dan petugas gerbang hanya butuh beberapa layar, PWA bisa luring lewat service worker, dan tidak perlu toko aplikasi.

| Peran | PWA di ponsel | Web aplikasi di meja |
|---|---|---|
| Wali santri | **Utama** (PWA wali): anak saya, ajukan izin, kabar | Tidak |
| Petugas gerbang | **Utama** (PWA gerbang): pemindai QR luring | Tidak |
| Musyrif | Tidak; halaman apel malam dan persetujuan di web aplikasi dibuat responsif agar nyaman dibuka di ponsel | Apel malam, setujui izin level 1, piket kamarnya |
| Pengurus | Tidak | **Utama**: dasbor, piket, izin, santri, laporan |
| Pengasuh | Tidak | Persetujuan level 2, laporan |
| Pengunjung | Tidak | Landing + **simulasi piket** interaktif |

Pengurus bekerja di laptop kantor pengurus: layar lebar, papan ketik, data padat. Wali dan petugas gerbang bekerja dengan satu tangan di ponsel, sering dengan sinyal lemah. Dua kebutuhan itu tidak dipaksa menjadi satu tata letak.

## 4. Alur utama

**Piket malam (web):** pilih periode → mesin menghasilkan draf (grid kamar × tanggal) → klik sel membuka panel alasan ("Ahmad: 3 kali piket bulan ini, paling sedikit di kamarnya; terakhir piket 9 hari lalu. Dikecualikan: Rizki (izin pulang), Fadil (sakit).") → tukar dengan seret-lepas, sistem memeriksa bentrok → Terbitkan → notifikasi ke musyrif.

**Izin (wali, PWA):** pilih anak → jenis izin → tanggal dan jam keluar-kembali → penjemput → kirim → garis waktu status (Diajukan, Disetujui musyrif, Disetujui pengasuh) → QR aktif → kabar "Ahmad keluar 13.05" dan "Ahmad kembali 17.40".

**Gerbang (PWA):** buka langsung ke kamera → pindai → layar penuh hijau (sah, nama, foto, jam kembali) atau merah (alasan) → getar berbeda untuk sah/tidak (Vibration API bila didukung) → antre luring bila sinyal hilang.

**Dasbor pengurus (web):** angka besar di pondok / izin / terlambat; daftar terlambat paling atas; piket malam ini per kamar; izin menunggu persetujuan.

## 5. Peta layar

- **PWA wali:** Beranda (kartu anak dan status), Ajukan izin, Riwayat izin, Kabar, Profil.
- **PWA gerbang:** Pindai, Riwayat pindai (termasuk yang menunggu sinkron).
- **Web aplikasi (musyrif, responsif):** Persetujuan, Apel malam, Piket kamar.
- **Web aplikasi:** Panduan, Dasbor, Santri dan kamar, Piket malam (grid + keadilan), Izin, Apel, Laporan bulanan (siap cetak), Pengaturan aturan.
- **Web publik:** Landing, Simulasi piket (ubah jumlah kamar dan santri, lihat jadwal dan alasannya terbentuk).

## 6. Bahasa

Sapaan **Anda**, nada sopan, hangat, jelas. Istilah pesantren dipakai apa adanya. Salam pembuka boleh di layar wali ("Assalamu'alaikum, Ibu Aminah"), tidak di layar kerja pengurus.

| Antarmuka | Kode |
|---|---|
| Santri | `santri` |
| Wali santri | `guardian` |
| Pengurus, Musyrif, Pengasuh | `pengurus`, `musyrif`, `pengasuh` (enum) |
| Kamar | `room` |
| Piket malam | `duty` |
| Jadwal piket | `duty_roster` |
| Celah (kamar tanpa petugas) | `gap` |
| Izin keluar / Izin pulang | `leave_request` |
| Surat izin (QR) | `leave_pass` |
| Pindai gerbang | `gate_scan` |
| Terlambat kembali | `returned_late` |
| Apel malam | `roll_call` |

## 7. Base design

**Register:** formal (`../AGENTS.md` 4.4): tenang, garis halus, tanpa doodle dan tanpa bayangan keras.

**Kepribadian:** teduh, sopan, tertata. Gaya SCRIPTA paling lembut di sini: garis 1 px, tanpa bayangan offset, ruang lega, serif untuk judul. Hindari klise visual (kubah, bulan sabit, pola arabes berlebihan); cukup satu ornamen geometris halus sebagai pembatas.

**Gagasan visual: serambi.** Bagian atas setiap layar adalah atap zaitun gelap dengan kisi khatam (bintang delapan) bergaris emas tipis, ditutup deretan lengkung lancip bertiang seperti serambi pondok. Isi halaman berada di bawah atap itu, sehingga pemakai merasa dinaungi. Ini satu-satunya gerakan visual yang berani; panel di bawahnya tetap kertas tenang tanpa bayangan. Aturannya:
- Atap mengikuti waktu demo (`ui.Waktu`): malam dan subuh menampilkan gugus bintang delapan dari tanda SantriLink, siang lebih terang. Tidak memakai bulan sabit atau kubah.
- Di beranda wali, putra atau putri tampil di dalam satu lengkung dengan medali inisial, lalu kartu keadaan menyebut musyrif yang mendampingi.
- Surat izin memakai kisi khatam samar sebagai pola pengaman dan cap "Bertanda tangan pondok" di web dan ponsel.
- Aset ada di `web/static/ornament/` (SVG buatan sendiri).

| Token | Hex | Peran |
|---|---|---|
| `ink` | `#1E2418` | Teks |
| `paper` | `#F4EFE3` | Latar |
| `sheet` | `#FFFCF5` | Kartu |
| `olive` | `#4F5D2F` | Aksen utama, header, tombol |
| `gold` | `#C9962B` | Sorotan: piket malam ini, penanda terpilih |
| `night` | `#1F2A44` | Mode malam layar gerbang dan apel |
| `ok` / `late` / `no` | `#2F7D4F` / `#A86206` / `#B3392F` | Di pondok / terlambat / ditolak |
| `muted` | `#66705E` | Teks pendukung |

- **Huruf:** Fraunces (judul, angka dasbor), Hanken Grotesk (isi), IBM Plex Mono (NIS, kode), Noto Naskh Arabic (nama Arab bila ada).
- **Komponen khas:** grid piket kamar × tanggal dengan sel bernama dan warna latar per status (bukan titik); panel alasan bergaya catatan; kartu surat izin dengan QR besar dan tepi berlubang seperti tiket; layar gerbang hijau/merah penuh.
- **Layar malam:** gerbang dan apel otomatis memakai tema `night` setelah magrib supaya tidak menyilaukan.
- **Radius dan garis:** radius 4 px atau kurang, garis 1 px warna `ink` dengan opasitas rendah; tanpa bayangan offset. Status ditulis sebagai teks berwarna di tempatnya, tanpa chip kapsul bertitik.
- **PWA:** tab bawah wali Beranda, Izin, Kabar, Profil; ukuran sentuh minimal 44 px, aksi utama di jangkauan ibu jari. PWA gerbang tanpa tab: langsung kamera. Keduanya dikunci selebar ponsel (maks. 430 px) bila dibuka di layar lebar.
- **Token di kode:** token di atas menjadi CSS custom properties di `web/static/css/tokens.css`, dipakai sama oleh web aplikasi dan kedua PWA, sehingga warna, istilah, dan label status identik.

## 8. Teknologi yang dipamerkan

Tumpukan lengkap dan versinya ada di tabel Teknologi di `AGENTS.md` proyek. Ringkasnya: Go, templ, htmx, PostgreSQL + sqlc + pgx.

- Mesin piket sebagai paket Go murni (`internal/duty`), deterministik, diuji properti dengan rapid (tidak ada dua malam berturut-turut, selisih jumlah piket per kamar maksimal 1, hasil sama untuk masukan sama).
- Surat izin QR bertanda tangan Ed25519: ditandatangani server (`crypto/ed25519`), diverifikasi luring di PWA gerbang (WebCrypto).
- Pemindai di PWA: `BarcodeDetector` dengan cadangan zxing-wasm.
- Antre luring untuk pindai gerbang di IndexedDB lewat service worker tulis tangan, sinkron saat sinyal kembali.
- Dasbor pengurus diperbarui langsung lewat Server-Sent Events dan htmx.
- Row-Level Security per pesantren; wali hanya melihat anaknya.
- Pratinjau notifikasi bergaya pesan singkat (tampilan saja).
- Laporan bulanan siap cetak (CSS print).

## 9. Keputusan terbuka

Pesantren putra, putri, atau campur; persetujuan berlapis dipakai atau tidak; jam dan tugas piket; apakah wali melihat jadwal piket anaknya.
