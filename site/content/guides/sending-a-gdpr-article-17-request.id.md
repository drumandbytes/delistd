---
title: "Mengirim permintaan Pasal 17 GDPR"
description: "Mengirim permintaan penghapusan Pasal 17 GDPR: apa yang perlu ditulis, kepada siapa dikirim, bagaimana broker wajib menanggapi, dan pengecualian yang dapat mereka ajukan secara sah."
---

Jika Anda tinggal di UE atau EEA, **Pasal 17 GDPR** memberi Anda hak untuk
meminta perusahaan menghapus data pribadi tentang Anda yang mereka simpan. Data
broker adalah “pengendali” (*controller*) menurut GDPR dan hak ini berlaku
penuh bagi mereka; tidak penting bahwa Anda tidak pernah mendaftar pada mereka
atau perusahaannya berbasis di luar UE, selama mereka memproses data tentang
orang-orang di UE.

## Apa yang termasuk “data pribadi Anda”

Apa pun yang mengidentifikasi Anda atau dapat dikaitkan kembali kepada Anda:
nama, alamat (saat ini dan sebelumnya), nomor telepon, alamat email, tanggal
lahir, kerabat dan kenalan, catatan pekerjaan dan properti, serta profil atau
skor apa pun yang disusun broker dari data tersebut. Anda berhak agar
**semuanya** dihapus, bukan hanya kolom yang tampil di halaman pratinjau.

## Apa yang perlu dikirim

Email singkat sudah cukup. Email itu perlu:

1. **Mengidentifikasi Anda**: nama lengkap, email, dan (agar mereka dapat
   menemukan catatannya) alamat pos, beserta nama, email, atau alamat lama yang
   mungkin dipakai broker untuk mengindeks Anda.
2. **Menyatakan permintaan**: bahwa Anda menjalankan hak penghapusan berdasarkan
   **Pasal 17 GDPR** dan ingin seluruh data pribadi tentang Anda dihapus.
3. **Meminta konfirmasi tertulis** setelah penghapusan selesai.
4. Secara opsional, mengutip **Pasal 19**: broker juga wajib memberitahukan penghapusan itu
   kepada setiap pihak yang menerima data Anda dari mereka melalui penjualan atau
   pembagian (kecuali hal itu mustahil atau memerlukan upaya yang tidak
   proporsional), dan wajib menyebutkan para penerima itu jika Anda
   memintanya.

Anda tidak perlu memberikan alasan. “Data tidak lagi diperlukan untuk tujuan
pengumpulannya” dan “Saya keberatan atas pemrosesan tersebut” (Pasal 17(1)(a)
dan (c)) keduanya berlaku bagi broker secara default.

Templat `gdpr` Delistd mencakup semua ini. Untuk mengirimnya sendiri, jalankan
`delistd draft <broker-id>` (atau buka halaman **Email** di antarmuka web) dan
tempel hasilnya ke klien email Anda.

## Kepada siapa mengirimnya

Ke alamat privasi atau perlindungan data milik broker. [Direktori broker](/id/brokers/)
mencantumkan alamat yang dimiliki Delistd untuk masing-masing broker; jika
sebuah broker hanya menerima permintaan lewat formulir web atau portal khusus,
tautan itulah yang ditampilkan. Memakai formulir mereka tidak masalah; tenggat
hukumnya sama.

## Verifikasi identitas

Broker boleh meminta Anda mengonfirmasi identitas sebelum bertindak (Pasal
12(6)), tetapi permintaan itu harus **proporsional**. Mengonfirmasi alamat
email yang sudah mereka miliki, atau mencocokkan beberapa data dari berkas
Anda, itu wajar. Salinan lengkap paspor biasanya tidak; jika Anda tetap
mengirim dokumen identitas, samarkan foto, nomor dokumen, dan kolom lain yang
tidak diperlukan untuk mencocokkan catatan Anda. Hitungan satu bulan hanya
dihentikan sementara selama waktu yang benar-benar Anda butuhkan untuk
menjawab permintaan verifikasi yang proporsional.

## Apa yang terjadi selanjutnya

- Pengendali memiliki waktu **satu bulan** sejak menerima permintaan untuk
  menanggapi. Waktu ini dapat diperpanjang **hingga dua bulan lagi** untuk
  permintaan yang benar-benar kompleks atau banyak, tetapi hanya jika mereka
  memberi tahu Anda tentang perpanjangan *dan alasannya* dalam bulan pertama.
  Penghapusan biasa jarang cukup kompleks untuk membenarkan hal ini.
- Tanggapan berarti jawaban yang substantif, “selesai”, atau penolakan yang
  disertai alasan, bukan sekadar tanda terima otomatis.
- Jika mereka menolak, seluruhnya atau sebagian, mereka wajib memberi tahu
  Anda **mengapa**, pengecualian mana yang mereka andalkan, dan bahwa Anda
  dapat mengadu ke otoritas pengawas serta menempuh jalur pengadilan.
- Mereka tidak boleh memungut biaya kecuali permintaan itu “nyata-nyata tidak
  berdasar atau berlebihan”; satu permintaan penghapusan biasa tidak termasuk
  keduanya.

## Pengecualian yang dapat diajukan broker secara sah

Pasal 17(3) memungkinkan pengendali menyimpan data *tertentu* meskipun Anda
mengajukan permintaan, jika data itu masih diperlukan untuk:

- menjalankan hak atas kebebasan berekspresi dan memperoleh informasi;
- memenuhi kewajiban hukum, atau tugas yang dijalankan untuk kepentingan
  umum;
- pengarsipan untuk kepentingan umum, penelitian ilmiah atau sejarah, atau
  statistik;
- penetapan, pelaksanaan, atau pembelaan klaim hukum.

Bagi broker data, pengecualian ini hampir tidak pernah mencakup profil
pemasaran atau pencarian orang itu sendiri. Jika salah satunya diajukan,
mintalah mereka menyebutkan dengan tepat data mana yang dimaksud dan
menghapus sisanya.

## “Kami tidak menyimpan data apa pun tentang Anda”

Sebagian broker, terutama perusahaan adtech, mengindeks catatan mereka
berdasarkan cookie atau pengenal perangkat, bukan nama Anda, dan mungkin
menjawab bahwa mereka tidak dapat menemukan Anda. Mintalah mereka
mengonfirmasi secara tertulis bahwa tidak ada data yang terkait dengan nama,
email, atau alamat pos Anda, dan menghapus apa pun yang kelak cocok. Jawaban
tertulis “tidak ada data” itu sendiri merupakan bukti yang berguna.

## Hak-hak terkait

- **Pasal 15 (akses)**: tanyakan data apa yang mereka simpan dan kepada siapa
  data itu dibagikan, sebelum atau bersamaan dengan permintaan penghapusan.
- **Pasal 21 (keberatan)**: untuk pemrosesan pemasaran langsung, Anda dapat
  langsung berkeberatan, dan pengendali harus berhenti; tidak ada pengecualian.

## Jika mereka mengabaikan Anda

Lihat [Ketika broker mengabaikan Anda](/id/guides/when-a-broker-ignores-you/).
