---
title: "Model keselamatan dan privasi"
description: "Apa yang Delistd simpan, apa yang keluar dari komputer anda, bagaimana kata laluan e-mel dilindungi dan semakan yang dikenakan pada balasan broker, pautan dan kemas kini senarai."
---

Ini ialah terjemahan untuk kemudahan; versi Inggeris adalah yang berautoriti.

Delistd berjalan pada komputer anda sendiri. Halaman ini menerangkan apa yang disimpannya, apa yang dihantarnya dan cara ia menangani input yang tidak boleh dipercayainya. Semakan yang diterangkan terdapat dalam kod.

## Apa yang keluar dari komputer anda

- E-mel permintaan pemadaman dihantar dari akaun e-mel anda kepada broker. Delistd membaca balasan dengan log masuk ke peti mel anda sendiri. Jika anda menghidupkan salinan (dimatikan secara lalai), setiap e-mel juga dihantar ke alamat anda sendiri.
- Borang tarik diri dan pautan pengesahan dibuka di laman web broker itu sendiri.
- GitHub menerima permintaan untuk senarai broker awam apabila anda meminta kemas kini. Tiada butiran anda dihantar. Jika anda menghidupkan pemberitahuan senarai baharu (dimatikan secara lalai), Delistd juga bertanya sekali sehari. Pembantu AI yang disambungkan kepada Delistd juga boleh bertanya.
- Akaun Outlook.com log masuk terus dengan Microsoft.
- Tiada apa-apa dihantar kepada projek Delistd. Tiada akaun, penyegerakan atau telemetri.

## Apa yang disimpan

Profil, tetapan dan sejarah anda ialah fail di bawah `~/.delistd`. Fail konfigurasi hanya boleh dibaca oleh anda. Kata laluan e-mel disulitkan dengan kunci yang terikat pada mesin dan pengguna anda, jadi fail yang disalin tidak berfungsi di tempat lain. Anda boleh menambah frasa laluan; selepas itu kata laluan tidak boleh dinyahsulit tanpanya, dan tiada pemulihan jika anda melupakannya. Tanda anda pada senarai semak pemadaman akaun disimpan dalam pangkalan data sejarah dan tidak pernah dalam fail konfigurasi.

## Antara muka web

Ia hanya mendengar pada localhost dan tiada log masuk. Ia menolak permintaan untuk nama hos lain dan permintaan yang dimulakan oleh laman web lain. Jika anda menjalankannya dalam kontena, terbitkan port hanya pada `127.0.0.1`.

## Balasan tidak dipercayai

- Balasan yang berbunyi "selesai" atau "kami tidak menyimpan data tentang anda" hanya mengubah status permintaan apabila pelayan mel penerima menjamin penghantarnya (keputusan DMARC atau DKIM lulus) atau balasan memetik mesej yang anda hantar. Jika tidak, ia disimpan untuk anda baca dan ditandakan untuk semakan.
- Notis lantunan tanpa bukti sedemikian tidak pernah digunakan untuk mengosongkan alamat broker secara automatik.
- Dengan beberapa profil pada satu peti mel, balasan difailkan di bawah profil yang mesejnya dipetik.
- Pautan pengesahan hanya dibuka jika menggunakan `https`, menuju ke domain broker penghantar dan kekal di situ pada setiap pengubahan hala. Borang hanya diisi pada halaman `https` broker itu sendiri.

## Senarai broker

Kemas kini ditandatangani. Delistd menolak senarai yang tidak ditandatangani dengan kuncinya, dan semakan ini tidak boleh dimatikan. Senarai menentukan ke mana data anda dihantar melalui e-mel. Kemas kini disahkan sebelum menggantikan apa-apa, dan Delistd menolak kemas kini yang lebih 20% broker sedia ada telah menukar alamat e-mel, pautan tarik diri atau laman web mereka (atau ditambah atau dialih keluar), melainkan anda menggunakan `--force`. Selepas anda menaik taraf Delistd, senarai yang terbina dalam versi baharu diutamakan berbanding muat turun yang lebih lama sehingga anda mengemas kini semula.

## Had penghantaran

Had harian (lalai 450) dikira untuk seluruh peti mel: profil yang menghantar dari akaun yang sama berkongsi had itu, begitu juga e-mel pemadaman akaun. Delistd berhenti selepas tiga kegagalan pengesahan berturut-turut.

Butiran penuh ada dalam [dokumentasi keselamatan](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). Untuk melaporkan masalah, buka [isu GitHub](https://github.com/drumandbytes/delistd/issues) atau tulis kepada {{< param supportEmail >}}.

## Melaporkan kelemahan

Jangan buka isu awam untuk kelemahan keselamatan. Gunakan [pelaporan kelemahan persendirian](https://github.com/drumandbytes/delistd/security/advisories/new) di GitHub atau tulis kepada contact@drumandbytes.com. Anda menerima pengakuan dalam 5 hari bekerja dan penilaian awal dalam 10 hari bekerja. Pembetulan dikreditkan dalam nota keluaran. Dasar penuh ada dalam [dasar keselamatan Drumandbytes](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Jangan sekali-kali sertakan kata laluan atau token.
