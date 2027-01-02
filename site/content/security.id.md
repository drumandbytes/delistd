---
title: "Model keamanan dan privasi"
description: "Apa yang disimpan Delistd, apa yang keluar dari komputer Anda, bagaimana kata sandi email dilindungi, dan pemeriksaan yang berlaku untuk balasan broker, tautan, dan pembaruan daftar."
---

Ini terjemahan untuk memudahkan pembaca; yang mengikat adalah versi bahasa Inggris.

Delistd berjalan di komputer Anda sendiri. Halaman ini menjelaskan apa yang disimpannya, apa yang dikirimkannya, dan bagaimana ia memperlakukan masukan yang tidak dapat dipercaya. Pemeriksaan yang dijelaskan ada di dalam kode.

## Apa yang keluar dari komputer Anda

- Email permintaan penghapusan dikirim dari akun email Anda ke para broker. Delistd membaca balasan dengan login ke kotak surat Anda sendiri. Jika Anda mengaktifkan salinan (nonaktif secara default), setiap email juga dikirim ke alamat Anda sendiri.
- Formulir opt-out dan tautan konfirmasi terbuka di situs web broker itu sendiri.
- GitHub menerima permintaan untuk daftar broker publik saat Anda meminta pembaruan. Tidak ada data Anda yang dikirim. Jika Anda mengaktifkan pemberitahuan daftar baru (nonaktif secara bawaan), Delistd juga bertanya sekali sehari. Asisten AI yang terhubung ke Delistd juga dapat bertanya.
- Akun Outlook.com masuk langsung ke Microsoft.
- Tidak ada yang dikirim ke proyek Delistd. Tidak ada akun, sinkronisasi, atau telemetri.

## Apa yang disimpan

Profil, pengaturan, dan riwayat Anda adalah berkas di bawah `~/.delistd`. Berkas konfigurasi hanya dapat dibaca oleh Anda. Kata sandi email dienkripsi dengan kunci yang terikat pada mesin dan pengguna Anda, sehingga berkas yang disalin tidak berfungsi di tempat lain. Anda dapat menambahkan frasa sandi; setelah itu kata sandi tidak dapat didekripsi tanpanya, dan tidak ada pemulihan jika Anda melupakannya. Tanda Anda pada daftar periksa penghapusan akun disimpan di basis data riwayat dan tidak pernah di berkas konfigurasi.

## Antarmuka web

Antarmuka ini hanya mendengarkan di localhost dan tidak memiliki login. Ia menolak permintaan untuk nama host lain dan permintaan yang dimulai oleh situs web lain. Jika Anda menjalankannya dalam kontainer, publikasikan port hanya ke `127.0.0.1`.

## Balasan tidak dipercaya

- Balasan yang berbunyi "selesai" atau "kami tidak menyimpan data tentang Anda" hanya mengubah status permintaan jika server email penerima menjamin pengirimnya (hasil DMARC atau DKIM lolos) atau balasan mengutip pesan yang Anda kirim. Jika tidak, balasan itu disimpan agar Anda dapat membacanya dan ditandai untuk ditinjau.
- Pemberitahuan email terpental tanpa bukti semacam itu tidak pernah digunakan untuk menghapus alamat broker secara otomatis.
- Dengan beberapa profil pada satu kotak surat, balasan dicatat di bawah profil yang pesannya dikutip.
- Tautan konfirmasi hanya dibuka jika menggunakan `https`, mengarah ke domain broker pengirim, dan tetap berada di sana pada setiap pengalihan. Formulir hanya diisi di halaman `https` milik broker itu sendiri.

## Daftar broker

Pembaruan ditandatangani. Delistd menolak daftar yang tidak ditandatangani dengan kuncinya, dan pemeriksaan ini tidak dapat dimatikan. Daftar menentukan ke mana data Anda dikirim lewat email. Pembaruan divalidasi sebelum menggantikan apa pun, dan Delistd menolak pembaruan yang lebih dari 20% broker yang ada mengubah alamat email, tautan opt-out, atau situs webnya (atau ditambahkan atau dihapus), kecuali Anda memberikan `--force`. Setelah Anda meningkatkan Delistd, daftar yang tertanam di versi baru diutamakan atas unduhan yang lebih lama sampai Anda memperbarui lagi.

## Batas pengiriman

Batas harian (default 450) dihitung untuk seluruh kotak surat: profil yang mengirim dari akun yang sama berbagi batas itu, begitu pula email penghapusan akun. Delistd berhenti setelah tiga kegagalan autentikasi berturut-turut.

Detail lengkap ada di [dokumentasi keamanan](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). Untuk melaporkan masalah, buka [issue GitHub](https://github.com/drumandbytes/delistd/issues) atau tulis ke {{< param supportEmail >}}.

## Melaporkan kerentanan

Jangan membuka issue publik untuk kerentanan keamanan. Gunakan [pelaporan kerentanan privat](https://github.com/drumandbytes/delistd/security/advisories/new) di GitHub atau tulis ke contact@drumandbytes.com. Anda mendapat konfirmasi penerimaan dalam 5 hari kerja dan penilaian awal dalam 10 hari kerja. Perbaikan dicantumkan dalam catatan rilis. Kebijakan lengkap ada di [kebijakan keamanan Drumandbytes](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Jangan pernah menyertakan kata sandi atau token.
