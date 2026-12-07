---
title: "Tanya jawab"
description: "Jawaban lugas tentang Delistd: apa yang dilakukannya, apa yang dibutuhkannya dari Anda, ke mana data Anda pergi, apa yang bisa diharapkan dari broker, dan apa yang perlu disiapkan untuk sesi penyiapan berbayar."
---

## Dasar-dasarnya

### Apa yang dilakukan Delistd?

Delistd mengirim permintaan penghapusan data ke data broker dalam daftarnya, dari akun email Anda sendiri, dengan redaksi yang disesuaikan dengan tempat tinggal Anda (GDPR Pasal 17 untuk UE, Inggris, dan EEA; CCPA untuk California). Delistd membaca balasan, memilahnya, dan memberi tahu mana yang memerlukan sesuatu dari Anda. Delistd juga menyimpan catatan tentang apa yang dikirim dan kapan.

### Apakah benar-benar gratis?

Ya. Alatnya, daftar broker, dan dokumentasinya berlisensi MIT. [Bantuan penyiapan berbayar](/id/support/) tersedia bagi orang yang tidak ingin melakukannya sendiri, dan tidak ada fitur dalam alat ini yang disimpan khusus untuk pelanggan.

### Ke mana data saya pergi?

Data Anda tetap berada di komputer Anda. Permintaan dikirim dari akun email Anda ke para broker, dan itulah tujuan alat ini. Tidak ada yang dikirim ke proyek Delistd: tanpa akun, tanpa sinkronisasi, tanpa telemetri. [Halaman privasi](/id/privacy/) memuat rinciannya.

### Apakah saya harus paham teknis?

Tidak. [Panduan langkah demi langkah](/docs/) ditulis untuk orang yang belum pernah memakai baris perintah, dan memakan waktu sekitar 15 menit. Jika Anda lebih suka ditemani seseorang, lihat [penyiapan berbayar](/id/support/).

## Yang dibutuhkan

### Apa yang saya butuhkan?

Komputer yang menjalankan macOS, Windows, atau Linux (ini bukan aplikasi ponsel), sebuah alamat email untuk mengirim, serta nama Anda dan, idealnya, alamat pos Anda, karena broker mencocokkan permintaan dengan data mereka memakai informasi tersebut.

### Mengapa kata sandi aplikasi dan bukan kata sandi biasa saya?

Kata sandi aplikasi adalah kata sandi terpisah sepanjang 16 karakter yang dibuat penyedia email Anda untuk satu aplikasi. Kata sandi ini hanya dapat mengirim dan membaca email, dan Anda dapat menghapusnya kapan saja. Kata sandi asli Anda tidak pernah diberikan kepada Delistd. Gmail, iCloud, dan Fastmail bekerja dengan cara ini; Outlook.com, Hotmail, dan Live memakai login Microsoft; Proton Mail memerlukan aplikasi Bridge-nya.

### Haruskah saya memakai alamat email utama?

Boleh, tetapi alamat khusus untuk permintaan penghapusan menjaga balasan dan spam baru tetap jauh dari kotak masuk utama Anda. Kami menyarankan membuat satu, dan kami membuatnya bersama Anda dalam sesi penyiapan jika Anda mau.

### Saya tidak ingin memberi alat apa pun akses ke email saya.

Kalau begitu, gunakan opsi “kirim sendiri”. Delistd menyiapkan setiap email dan Anda mengirimnya dari aplikasi email Anda sendiri, lalu menandainya sebagai terkirim. Cara ini lebih lambat, itulah sebabnya banyak orang mengirim beberapa secara manual dan membiarkan Delistd mengirim sisanya.

## Apa yang bisa diharapkan

### Apakah broker akan menghapus semuanya?

Tidak semuanya, dan tidak ada yang bisa menjanjikan bahwa mereka akan melakukannya. Sebagian bertindak cepat, sebagian meminta formulir atau dokumen identitas, sebagian tidak pernah membalas. Delistd mencatat jawaban masing-masing dan mengirim ulang sesuai jadwal, karena broker mendaftarkan ulang orang-orang. Jika broker mengabaikan tenggat, laporan ekspor menjadi bukti Anda untuk pengaduan ke otoritas perlindungan data Anda. Lihat [ketika broker mengabaikan Anda](/id/guides/when-a-broker-ignores-you/).

### Berapa lama prosesnya?

Berdasarkan GDPR, broker wajib menjawab dalam satu bulan, yang dapat diperpanjang pada kasus yang kompleks. Undang-undang California memberi waktu 45 hari. Balasan datang selama berminggu-minggu, jadi pengiriman pertama adalah awal, bukan akhir.

### Apakah Delistd menemukan di mana data saya berada?

Tidak. Delistd mengirim permintaan ke broker dalam daftarnya. Delistd tidak menelusuri web untuk mencari data Anda dan tidak dapat memverifikasi bahwa suatu broker benar-benar menghapus sesuatu, hanya mencatat apa yang mereka katakan.

## Sesi penyiapan berbayar

### Apa yang harus saya siapkan untuk sebuah sesi?

- Komputer yang dapat Anda pasangi perangkat lunak (macOS, Linux, atau Windows).
- Akun email yang rela Anda khususkan untuk permintaan penghapusan, atau kita buat bersama.
- Ponsel Anda, jika penyedia email Anda mengirim kode saat Anda masuk.
- Nama Anda dan alamat pos yang ingin Anda gunakan untuk broker.

Anda tidak memerlukan dokumen identitas maupun pengetahuan teknis.

### Apa yang Anda lihat dan simpan?

Selama sesi kami dapat melihat layar Anda. Tidak ada yang direkam. Anda mengetik kata sandi kotak surat Anda sendiri di komputer Anda sendiri, dan kami tidak pernah menerimanya maupun menyimpan akses apa pun sesudahnya.

### Bagaimana cara memesan, membayar, dan mengubah pesanan?

Anda menerima penawaran dengan harga akhir, lalu kita menyepakati jadwal lewat email dan Anda membayar dengan kartu. Jadwal ditawarkan setidaknya 24 jam sebelumnya. Yang lebih cepat dari itu hanya berdasarkan kesepakatan, dengan tambahan €10. Anda dapat memindahkan sesi tanpa biaya dengan pemberitahuan 24 jam. Redaksi lengkapnya ada di [ketentuan](/support/terms/).

### Apakah Anda menawarkan versi hosting?

Tidak, dan itu disengaja. Salinan yang di-hosting berarti menyimpan kredensial kotak surat dan data pribadi Anda. Menjalankannya di komputer Anda sendiri membuat keduanya tetap bersama Anda.

Ada yang kurang di halaman ini, atau ingin berbagi sedikit tentang pengalaman Anda dengan Delistd? Gunakan [formulir umpan balik di GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml), atau tulis saja ke [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}) jika Anda tidak memakai GitHub. Jika Delistd bermanfaat, bintang di [GitHub](https://github.com/drumandbytes/delistd) atau membagikannya membantu menjangkau lebih banyak orang.
