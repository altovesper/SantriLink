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

| Peran | Mobile | Web aplikasi |
|---|---|---|
| Wali santri | **Utama**: anak saya, ajukan izin, kabar | Tidak |
| Petugas gerbang | **Utama**: pemindai QR luring | Tidak |
| Musyrif | Apel malam, setujui izin level 1, piket kamarnya | Ringkasan |
| Pengurus | Persetujuan cepat | **Utama**: dasbor, piket, izin, santri, laporan |
| Pengasuh | Persetujuan level 2 | Laporan |
| Pengunjung | Tidak | Landing + **simulasi piket** interaktif |

## 4. Alur utama

**Piket malam (web):** pilih periode → mesin menghasilkan draf (grid kamar × tanggal) → klik sel membuka panel alasan ("Ahmad: 3 kali piket bulan ini, paling sedikit di kamarnya; terakhir piket 9 hari lalu. Dikecualikan: Rizki (izin pulang), Fadil (sakit).") → tukar dengan seret-lepas, sistem memeriksa bentrok → Terbitkan → notifikasi ke musyrif.

**Izin (wali, mobile):** pilih anak → jenis izin → tanggal dan jam keluar-kembali → penjemput → kirim → garis waktu status (Diajukan, Disetujui musyrif, Disetujui pengasuh) → QR aktif → kabar "Ahmad keluar 13.05" dan "Ahmad kembali 17.40".

**Gerbang (mobile):** buka langsung ke kamera → pindai → layar penuh hijau (sah, nama, foto, jam kembali) atau merah (alasan) → getar berbeda untuk sah/tidak → antre luring bila sinyal hilang.

**Dasbor pengurus (web):** angka besar di pondok / izin / terlambat; daftar terlambat paling atas; piket malam ini per kamar; izin menunggu persetujuan.

## 5. Peta layar

- **Mobile wali:** Beranda (kartu anak dan status), Ajukan izin, Riwayat izin, Kabar, Profil.
- **Mobile pengurus/gerbang:** Pindai, Riwayat pindai, Persetujuan, Apel malam, Piket kamar.
- **Web:** Dasbor, Santri dan kamar, Piket malam (grid + keadilan), Izin, Apel, Laporan bulanan (siap cetak), Pengaturan aturan.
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

**Kepribadian:** teduh, sopan, tertata. Gaya SCRIPTA paling lembut di sini: garis 1 px, tanpa bayangan offset, ruang lega, serif untuk judul. Hindari klise visual (kubah, bulan sabit, pola arabes berlebihan); cukup satu ornamen geometris halus sebagai pembatas.

| Token | Hex | Peran |
|---|---|---|
| `ink` | `#1E2418` | Teks |
| `paper` | `#F4EFE3` | Latar |
| `sheet` | `#FFFCF5` | Kartu |
| `olive` | `#4F5D2F` | Aksen utama, header, tombol |
| `gold` | `#C9962B` | Sorotan: piket malam ini, lencana |
| `night` | `#1F2A44` | Mode malam layar gerbang dan apel |
| `ok` / `late` / `no` | `#2F7D4F` / `#C77B12` / `#B3392F` | Di pondok / terlambat / ditolak |
| `muted` | `#66705E` | Teks pendukung |

- **Huruf:** Fraunces (judul, angka dasbor), Hanken Grotesk (isi), IBM Plex Mono (NIS, kode), Noto Naskh Arabic (nama Arab bila ada).
- **Komponen khas:** grid piket kamar × tanggal dengan sel bernama dan titik warna; panel alasan bergaya catatan; kartu surat izin dengan QR besar dan tepi berlubang seperti tiket; layar gerbang hijau/merah penuh.
- **Layar malam:** gerbang dan apel otomatis memakai tema `night` setelah magrib supaya tidak menyilaukan.
- **Mobile:** tab bawah wali Beranda, Izin, Kabar, Profil. Aplikasi gerbang tanpa tab: langsung kamera.

## 8. Teknologi yang dipamerkan

- Mesin piket sebagai fungsi murni di `packages/domain`, deterministik, diuji properti dengan fast-check (tidak ada dua malam berturut-turut, selisih jumlah piket per kamar maksimal 1).
- QR bertanda tangan Ed25519 (WebCrypto), diverifikasi luring di aplikasi gerbang.
- Pemindai: react-native-vision-camera (code scanner) di mobile; `BarcodeDetector` dengan cadangan di web.
- Antre luring untuk pindai gerbang, sinkron saat sinyal kembali.
- Pratinjau notifikasi bergaya pesan WhatsApp (tampilan saja).
- Laporan bulanan siap cetak (CSS print).

## 9. Keputusan terbuka

Pesantren putra, putri, atau campur; persetujuan berlapis dipakai atau tidak; jam dan tugas piket; apakah wali melihat jadwal piket anaknya.
