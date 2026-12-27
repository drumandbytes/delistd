<!-- description: Penyiapan langkah demi langkah untuk pengguna baru: unduh Delistd, buat kata sandi aplikasi Gmail, jalankan wizard penyiapan, dan kirim permintaan penghapusan pertama Anda. -->

# Memulai, langkah demi langkah

Panduan ini ditujukan bagi orang yang belum pernah memakai baris perintah atau alat yang di-host sendiri. Waktu yang dibutuhkan sekitar 15 menit. Jika Anda buntu, langsung ke [Pemecahan masalah](#pemecahan-masalah).

Delistd berjalan di komputer Anda sendiri dan tidak memiliki server milik kami. Ke mana data Anda pergi:

- **Penyedia email Anda** (Gmail, dll.): menerima email yang dikirim Delistd dan mengizinkannya membaca balasan, menggunakan kata sandi aplikasi Anda.
- **Para broker data**: menerima permintaan penghapusan Anda, yang berisi nama Anda dan detail apa pun yang Anda masukkan. Itulah tujuan alat ini. Formulir opt-out dan tautan konfirmasi juga membuka situs web broker. Setiap broker yang Anda kirimi menerimanya, termasuk yang ternyata tidak menyimpan apa pun tentang Anda.
- **GitHub**: hanya jika Anda mengklik “Perbarui daftar broker” (atau menjalankan `delistd update-brokers`), dan saat itu Delistd mengunduh berkas publik. Tidak ada data Anda yang dikirim.
- **Agen AI Anda**: hanya jika Anda mengaktifkan [fitur MCP](mcp.md) yang masih eksperimental.

Tidak ada yang dikirim ke proyek Delistd, dan tidak ada pelacakan maupun telemetri.

## Sebelum Anda mulai

Anda memerlukan:

- Komputer yang menjalankan macOS, Windows, atau Linux. Delistd bukan aplikasi ponsel.
- Alamat email yang rela Anda pakai untuk mengirim (Gmail, iCloud, Fastmail, dan lainnya bisa dipakai). Delistd mengirim setiap permintaan penghapusan dari alamat itu, sehingga balasan broker masuk ke kotak masuk Anda.
- Nama Anda dan, jika Anda ingin broker menemukan Anda dengan andal, alamat pos Anda.

Anda **tidak** perlu bisa memrogram.

## Langkah 1: Tentukan cara pengiriman email

Delistd dapat mengirim email untuk Anda atau menyerahkannya kepada Anda untuk dikirim sendiri. Pilih satu sekarang, karena pilihan ini menentukan apa yang Anda masukkan nanti.

| | Delistd yang mengirim | Anda mengirim sendiri |
|---|---|---|
| Penyiapan | Satu langkah tambahan: membuat kata sandi aplikasi (di bawah) | Tidak ada yang perlu disiapkan |
| Kata sandi yang diberikan ke Delistd | Kata sandi aplikasi, bukan yang asli | Tidak ada |
| Usaha per broker | Tidak ada untuk pengiriman; sebagian balasan memerlukan tindakan Anda | Buka, tinjau, dan kirim setiap email secara manual |
| Cocok untuk | Kebanyakan orang | Orang yang tidak mau memberi akses email kepada alat apa pun |

Jika Anda memilih “kirim sendiri”, lompat ke [Langkah 5](#langkah-5-jalankan-wizard-penyiapan) dan pilih opsi **Lewati** di halaman email. Lihat [Mengirim secara manual](#mengirim-secara-manual) untuk cara kerjanya.

## Langkah 2: Dapatkan kata sandi aplikasi (Gmail)

Banyak orang bertanya: “Apakah saya harus memasukkan kata sandi Google saya?” Tidak. Delistd meminta **kata sandi aplikasi**, yaitu kata sandi terpisah sepanjang 16 karakter yang dibuat Google untuk satu aplikasi. Kata sandi ini hanya dapat mengirim dan membaca email, Anda dapat menghapusnya kapan saja, dan kata sandi Google asli Anda tetap rahasia.

Delistd tidak memakai “Masuk dengan Google” (OAuth). Google mewajibkan peninjauan aplikasi untuk itu, yang tidak mungkin dipenuhi alat sumber terbuka yang di-host sendiri. Kata sandi aplikasi adalah alternatif yang didukung.

1. Buka [myaccount.google.com/security](https://myaccount.google.com/security) dan masuk.
2. Cari **Verifikasi 2 Langkah**. Jika tertulis **Nonaktif**, aktifkan dan ikuti petunjuknya (nomor telepon atau aplikasi autentikator sudah cukup). Kata sandi aplikasi tidak tersedia tanpanya.
3. Buka [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Jika halaman menyebutkan pengaturan itu “tidak tersedia untuk akun Anda”, lihat [Pemecahan masalah](#pemecahan-masalah).
4. Ketik nama seperti `Delistd` dan klik **Buat**.
5. Google menampilkan kata sandi 16 karakter dalam kotak kuning, seperti `abcd efgh ijkl mnop`. Salin sekarang. Google tidak akan menampilkannya lagi. Spasi tidak berpengaruh saat Anda menempelkannya ke Delistd.

Biarkan jendela itu terbuka atau tempel kata sandi di suatu tempat sementara sampai Langkah 5.

Memakai penyedia lain? [Tabel penyedia](email-providers.md) mencantumkan apa yang dibutuhkan masing-masing (iCloud dan Fastmail juga memakai kata sandi aplikasi; Proton Mail memerlukan aplikasi Bridge-nya).

## Langkah 3: Unduh Delistd

Pilih baris yang sesuai dengan komputer Anda.

**macOS atau Linux dengan Homebrew** (buka aplikasi Terminal dan tempel kedua baris ini):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows, atau macOS/Linux tanpa Homebrew:**

1. Buka [halaman Releases](https://github.com/drumandbytes/delistd/releases/latest).
2. Di bawah **Assets**, unduh berkas untuk sistem Anda:
   - Windows: berkas berakhiran `_windows_amd64.exe` (misalnya `delistd_<version>_windows_amd64.exe`)
   - Mac dengan chip Apple (M1 atau lebih baru): `_darwin_arm64.tar.gz`
   - Mac dengan chip Intel: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (atau `_arm64` pada ARM)
3. Taruh di tempat yang mudah ditemukan, seperti folder Downloads. Di Mac atau Linux, klik dua kali berkas `.tar.gz` untuk mengekstraknya.

Tidak yakin Mac Anda yang mana? Menu Apple > **Tentang Mac Ini**: “Chip: Apple M…” berarti chip Apple, “Prosesor: Intel” berarti Intel.

Windows mungkin menampilkan layar biru “Windows protected your PC” saat pertama kali karena berkasnya tidak ditandatangani kode. Klik **More info**, lalu **Run anyway**. Di Mac, jika muncul pesan bahwa aplikasi tidak dapat dibuka, lihat [Pemecahan masalah](#pemecahan-masalah).

## Langkah 4: Jalankan Delistd

**Windows:** klik dua kali berkas `.exe` yang Anda unduh. Jendela hitam terbuka dan browser Anda membuka Delistd. Biarkan jendela hitam itu terbuka: menutupnya menghentikan Delistd.

**macOS (berkas unduhan):** klik dua kali berkas `delistd` yang sudah diekstrak. Terminal terbuka dan browser Anda membuka Delistd. Jika macOS menolak, lihat [Pemecahan masalah](#pemecahan-masalah).

**macOS atau Linux dengan Homebrew:** buka aplikasi **Terminal** (tekan Cmd+Spasi, ketik `Terminal`, tekan Enter), ketik `delistd` lalu tekan Enter.

**Linux (berkas unduhan):** buka terminal di folder yang berisi berkas itu dan jalankan `./delistd`.

Jika browser Anda tidak terbuka sendiri, buka **<http://localhost:8080>**. Alamat ini hanya berfungsi di komputer Anda sendiri. Untuk memakai port lain, jalankan `delistd serve -p 3000`.

## Langkah 5: Jalankan wizard penyiapan

Halaman ini memandu Anda melalui tiga layar.

**1. Selamat datang.** Klik **Mulai**. Jika Anda lebih suka bahasa lain, pemilih di footer halaman mengganti seluruh antarmuka (35 bahasa, lihat [languages.md](languages.md)); pilihan itu diingat di browser Anda.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-id-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-id-light.webp" alt="Layar Informasi Anda" width="420">
</picture>

**2. Informasi Anda.** Masukkan nama, alamat email, dan sebaiknya alamat serta negara Anda. Broker mencocokkan permintaan dengan data mereka memakai informasi ini, sehingga semakin akurat, semakin banyak data yang ditemukan. Data ini tetap berada di komputer Anda. Kolom opsional (telepon, tanggal lahir, nama lama) membantu tetapi tidak wajib. Setiap perusahaan yang Anda kirimi menerima isian yang Anda lengkapi, jadi isian opsional perlu dipertimbangkan.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-id-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-id-light.webp" alt="Layar Hubungkan Email Anda dengan Gmail terpilih" width="420">
</picture>

**3. Hubungkan Email Anda.**

- **Penyedia email:** pilih **Gmail** (atau penyedia Anda). Pengaturan server terisi otomatis. Abaikan menu tarik-turun **Pengaturan server**.
- **Alamat email:** alamat Gmail Anda.
- **Kata sandi aplikasi:** tempel kode 16 karakter dari Langkah 2.
- Klik **Lanjutkan**.

Untuk mengirim secara manual, klik **Lewati** di bawah tombol Lanjutkan dan biarkan kolomnya kosong.

Delistd lalu menawarkan untuk mengirim **email uji** ke diri Anda sendiri. Klik tawaran itu, periksa kotak masuk (dan folder spam) Anda, lalu lanjutkan. Jika pengujian gagal, lihat [Pemecahan masalah](#pemecahan-masalah).

## Langkah 6: Kirim permintaan pertama Anda

1. Buka **Broker** di menu atas. Baca **Sebelum pengiriman pertama Anda**: di sana terlihat berapa perusahaan yang akan menerima email dan data Anda yang mana yang ada di setiap surat. Delistd tidak tahu mana di antaranya yang menyimpan data Anda: banyak yang akan menjawab tidak memiliki apa pun, dan email yang sudah terkirim tidak dapat ditarik kembali.
2. Pilih siapa yang menerima permintaan Anda, centang “Kirim hanya data yang diperlukan untuk menemukan catatan saya” bila perlu, lalu tekan **Simpan dan izinkan pengiriman**. Untuk melihat dahulu, buka **Filter pengiriman lanjutan** dan tekan **Pratinjau Kirim ke Semua**.
3. Klik **Kirim ke Semua**. Anda diminta mengonfirmasi terlebih dahulu berapa banyak perusahaan yang akan menerima email sekarang. Delistd mengirim hingga 450 email per hari (tepat di bawah batas Gmail) dan melanjutkan pada proses berikutnya sampai setiap broker telah dihubungi.
4. Biarkan selama beberapa hari. **Dasbor** menampilkan siapa yang membalas dan apa yang memerlukan Anda.

Kirim ke Semua mengirim email ke broker yang menerima permintaan lewat email (lebih dari 1.000 dari 1.400+ dalam daftar). Sisanya hanya menerima formulir opt-out di situs mereka sendiri; halaman **Broker** menandainya dan menautkan formulirnya, dan Anda menyelesaikannya sendiri.

Sebagian broker menjawab dengan tautan untuk diklik atau formulir untuk diisi. Delistd mencantumkannya di halaman **Alur**, sehingga Anda dapat melihat apa yang memerlukan Anda. [Balasan broker](broker-replies.md) menjelaskan arti setiap jenis balasan.

Negara Anda menentukan suratnya. Profil UE dan EEA mengirim surat GDPR, dalam bahasa broker bila terjemahannya ada. Ke-20 negara yang memiliki surat hukum lokal, dari Britania Raya, Brasil, dan Meksiko hingga Turki, Arab Saudi, dan Singapura, mendapat surat yang ditulis untuk hukum masing-masing (surat UK GDPR berbahasa Inggris), dan penduduk Colorado dapat memilih surat Colorado Privacy Act di bawah **Pengaturan**. [templates.md](templates.md) memuat daftarnya.

Broker mendaftarkan ulang orang dari waktu ke waktu, jadi ulangi setiap beberapa minggu. Agar Delistd melakukannya secara otomatis, buka **Pengaturan → Otomatisasi** dan pasang jadwalnya.

## Mengirim secara manual

Dengan opsi Lewati terpilih, Delistd tidak pernah mengirim apa pun. Di halaman **Broker**, setiap broker memiliki tautan **Email** yang menampilkan pesan siap kirim dengan tombol **Buka di aplikasi email**. Kirim dari aplikasi email biasa Anda, lalu tekan **Tandai terkirim** agar Delistd mencatatnya. Cara ini lebih lambat untuk 1.400+ broker, jadi banyak orang memakainya untuk segelintir broker penting dan membiarkan Delistd mengirim sisanya.

## Pemecahan masalah

**Halaman “Kata sandi aplikasi” menyebutkan tidak tersedia.** Google menyembunyikannya saat Verifikasi 2 Langkah nonaktif, untuk akun dengan Advanced Protection, dan untuk banyak akun kerja atau sekolah (Google Workspace) yang fiturnya dimatikan administrator. Solusi: aktifkan Verifikasi 2 Langkah, atau pakai alamat Gmail pribadi, atau gunakan opsi Lewati dan kirim secara manual.

**Email uji gagal dengan “authentication failed” atau “username and password not accepted”.** Kata sandi aplikasi salah ketik atau telah dicabut. Buat yang baru di Langkah 2 dan tempel lagi di **Pengaturan**. Gunakan kata sandi aplikasi, bukan kata sandi Google Anda.

**Pengiriman berhenti dengan pesan “says the sending limit was reached”.** Penyedia email Anda membatasi Anda untuk sementara (batas harian, atau terlalu banyak percobaan login berturut-turut). Pengaturannya sudah benar: jangan buat ulang kata sandi aplikasi. Batas biasanya direset dalam 24 jam, dan Delistd melanjutkan dari titik berhentinya pada proses berikutnya. Jika terus terjadi, turunkan `daily_send_limit` di bawah batas penyedia Anda.

**Email uji tidak pernah tiba.** Periksa spam. Lalu periksa folder **Terkirim** Gmail Anda: jika ada di sana, pengirimannya berhasil.

**macOS: “can't be opened because Apple cannot check it for malicious software”.** Berkas ini tidak ditandatangani. Klik kanan berkas, pilih **Buka**, lalu **Buka** lagi, atau jalankan perintah ini sekali di Terminal dari folder yang berisi berkas itu:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` tidak termuat.** Pastikan jendela hitam atau Terminal dari Langkah 4 masih terbuka. Jika program lain memakai port 8080, jalankan `delistd serve -p 3000` dan kunjungi `http://localhost:3000`.

**Saya menutup jendela dan Delistd berhenti.** Jalankan lagi seperti di Langkah 4. Pengaturan dan riwayat Anda tersimpan dan kembali muncul.

**Saya tidak ingin membiarkan jendela terbuka.** Gunakan **Pengaturan → Otomatisasi** agar komputer Anda menjalankan Delistd sesuai jadwal di latar belakang.

Masih buntu? [Buka issue](https://github.com/drumandbytes/delistd/issues/new) dan sebutkan langkah mana yang gagal dan apa yang ditampilkan layar. Jangan pernah menempelkan kata sandi aplikasi Anda ke issue.

## Selanjutnya

- Tab **Akun** mencantumkan tempat menghapus akun Anda di media sosial, belanja, kencan, dan layanan lain yang tidak menerima email penghapusan: [account-checklist.md](account-checklist.md)
- [security.md](security.md): tempat data dan kata sandi Anda disimpan, dan apa yang akan serta tidak akan dilakukan Delistd terhadapnya
- [broker-replies.md](broker-replies.md): apa yang harus dilakukan untuk setiap jenis balasan
- [multi-profile.md](multi-profile.md): mengirim untuk pasangan atau kerabat juga
- [commands.md](commands.md): referensi lengkap perintah dan pengaturan jika Anda ingin kendali lebih
