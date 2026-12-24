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

## ID perangkat dan ID iklan {#device-ids}

Beberapa perusahaan iklan mengenali telepon, TV, atau peramban Anda terutama dari nomor ID. Mereka tidak menyatakan bahwa mereka menyimpan nama atau alamat email Anda, sehingga Delistd tidak mengirimi mereka email. Anda harus bertindak dari perangkat itu sendiri, dengan urutan berikut.

1. Agar data dihapus, pertama buka tautan perusahaan di bawah ini pada perangkat atau peramban yang bersangkutan. Formulirnya membaca ID di sana, atau meminta Anda mengetikkan ID iklan Anda.
2. Lalu hentikan pelacakan berikutnya. iPhone: Pengaturan → Privasi & Keamanan → Pelacakan, matikan "Izinkan App Meminta untuk Melacak". Android: Setelan → Privasi → Iklan, hapus ID iklan.
3. Di smart TV, matikan personalisasi iklan dan data tontonan. Di peramban, blokir cookie pihak ketiga dan hapus yang sudah ada.

Jika Anda menghapus ID atau cookie terlebih dahulu, perusahaan mungkin tidak dapat lagi menemukan data lama. Beberapa perusahaan hanya menyediakan opsi berhenti, bukan penghapusan.

### Perusahaan

{{< device-id-vendors >}}
