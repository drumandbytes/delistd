---
title: "Ketika broker mengabaikan Anda"
description: "Ketika broker data mengabaikan permintaan Anda: tenggat waktu, bukti yang perlu disimpan, dan cara mengadu ke otoritas pengawas, beserta apa yang bisa diharapkan."
---

Sebagian besar broker patuh begitu permintaan masuk: permintaan itu sendiri, beserta tanggung jawab hukum yang ditimbulkannya, sudah cukup ampuh. Sebagian lain tidak, dan inilah jalur eskalasinya.

## 1. Ketahui tenggatnya

- GDPR (UE/EEA): satu bulan sejak hari pengendali menerima permintaan.
  Dapat diperpanjang hingga dua bulan lagi hanya jika mereka memberi tahu
  Anda, disertai alasan, dalam bulan pertama.
- UK GDPR: sama, satu bulan, dapat diperpanjang dua bulan.
- CCPA (California): 45 hari, dapat diperpanjang satu kali hingga total 90
  hari dengan pemberitahuan.
- Undang-undang negara bagian AS lainnya: biasanya 45 hari (sebagian 30), sering
  dengan satu perpanjangan.

Pesan otomatis “email Anda sudah kami terima” bukanlah tanggapan. Tenggat
dianggap terlewati ketika periodenya habis tanpa jawaban yang substantif,
tanpa konfirmasi penghapusan, dan tanpa penolakan yang disertai alasan.

## 2. Simpan buktinya

Jalankan `delistd export`. Perintah ini menghasilkan satu dokumen per broker:
apa yang dikirim dan kapan, salinan permintaan, setiap balasan beserta
tanggalnya, tahap alur saat ini, dan daftar tegas pengendali yang **melewati
tenggat tanpa balasan substantif**. Tenggat dihitung sejak pengiriman pertama setelah balasan substantif terakhir dari broker; pengiriman ulang otomatis tidak mengulang hitungannya. `--format html` tercetak dengan rapi ke
PDF untuk dilampirkan pada pengaduan.

Pengaduan lebih kuat jika Anda dapat menunjukkan:

- permintaan asli (tanggal, penerima, teks lengkap);
- bukti bahwa permintaan itu sampai (bukan email terpental, atau ada balasan
  yang mengutipnya);
- tanda terima atau balasan parsial apa pun, beserta tanggalnya;
- tanggal tenggat terlewati;
- untuk penolakan: alasan yang mereka nyatakan, agar Anda dapat menjelaskan
  mengapa alasan itu tidak berlaku.

`delistd export` menghimpun semua ini kecuali tanda terima pengiriman mentah
dari penyedia email Anda; simpan juga yang itu.

## 3. Pilih otoritas pengawas yang tepat

Berdasarkan Pasal 77 GDPR, Anda dapat mengajukan pengaduan ke otoritas
perlindungan data di negara UE/EEA tempat Anda tinggal, tempat Anda bekerja,
atau tempat pelanggaran terjadi, sesuai pilihan Anda. [Halaman otoritas](/id/authorities/)
mencantumkan semuanya; `delistd export` juga menyebutkan otoritas untuk negara
Anda.

- Broker lintas negara: Anda tetap mengadu ke otoritas *setempat*. Untuk
  perusahaan yang beroperasi di beberapa negara UE, otoritas itu berkoordinasi
  dengan otoritas “utama” (*lead*) milik broker lewat mekanisme *one-stop-shop*;
  Anda tidak perlu mencari tahu otoritas yang mana atau mengadu ke luar negeri.
- Jerman: untuk pengaduan terhadap perusahaan swasta, tujukan ke otoritas
  pengawas negara bagian (Land) Anda sendiri, bukan BfDI di tingkat federal.
  Situs BfDI memuat tautan ke daftar 16 otoritas negara bagian.
- Inggris: adukan ke ICO di
  [ico.org.uk/make-a-complaint](https://ico.org.uk/make-a-complaint/).

## 4. Ajukan pengaduan

Setiap otoritas menerima pengaduan secara gratis, sebagian besar lewat
formulir daring. Sertakan:

- identitas dan detail kontak Anda;
- nama broker dan (jika diketahui) alamatnya;
- apa yang Anda minta dan kapan, serta bahwa Anda mengandalkan Pasal 17;
- apa yang mereka lakukan atau tidak lakukan, beserta tanggalnya;
- PDF `delistd export` dan catatan email Anda sebagai lampiran;
- apa yang Anda inginkan: perintah agar mereka menghapus data Anda dan
  mengonfirmasinya.

Anda tidak memerlukan pengacara, dan Anda tidak perlu telah mengalami kerugian
tertentu.

## 5. Apa yang bisa diharapkan

- Otoritas wajib memberi tahu Anda perkembangannya dalam tiga bulan, dan Anda
  dapat menggugatnya ke pengadilan (Pasal 78) jika ia diam saja atau menolak
  perkara tanpa alasan yang baik.
- Hasilnya beragam, mulai dari surat kepada broker (sering kali sudah cukup),
  perintah penghapusan yang mengikat, hingga denda.
- Sebagian besar otoritas lambat; perkara bisa memakan waktu satu hingga
  beberapa tahun. Namun pengaduan yang sedang berjalan itu sendiri merupakan
  tekanan bagi perusahaan, dan banyak broker menyelesaikan permintaan individu
  begitu otoritas menghubungi mereka.

## 6. Ganti rugi

Pasal 82 GDPR memberikan hak atas ganti rugi untuk kerugian materiil *maupun*
nonmateriil (termasuk tekanan batin) yang disebabkan oleh suatu pelanggaran.
Tuntutan diajukan melalui pengadilan perdata biasa di negara Anda, sering kali
lewat jalur gugatan sederhana. Jumlah yang dikabulkan untuk satu permintaan
penghapusan yang diabaikan tergolong kecil, tetapi opsinya ada.

## 7. noyb dan jalur kolektif

[noyb.eu](https://noyb.eu) menerbitkan templat pengaduan siap pakai, dan
terkadang menangani langsung kasus-kasus strategis. Beberapa negara juga
mengizinkan organisasi konsumen atau privasi mengajukan gugatan perwakilan
berdasarkan Pasal 80.

## 8. Amerika Serikat

- California: laporkan bisnis yang tidak menanggapi ke California Privacy
  Protection Agency (CPPA) atau Jaksa Agung negara bagian.
- Negara bagian lain: pengaduan ditujukan ke kantor Jaksa Agung negara bagian;
  umumnya tidak ada hak gugat pribadi atas kegagalan penghapusan.
- California DELETE Act: warga dapat mengirim satu permintaan penghapusan ke
  setiap broker data terdaftar melalui platform DROP milik negara bagian
  ([privacy.ca.gov/drop](https://privacy.ca.gov/drop/)). Broker wajib memproses
  permintaan sejak 1 Agustus 2026 dan memiliki waktu 90 hari untuk menghapus
  setelah pencocokan. Gunakan jalur ini lebih dulu, lalu kejar broker individual
  yang mengabaikan Anda.

---

*Semua ini bukan nasihat hukum. Anda bertanggung jawab atas apa pun yang Anda
sampaikan kepada otoritas mana pun.*
