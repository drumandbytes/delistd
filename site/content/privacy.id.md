---
title: "Privasi"
description: "Apa yang dikumpulkan situs web ini (tanpa cookie, hanya jumlah kunjungan agregat), apa yang tidak dikumpulkan oleh alat Delistd di komputer Anda (tidak ada data tentang penggunaan Anda yang sampai ke kami), dan apa yang disimpan Drumandbytes OÜ saat Anda meminta bantuan penyiapan berbayar."
---

Ini terjemahan untuk memudahkan pembaca; yang mengikat adalah versi bahasa Inggris.

Tiga hal berbeda berada di bawah nama ini, dan jawabannya sangat berbeda: alat dan situs web ini, yang hampir tidak mengumpulkan apa pun, serta layanan penyiapan berbayar opsional, yang memang menyimpan sebagian data Anda.

## Alatnya

Delistd berjalan di komputer Anda sendiri. Profil Anda, broker yang telah Anda hubungi, dan setiap balasan yang Anda terima tetap berada di basis data lokal di komputer itu. Permintaan penghapusan langsung dikirim dari akun email Anda ke broker.

Tidak ada yang dikirim kepada kami. Tidak ada akun, sinkronisasi, telemetri, maupun server milik kami di jalurnya. Kami tidak dapat memberi tahu Anda berapa banyak orang yang memakai Delistd, atau broker mana yang telah mereka hubungi, karena kami tidak pernah menerima data semacam itu.

Hal ini mengikuti dari cara alat ini dibuat, dan Anda dapat memeriksanya di kode sumbernya.

### Apa yang keluar dari komputer Anda

Inilah satu-satunya koneksi yang dibuat Delistd. Masing-masing terlihat di kode sumber.

| Ke | Apa yang diterima | Kapan |
| --- | --- | --- |
| Penyedia email Anda | Email penghapusan yang Anda kirim (SMTP), dan login untuk membaca balasan (IMAP). Jika Anda mengaktifkan salinan (nonaktif secara default), setiap email juga dikirim ke alamat Anda sendiri | Saat Anda mengirim atau memeriksa balasan |
| Para broker data | Permintaan itu sendiri: nama Anda dan data yang Anda masukkan, lewat email dari kotak surat Anda sendiri. Formulir opt-out dan tautan konfirmasi terbuka di situs broker | Saat Anda mengirim, mengisi formulir, atau mengonfirmasi tautan |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Unduhan daftar broker publik. Tidak ada data Anda; permintaan hanya menyebut `delistd-update-brokers` | Hanya saat Anda menjalankan `delistd update` atau menekan tombol di Pengaturan. Jika Anda mengaktifkan pemberitahuan daftar baru (nonaktif secara bawaan), Delistd juga bertanya sekali sehari. Asisten AI yang terhubung ke Delistd juga dapat bertanya. |
| Microsoft | Login, untuk akun Outlook.com, Hotmail, dan Live | Saat login dan saat token diperbarui |
| Asisten AI Anda | Apa yang dikembalikan alat, jika Anda menjalankan `delistd mcp` dan menyetujui sebuah batch | Hanya selama `delistd mcp` berjalan |

Tidak ada yang lain yang dihubungi. Delistd tidak memeriksa versi baru, tidak memuat font atau skrip dari situs lain, dan tidak mengirim laporan crash. [Model keamanan dan privasi](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) mencantumkan di mana masing-masing hal ini ditegakkan dalam kode.

### Masuk ke Outlook.com

Microsoft hanya menerima OAuth untuk akun Outlook.com, Hotmail, dan Live. Jika Anda memakai login tersebut, Anda menyetujui Delistd di halaman Microsoft sendiri dan komputer Anda berkomunikasi langsung dengan Microsoft. Login tersebut (sebuah refresh token) disimpan di komputer Anda, dienkripsi seperti kata sandi, dan hanya dipakai untuk mengirim permintaan Anda serta membaca balasan. Drumandbytes mendaftarkan aplikasi “Delistd” pada Microsoft tetapi tidak menerima token, email, maupun daftar siapa yang masuk. Microsoft, sebagai penyedia akun Anda, memproses login tersebut berdasarkan ketentuan privasinya sendiri. Halaman persetujuan Microsoft menampilkan aplikasi ini berasal dari penerbit yang terverifikasi (Drumandbytes OÜ). Cabut Delistd kapan saja di izin aplikasi akun Microsoft Anda.

## Situs web ini

Situs ini berupa halaman statis yang disajikan oleh Cloudflare Pages. Cloudflare berada di depannya dan menyimpan dua jenis jumlah agregat:

- Tampilan halaman (Cloudflare Web Analytics): halaman mana yang dikunjungi, kira-kira berapa kali, dan perujuk.
- Rujukan: situs atau tautan mana yang mengirim kunjungan: nama situs perujuk (atau tag singkat yang kami tambahkan pada tautan kami sendiri) dan jalur halaman, tanpa query string. Disimpan selama tiga bulan.

Keduanya tidak memasang cookie, tidak memakai pengenal lintas situs, dan tidak menyimpan alamat IP Anda. Kami tidak punya cara untuk mengenali Anda secara individual di dalamnya, itulah juga sebabnya tidak ada spanduk cookie yang perlu Anda klik.

Satu pemroses terlibat dalam menyajikan halaman ini kepada Anda:

| Siapa | Apa yang mereka lihat | Mengapa |
| --- | --- | --- |
| Cloudflare | Alamat IP dan header permintaan Anda, seperti server web mana pun | Menyajikan situs, jumlah pengunjung agregat |

## Penyiapan dan dukungan berbayar

Alat dan situs web ini tidak pernah melihat kredensial atau balasan broker Anda. Jika Anda meminta penawaran dari [Drumandbytes OÜ](/id/support/), atau membayar bantuan penyiapan, itu adalah hubungan terpisah, dan Drumandbytes OÜ (Estonia, rincian di bawah) adalah pengendali atas apa yang terlibat di dalamnya.

Apa yang kami kumpulkan dari Anda: nama dan alamat email Anda, apa yang Anda sampaikan kepada kami tentang penyiapan Anda (sistem operasi, negara, penyedia email), waktu yang Anda pilih, dan data penagihan pada faktur. Anda perlu memberikan ini agar kami dapat menawarkan harga dan mengerjakannya.

| Apa | Mengapa | Berapa lama |
| --- | --- | --- |
| Nama, alamat email, dan apa yang Anda tulis kepada kami | Untuk menjawab Anda, memberi penawaran, dan mengerjakan pekerjaannya | Selama pertanyaan atau pekerjaan masih terbuka; jika Anda tidak menjadi pelanggan, lalu dihapus |
| Korespondensi dengan pelanggan | Untuk mendukung Anda dan menangani klaim apa pun | Hingga tiga tahun setelah pekerjaan, lalu dihapus |
| Data penagihan pada faktur | Untuk menagih Anda dan memenuhi kewajiban akuntansi kami | Tujuh tahun, sebagaimana diwajibkan Estonian Accounting Act |

Sesi penyiapan langsung tidak direkam. Selama sesi kami dapat melihat layar Anda, yang mungkin menampilkan profil atau balasan broker Anda, tetapi kami tidak menyimpan apa pun darinya. Anda mengetik kata sandi kotak surat di komputer Anda sendiri; kami tidak pernah menerimanya, mencatatnya, atau menyimpan akses apa pun ke komputer Anda sesudahnya.

Siapa lagi yang menangani data: Kami memakai beberapa penyedia untuk menjalankan ini, dan mereka bertindak atas instruksi kami:

| Siapa | Apa yang mereka tangani | Mengapa |
| --- | --- | --- |
| Stripe | Data pembayaran Anda dan faktur | Menerima pembayaran, tanda terima, dan pajak apa pun |
| Penyedia email kami | Pesan Anda kepada dan dari kami | Menjawab Anda |

Sebagian penyedia ini mungkin memproses data di luar EEA. Jika demikian, mereka mengandalkan pengamanan yang diakui hukum, seperti keputusan kecukupan (*adequacy decision*) atau klausul kontrak standar. Kami tidak menjual data Anda atau memakainya untuk pemasaran, dan kami tidak membuat keputusan otomatis tentang Anda.

[Ketentuan penyiapan berbayar](/support/terms/) mencakup sisanya.

## Dasar hukum

Analitik agregat tanpa cookie pada situs publik: kepentingan yang sah, Pasal 6(1) GDPR(f). Mengetahui kira-kira berapa banyak orang yang menemukan proyek ini adalah hal yang proporsional, dan tidak dapat mengidentifikasi siapa pun.

Penyiapan dan dukungan berbayar: mengambil langkah yang Anda minta sebelum kontrak dan melaksanakannya (Pasal 6(1)(b)), serta menyimpan faktur karena hukum mewajibkannya (Pasal 6(1)(c)).

## Hak Anda

Kami tidak menyimpan data pribadi tentang Anda dari situs web ini; tidak ada yang disimpan selain jumlah agregat dan apa pun yang disimpan para pemroses di atas dalam log mereka sendiri. Jadi tidak ada data milik Anda yang dapat kami ekspor atau hapus.

Jika Anda pernah menulis kepada kami atau menjadi pelanggan, Anda dapat menanyakan apa yang kami simpan, meminta agar diperbaiki atau dihapus, meminta kami membatasi cara kami memakainya, menerimanya dalam format yang dapat digunakan, atau berkeberatan atas pemakaiannya oleh kami. Penghapusan tidak mencakup faktur yang wajib kami simpan menurut hukum. Jika kami mengandalkan persetujuan Anda, Anda dapat menariknya kapan saja. Tulis ke <privacy@drumandbytes.com> dan kami menjawab dalam satu bulan.

Jika Anda memakai alatnya, datanya ada di komputer Anda, di bawah kendali Anda. Hapus basis datanya dan data itu hilang.

## Siapa yang bertanggung jawab

Delistd dijalankan oleh Drumandbytes OÜ (kode registri 17599202), Uus-Sadama tn 21-207, 10120 Tallinn, Estonia. Tulis ke <privacy@drumandbytes.com> tentang apa pun di halaman ini, termasuk hak-hak di atas.

Anda juga dapat menyampaikan apa pun secara terbuka sebagai [issue GitHub](https://github.com/drumandbytes/delistd/issues/new).

Jika Anda menilai kami keliru, Anda dapat mengadu ke Estonian Data Protection Inspectorate (Andmekaitse Inspektsioon, <https://www.aki.ee>) atau, jika Anda berada di tempat lain di UE atau EEA, ke otoritas perlindungan data nasional Anda; lihat [Otoritas privasi](/id/authorities/).
