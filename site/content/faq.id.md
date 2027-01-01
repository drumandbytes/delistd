---
title: "Tanya jawab"
description: "Jawaban lugas tentang Delistd: apa yang dilakukannya, apa yang dibutuhkannya dari Anda, ke mana data Anda pergi, apa yang bisa diharapkan dari broker, dan apa yang perlu disiapkan untuk sesi penyiapan berbayar."
---

## Dasar-dasarnya

### Apa yang dilakukan Delistd?

Delistd mengirim permintaan penghapusan data ke broker data dalam daftarnya, dari akun email Anda sendiri, dengan redaksi yang disesuaikan dengan tempat tinggal Anda (Pasal 17 GDPR untuk UE, Inggris, dan EEA; CCPA untuk California). Delistd membaca balasan, memilahnya, dan memberi tahu mana yang memerlukan sesuatu dari Anda. Delistd juga menyimpan catatan tentang apa yang dikirim dan kapan.

### Apakah benar-benar gratis?

Ya. Alatnya, daftar broker, dan dokumentasinya berlisensi MIT. [Bantuan penyiapan berbayar](/id/support/) tersedia bagi orang yang tidak ingin melakukannya sendiri, dan tidak ada fitur dalam alat ini yang disimpan khusus untuk pelanggan.

### Ke mana data saya pergi?

Data Anda tetap berada di komputer Anda sampai Anda mengirimkannya ke broker. Permintaan dikirim dari akun email Anda ke para broker. Tidak ada yang dikirim ke proyek Delistd: tanpa akun, tanpa sinkronisasi, tanpa telemetri. [Halaman privasi](/id/privacy/) memuat rinciannya.

### Apakah saya harus paham teknis?

Tidak. [Panduan langkah demi langkah](/docs/) ditulis untuk orang yang belum pernah memakai baris perintah, dan memakan waktu sekitar 15 menit. Jika Anda lebih suka ditemani seseorang, lihat [penyiapan berbayar](/id/support/).

## Yang dibutuhkan

### Apa yang saya butuhkan?

Komputer yang menjalankan macOS, Windows, atau Linux (ini bukan aplikasi ponsel), sebuah alamat email untuk mengirim, serta nama Anda dan, idealnya, alamat pos Anda, karena broker mencocokkan permintaan dengan data mereka memakai informasi tersebut.

### Mengapa kata sandi aplikasi dan bukan kata sandi biasa saya?

Kata sandi aplikasi adalah kata sandi terpisah sepanjang 16 karakter yang dibuat penyedia email Anda untuk satu aplikasi. Kata sandi ini hanya dapat mengirim dan membaca email, dan Anda dapat menghapusnya kapan saja. Kata sandi asli Anda tidak pernah diberikan kepada Delistd. Gmail, iCloud, dan Fastmail bekerja dengan cara ini; Outlook.com, Hotmail, dan Live memakai login Microsoft; Proton Mail memerlukan aplikasi Bridge-nya.

### Haruskah saya memakai alamat email utama?

Boleh, tetapi alamat khusus untuk permintaan penghapusan menjaga balasan dan spam baru tetap jauh dari kotak masuk utama Anda. Kami menyarankan alamat khusus, dan kami membuatnya bersama Anda dalam sesi penyiapan jika Anda mau.

### Saya tidak ingin memberi alat apa pun akses ke email saya.

Kalau begitu, gunakan opsi “kirim sendiri”. Delistd menyiapkan setiap email dan Anda mengirimnya dari aplikasi email Anda sendiri, lalu menandainya sebagai terkirim. Cara ini lebih lambat, itulah sebabnya banyak orang mengirim beberapa secara manual dan membiarkan Delistd mengirim sisanya.

## Apa yang bisa diharapkan

### Apakah broker akan menghapus semuanya?

Tidak semuanya, dan tidak ada yang bisa menjanjikan bahwa mereka akan melakukannya. Sebagian bertindak cepat, sebagian meminta formulir atau dokumen identitas, sebagian tidak pernah membalas. Delistd mencatat jawaban masing-masing dan mengirim ulang sesuai jadwal, karena broker mendaftarkan ulang orang-orang. Jika broker mengabaikan tenggat, laporan ekspor menjadi bukti Anda untuk pengaduan ke otoritas perlindungan data Anda. Lihat [ketika broker mengabaikan Anda](/id/guides/when-a-broker-ignores-you/).

### Berapa lama prosesnya?

Berdasarkan GDPR, broker wajib menjawab dalam satu bulan, yang dapat diperpanjang pada kasus yang kompleks. Undang-undang California memberi waktu 45 hari. Balasan datang selama berminggu-minggu, jadi perkirakan Anda perlu mengirim ulang.

### Apakah Delistd menemukan di mana data saya berada?

Tidak. Delistd mengirim permintaan ke broker dalam daftarnya yang sesuai dengan negara dan pengaturan Anda. Ia tidak mencari data Anda di web dan tidak tahu broker mana yang menyimpannya, sehingga banyak yang akan menjawab tidak memiliki apa pun, dan masing-masing sudah melihat data dalam surat Anda. Sebelum pengiriman pertama, ia menunjukkan berapa perusahaan itu dan memungkinkan Anda mempersempitnya. Ia tidak dapat memastikan bahwa broker benar-benar menghapus sesuatu, hanya mencatat jawabannya.

## Daftar dan surat

### Berapa banyak broker dalam daftar?

Lebih dari 1.400. Dengan seluruh daftar dipilih, Delistd mengirim email ke lebih dari 750 di antaranya dan menautkan formulir opt-out untuk lebih dari 200 lainnya, yang Anda isi sendiri. Sebagian besar sisanya hanya menangani negara lain, atau mengenali orang hanya lewat cookie atau ID perangkat, sehingga permintaan berdasarkan nama tidak menemukan apa pun. Daftar yang lebih kecil dan diperiksa secara manual berisi lebih dari 300 broker, tersedia lewat `send --list verified`. [Direktori broker](/id/brokers/) menampilkan semuanya.

### Surat mana yang dikirim?

Surat untuk negara Anda: surat GDPR untuk UE, EEA, dan Inggris, dengan templat pilihan Anda untuk negara lain. California dan Colorado memiliki surat sendiri (CCPA dan Colorado Privacy Act), sedangkan setiap dari 20 negara yang memiliki undang-undang perlindungan data lokal, dari Brasil, Meksiko, dan Argentina hingga Jepang, Turki, Arab Saudi, dan Singapura, mendapat surat untuk undang-undangnya sendiri. Lihat [surat dan otoritas](/templates/).

### Bahasa apa saja yang didukung?

Antarmukanya tersedia dalam 35 bahasa. Surat GDPR dikirim dalam bahasa broker bila terjemahannya tersedia (24 bahasa termasuk bahasa Inggris), dan surat pengaduan ditulis dalam 24 bahasa. Lihat [bahasa](/languages/).

### Kepada siapa saya mengadu jika broker mengabaikan saya?

Otoritas perlindungan data Anda. Delistd mencantumkan 61 otoritas di seluruh dunia, dan `delistd export` serta `delistd complaint` memakai otoritas untuk negara Anda. Lihat [ketika broker mengabaikan Anda](/id/guides/when-a-broker-ignores-you/).

### Bisakah saya memercayai balasan yang menyatakan data saya sudah dihapus?

Hanya sejauh pengirimnya dapat diperiksa. Balasan yang mengklaim berhasil atau "tidak menyimpan data" hanya dipercaya untuk mengubah status Anda jika server email penerima menjamin pengirimnya atau balasan itu mengutip pesan Anda. Jika tidak, Delistd menyimpannya, menandainya agar Anda baca, dan tidak mengubah statusnya. Delistd juga tidak dapat memastikan bahwa suatu broker benar-benar menghapus sesuatu.

### Apakah ada batas jumlah email yang dikirim?

Ya. Secara bawaan 450 per 24 jam bergulir, dihitung untuk seluruh kotak surat, sehingga dua profil yang mengirim dari satu akun berbagi batas itu. Broker yang masih dalam masa tunggu dilewati (31 hari jika belum membalas, 180 hari jika mengonfirmasi penghapusan atau tidak menyimpan data), dan menjalankan ulang `delistd send` melanjutkan dari tempat terakhir berhenti.

### Mengapa pembaruan daftar ditolak?

Pembaruan daftar broker yang lebih dari 20% entrinya berubah alamat email, tautan opt-out, atau situs webnya, atau ditambahkan atau dihapus, akan ditolak, karena daftar itulah yang menentukan ke mana data pribadi Anda dikirim lewat email. Jika Anda memang mengharapkannya (pembaruan besar yang sah juga terhitung), jalankan `delistd update --force`; tombol di antarmuka web tidak pernah memaksakan pembaruan.

## Akun yang Anda hapus sendiri

### Apakah Delistd menghapus akun Facebook, Amazon, atau Spotify saya?

Tidak. Layanan-layanan itu tidak menerima email penghapusan. [Daftar periksa akun](/accounts/) memuat 1.589 layanan beserta halaman tempat Anda menghapus akun atau meminta data Anda dihapus, menurut kategori dan negara. Anda membuka setiap tautan sendiri.

### Bisakah Delistd mengirim email ke suatu layanan untuk saya?

Untuk sepuluh layanan yang halamannya sendiri menyuruh mengirim permintaan lewat email, bisa, tetapi hanya jika Anda mengaktifkannya (Pengaturan, Daftar periksa akun), hanya untuk akun yang Anda tandai sebagai milik Anda, dan hanya setelah Anda membaca dan mengirim drafnya. Alamatnya diambil dari daftar periksa dan tidak dapat diubah, satu layanan paling banyak mendapat satu email per 25 hari, dan otomatisasi tidak pernah mengirimnya. Balasan dicocokkan dengan akunnya dan ditampilkan di sana.

### Apa yang terjadi pada balasan-balasan itu di kotak masuk saya?

Anda yang memilih: menyimpannya di folder Delistd (bawaan), menandainya sudah dibaca, memberinya label di Gmail dan membiarkannya di kotak masuk, atau membiarkannya saja.

## Keamanan

### Apakah antarmuka web aman dibiarkan berjalan?

Antarmuka ini hanya mendengarkan di localhost dan tidak memiliki login, jadi biarkan tetap begitu. Kata sandi email dienkripsi dengan kunci yang terikat pada komputer Anda dan dapat dikunci dengan frasa sandi. [Halaman keamanan](/id/security/) menjelaskan apa yang disimpan dan fungsi tiap pemeriksaan.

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

Tidak. Salinan yang di-hosting berarti menyimpan kredensial kotak surat dan data pribadi Anda, sehingga Delistd berjalan di komputer Anda sendiri.

Ada yang kurang di halaman ini, atau ingin berbagi sedikit tentang pengalaman Anda dengan Delistd? Gunakan [formulir umpan balik di GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml), atau tulis saja ke [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}) jika Anda tidak memakai GitHub.
