---
title: "Peta jalan"
description: "Apa yang Delistd usahakan seterusnya, apa yang dipertimbangkan dan apa yang sudah dikeluarkan. Tema tanpa tarikh."
---

Ini senarai hasrat tanpa tarikh, dan tiada satu pun merupakan janji. Ia merangkumi apa yang projek ini berniat lakukan, dan tidak lakukan, dalam kira-kira setahun akan datang. Apa yang sudah dikeluarkan ada dalam [log perubahan](/changelog/). Idea dan undi dialu-alukan di [Discussions](https://github.com/drumandbytes/delistd/discussions).

## Seterusnya: versi 4.0

Keluaran utama, kerana kedua-dua perkara di bawah menjadi sebahagian daripada [kontrak kestabilan](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md).

**Senarai broker sebagai keluaran data.** Hari ini senarai itu ialah fail YAML yang diambil daripada cabang utama. Rancangannya:

- Senarai broker, senarai semak pemadaman akaun dan senarai pihak berkuasa perlindungan data diterbitkan sebagai keluaran bertarikh, berversi dan bertandatangan. YAML kekal sebagai sumber yang disunting penyumbang; CI menyusunnya menjadi satu pakej padat.
- Kemas kini menjadi “ambil keluaran baharu”, dengan nota tentang apa yang berubah, dan tidak lagi memerlukan versi aplikasi baharu.
- Pemberitahuan pilihan bahawa senarai baharu telah keluar. Ia dimatikan secara lalai dan bertanya sekali. Jika dihidupkan, aplikasi mengambil satu fail kecil paling kerap sekali sehari, dan [halaman privasi](/ms/privacy/) akan menyatakannya. Tanpanya, tiada apa dihubungi melainkan anda menekan butang kemas kini.

**Pelayan MCP tidak lagi eksperimen.** `delistd mcp` menjadi stabil apabila nama alat dan hujahnya tidak berubah merentas beberapa keluaran kecil. Sehingga itu, ia kekal di luar kontrak.

## Tidak dirancang

- **Versi yang dihoskan.** Tiada akaun, penyegerakan atau telemetri, dan projek ini tidak pernah menerima data anda. Perkhidmatan yang menyimpan butiran anda akan melanggar perkara itu, jadi Delistd kekal sesuatu yang anda jalankan sendiri.
- **Apa-apa yang menghubungi projek dengan sendirinya.** Satu-satunya semakan keluar pilihan dalam peta jalan ini ialah pemberitahuan senarai broker di atas, dan ia dimatikan secara lalai.

## Dalam pertimbangan

- **Sistem reka bentuk.** Satu set komponen dan token yang didokumenkan, halaman panduan gaya yang menunjukkan setiap satu dalam setiap keadaan, dan semakan kebolehcapaian dalam CI. Antara muka sudah ada bahagian-bahagiannya; ini akan menuliskannya dan memastikan ia konsisten.
- **Pilihan antara muka.** Lebih banyak pilihan tentang rupa dan kelakuan antara muka. Yang mana satu masih terbuka; beritahu kami di Discussions.
- **Mac App Store, iPhone dan iPad.** Sedang diterokai. Aplikasi Mac dalam kotak pasir di sekeliling antara muka web mungkin menghadkan automasi pelayar dan larian berjadual. iPhone dan iPad lebih sukar: iOS tidak membenarkan aplikasi berjalan di latar belakang seperti cara Delistd memantau peti masuk anda, jadi ia akan menjadi aplikasi lain, bukan alihan. Buat masa ini ia penyelidikan.

## Baru dikeluarkan

- Balasan yang meminta ID pengiklanan mudah alih ditandakan, dan anda boleh membalas tanpa menghantarnya kepada sesiapa lain (3.5).
- Senarai semak pemadaman akaun, dengan pautan ke halaman pemadaman setiap perkhidmatan.
- [Demo interaktif](/try/ms/) dengan data rekaan, dalam 35 bahasa.
