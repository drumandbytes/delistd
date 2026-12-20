---
title: "Opt-out dari broker data periklanan"
description: "Deretan panjang broker adtech dan data-append yang membeli dan menjual ID perangkat serta detail kontak Anda, dan mengapa satu email yang ditulis dengan baik mencakup sebagian besar dari mereka."
---

Sebagian besar perusahaan di [direktori broker](/id/brokers/) bukan situs pencarian
orang; mereka adalah **broker periklanan dan data-append**: mereka membeli,
memperkaya, dan menjual kembali profil pemasaran (minat, niat membeli, perkiraan
lokasi, atribut rumah tangga) kepada pengiklan dan perusahaan data lain.

Mereka jarang memiliki halaman “hapus saya” yang mulus. Namun undang-undang yang
sama berlaku, dan email yang sama berhasil untuk hampir semuanya.

## Pendekatannya

Kirim setiap broker permintaan penghapusan GDPR (UE/EEA) atau permintaan
penghapusan CCPA (California). Delistd melakukannya secara massal: itulah
gunanya `delistd send`, atau Anda dapat mengirimnya secara manual dengan
`delistd draft` / `delistd send --manual`.

Untuk broker yang tidak memiliki email aktif di Delistd, periksa situs web
perusahaan tersebut untuk mencari halaman privasi atau “pilihan privasi Anda”;
perusahaan adtech yang tercakup undang-undang negara bagian AS semakin sering
menyediakannya.

## Apa yang bisa diharapkan

- Banyak yang tidak membalas sama sekali, tetapi tetap wajib bertindak.
- Sebagian akan mengatakan mereka “tidak mengenali” Anda karena mereka
  mengandalkan cookie atau ID perangkat, bukan nama Anda. Jika Anda tidak
  membawa pengenal pelacakan mereka (mis. Anda memblokir cookie pihak ketiga),
  mungkin memang tidak ada yang terkait dengan nama Anda, tetapi permintaan
  tersebut tetap memaksa mereka untuk memeriksa.
- Beberapa akan meminta Anda memakai formulir tertentu. Ikuti saja.

## ID perangkat / iklan

Untuk broker yang bertanda **device-id-only**, tindakan yang berguna bukanlah
email; melainkan mengatur ulang ID iklan (pengenal iklan) di ponsel Anda (iOS: Pengaturan →
Privasi & Keamanan → Pelacakan / Pengiklanan Apple; Android: Pengaturan → Privasi → Iklan)
dan menolak personalisasi iklan. Halaman-halaman itu memuat detailnya.
