---
title: "Peta jalan"
description: "Apa yang dikerjakan Delistd berikutnya, apa yang dipertimbangkan, dan apa yang sudah dirilis. Tema tanpa tanggal."
---

Ini daftar niat tanpa tanggal, dan tidak ada satu pun yang merupakan janji. Ini mencakup apa yang berniat dikerjakan proyek dan apa yang tidak, kira-kira untuk setahun ke depan. Yang sudah dirilis ada di [catatan perubahan](/changelog/). Ide dan suara Anda kami sambut di [Discussions](https://github.com/drumandbytes/delistd/discussions).

## Berikutnya: versi 4.0

Rilis mayor, karena kedua butir di bawah menjadi bagian dari [kontrak stabilitas](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md).

**Daftar broker sebagai rilis data.** Saat ini daftar berupa berkas YAML yang diambil dari cabang utama. Rencananya:

- Daftar broker, daftar periksa penghapusan akun, dan daftar otoritas perlindungan data diterbitkan sebagai rilis bertanggal, berversi, dan bertanda tangan. YAML tetap menjadi sumber yang diedit kontributor; CI mengompilasinya menjadi paket ringkas.
- Pembaruan menjadi “ambil rilis baru”, disertai catatan apa yang berubah, dan tidak lagi memerlukan versi aplikasi baru.
- Pemberitahuan opsional bahwa ada daftar baru. Nonaktif secara bawaan dan hanya bertanya sekali. Jika diaktifkan, aplikasi mengambil satu berkas kecil paling sering sekali sehari, dan [halaman privasi](/id/privacy/) akan menyebutkannya. Tanpa itu, tidak ada yang dihubungi kecuali Anda menekan tombol pembaruan.

**Server MCP tidak lagi eksperimental.** `delistd mcp` menjadi stabil setelah dikunci oleh pengujian dan bertahan melalui satu rilis: uji permukaan dan uji portabilitas skema mengunci nama alat, argumen, dan skema, dan satu job CI memeriksanya dengan klien kedua. Sampai saat itu, ia berada di luar kontrak.

## Tidak direncanakan

- **Versi yang di-host.** Tidak ada akun, sinkronisasi, atau telemetri, dan proyek tidak pernah menerima data Anda. Layanan yang menyimpan data Anda akan melanggar hal itu, jadi Delistd tetap sesuatu yang Anda jalankan sendiri.
- **Apa pun yang menghubungi proyek dengan sendirinya.** Satu-satunya pemeriksaan keluar yang opsional di peta jalan ini adalah pemberitahuan daftar broker di atas, dan itu nonaktif secara bawaan.

## Sedang dipertimbangkan

- **Sistem desain.** Kumpulan komponen dan token yang terdokumentasi, halaman panduan gaya yang menampilkan setiap komponen di setiap kondisi, dan pemeriksaan aksesibilitas di CI. Antarmuka sudah punya bagian-bagiannya; ini akan menuliskannya dan menjaganya tetap konsisten.
- **Preferensi antarmuka.** Lebih banyak pilihan tentang tampilan dan perilaku antarmuka. Pilihan apa saja masih terbuka; beri tahu kami di Discussions.
- **Mac App Store, iPhone, dan iPad.** Sedang dijajaki. Aplikasi Mac ber-sandbox di sekitar antarmuka web dapat membatasi otomatisasi browser dan eksekusi terjadwal. iPhone dan iPad lebih sulit: iOS tidak mengizinkan aplikasi berjalan di latar belakang seperti Delistd memantau kotak masuk Anda, jadi itu akan menjadi aplikasi yang berbeda, bukan porting. Untuk sekarang ini masih riset. Unduhan bertanda tangan dan ternotarisasi di luar Store didahulukan; Store itu sendiri tetap riset.

## Baru dirilis

- Surat untuk Inggris Raya dan Hong Kong, sehingga masing-masing dari 19 negara dengan undang-undang pelindungan data lokal mendapat surat untuk undang-undangnya sendiri (3.7).
- Surat tindak lanjut ketika broker belum membalas hingga batas waktu, termasuk versi KVKK Turki, dan opsi untuk mengirim hanya nama, email, dan negara Anda.
- Balasan dari domain lain, atau dari subdomain milik broker itu sendiri, dicocokkan dengan permintaan yang tepat. Balasan yang tidak cocok dengan apa pun dicantumkan dalam daftar, sehingga Anda dapat memasukkannya ke sebuah broker secara manual, di aplikasi dan lewat MCP.
- Lebih banyak broker Inggris Raya, tiga otoritas lagi (Indonesia, Taiwan, Hong Kong), dan peringatan pengaduan, seperti aturan pengajuan Turki dan Jepang, dalam bahasa Anda.
- Pemeriksaan tata letak di CI yang memuat situs dan aplikasi dalam semua 35 bahasa dan gagal jika teks terpotong atau meluap.
- Balasan yang meminta ID iklan seluler ditandai, dan Anda bisa membalas tanpa mengirimkannya ke pihak lain (3.5).
- Daftar periksa penghapusan akun, dengan tautan ke halaman penghapusan setiap layanan.
- [Demo interaktif](/try/id/) dengan data fiktif, dalam 35 bahasa.
