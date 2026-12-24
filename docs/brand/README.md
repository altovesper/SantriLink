# Identitas SantriLink

![Lembar identitas SantriLink](santrilink-identity.png)

Buka `index.html` di browser untuk lembar identitas lengkap.

## Gagasan

Tanda SantriLink adalah dua persegi yang ditumpuk menjadi bintang delapan (khatam), ornamen geometris yang akrab di dinding dan sajadah pesantren. Satu persegi adalah pondok, satu lagi rumah. Persegi kecil di tengah adalah santri yang dijaga keduanya: emas di latar terang, krem di latar gelap.

Tanda itu menjadi dasar motif **serambi** di aplikasi: atap zaitun dengan kisi khatam bergaris emas, ditutup deretan lengkung lancip bertiang. Isi setiap layar berada di bawah atap itu.

## Berkas

| Berkas | Pakai untuk |
|---|---|
| `santrilink-mark.svg` | Tanda di latar terang |
| `santrilink-mark-reverse.svg` | Tanda di latar gelap (sama dengan `web/static/brand-mark.svg`) |
| `santrilink-mark-mono.svg` | Satu warna (`currentColor`), di bawah 16 px atau cetak satu warna |
| `santrilink-lockup.svg`, `santrilink-lockup-reverse.svg` | Tanda dan wordmark (Fraunces SemiBold, sudah jadi garis) |
| `santrilink-app-icon.svg`, `.png` | Ikon aplikasi 1024 px, tanpa sudut; platform memotong sendiri |
| `santrilink-gate-icon.svg` | Ikon PWA gerbang dengan latar malam |
| `santrilink-identity.png` | Pratinjau lembar identitas |

Ikon PWA di `web/static/icon-*.png` dirender dari SVG ikon aplikasi oleh `tools/icons.mjs`. Ornamen serambi (kisi, lengkung, bintang malam) ada di `web/static/ornament/`.

## Konstruksi

Kisi 32 satuan. Dua persegi 18 × 18 dengan garis 2 dan sudut 1,5, satu diputar 45°. Persegi tengah 7 × 7 dengan sudut 1. Ruang kosong minimal seperempat lebar tanda di setiap sisi.

## Warna

| Nama | Hex | Peran |
|---|---|---|
| Atap | `#2B351B` | Atap serambi, ikon aplikasi |
| Zaitun | `#4F5D2F` | Tombol utama, tautan, status "Di luar" |
| Emas | `#C9962B` | Tanda, garis lengkung, fokus papan ketik |
| Kertas | `#F4EFE3` | Latar halaman |
| Lembar | `#FFFCF5` | Panel dan kartu |
| Tinta | `#1E2418` | Teks |

Status memakai warna yang sama di web dan ponsel: Di pondok `#2F7D4F`, Terlambat kembali `#A86206`, Ditolak `#B3392F`.

## Huruf

Fraunces untuk judul, Hanken Grotesk untuk isi dan tombol, IBM Plex Mono untuk label kecil dan kode surat izin. Semuanya berlisensi SIL Open Font License dan disajikan dari `web/static/vendor/fonts/`.

## Jangan

- Memutar, memiringkan, memberi bayangan, atau gradien pada tanda.
- Mengisi bidang bintang dengan warna; hanya persegi kecil di tengah yang berisi.
- Menambah bulan sabit, kubah, atau kaligrafi ke tanda atau atap.
- Memakai lengkung serambi miring atau terbalik; lengkung selalu berdiri.

## Logo pesantren contoh

Pondok Pesantren Darul Khatam di data demo fiktif dan sengaja tidak diberi logo sendiri; aplikasi hanya menuliskan namanya. Semua aset di folder ini digambar sendiri oleh SCRIPTA Team.
