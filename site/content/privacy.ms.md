---
title: "Privasi"
description: "Apa yang dikumpulkan laman web ini (tanpa kuki, bilangan lawatan agregat), apa yang tidak dikumpulkan oleh alat Delistd pada mesin anda (tiada apa-apa tentang penggunaan anda sampai kepada kami), dan apa yang disimpan Drumandbytes OÜ apabila anda meminta bantuan persediaan berbayar."
---

Ini ialah terjemahan untuk kemudahan; versi Inggeris adalah yang berautoriti.

Tiga perkara berbeza berada di bawah nama ini, dan jawapannya sangat berbeza: alat dan laman web ini, yang hampir tidak mengumpulkan apa-apa, dan perkhidmatan persediaan berbayar pilihan, yang menyimpan sebahagian butiran anda.

## Alat

Delistd berjalan pada mesin anda sendiri. Profil anda, broker yang telah anda hubungi, dan
setiap respons yang anda terima kekal dalam pangkalan data setempat pada mesin itu. Permintaan
penyingkiran dihantar terus daripada akaun mel anda kepada broker.

Tiada apa-apa dihantar kepada kami. Tiada akaun, tiada penyegerakan, tiada telemetri, dan tiada
pelayan kami dalam laluan itu. Kami tidak dapat memberitahu anda berapa ramai orang menggunakan Delistd, atau
broker mana yang telah mereka hubungi, kerana kami tidak pernah menerima apa-apa daripadanya.

Itu bukan janji tentang niat kami; ia adalah sifat cara alat ini
dibina, dan anda boleh menyemaknya dalam kod sumber.

### Apa yang keluar dari mesin anda

Inilah satu-satunya sambungan yang dibuat Delistd. Setiap satu boleh dilihat dalam kod sumber.

| Kepada | Apa yang diterima | Bila |
| --- | --- | --- |
| Penyedia e-mel anda | E-mel pemadaman yang anda hantar (SMTP), dan log masuk untuk membaca balasan (IMAP). Jika anda menghidupkan salinan (dimatikan secara lalai), setiap e-mel juga dihantar ke alamat anda sendiri | Apabila anda menghantar atau menyemak balasan |
| Broker data | Permintaan itu sendiri: nama anda dan butiran yang anda masukkan, melalui e-mel dari peti mel anda sendiri. Borang tarik diri dan pautan pengesahan dibuka di laman broker | Apabila anda menghantar, mengisi borang atau mengesahkan pautan |
| GitHub (`github.com`, `release-assets.githubusercontent.com`) | Muat turun senarai broker awam. Tiada butiran anda; permintaan hanya menyebut `delistd-update-brokers` | Hanya apabila anda menjalankan `delistd update` atau menekan butang dalam Tetapan. Jika anda menghidupkan pemberitahuan senarai baharu (dimatikan secara lalai), Delistd juga bertanya sekali sehari. Pembantu AI yang disambungkan kepada Delistd juga boleh bertanya. |
| Microsoft | Log masuk, untuk akaun Outlook.com, Hotmail dan Live | Semasa log masuk dan apabila token diperbaharui |
| Pembantu AI anda | Apa yang dipulangkan oleh alat, jika anda menjalankan `delistd mcp` dan meluluskan satu kelompok | Hanya semasa `delistd mcp` berjalan |

Tiada apa-apa lagi yang dihubungi. Delistd tidak menyemak versi baharu, tidak memuatkan fon atau skrip dari laman lain dan tidak menghantar laporan ranap. [Model keselamatan dan privasi](https://github.com/drumandbytes/delistd/blob/main/docs/security.md) menyenaraikan di mana setiap satu daripada ini dikuatkuasakan dalam kod.

### Log masuk ke Outlook.com

Microsoft hanya menerima OAuth untuk akaun Outlook.com, Hotmail dan Live. Jika anda menggunakan log masuk itu, anda meluluskan Delistd pada halaman Microsoft sendiri dan komputer anda berhubung terus dengan Microsoft. Log masuk itu (token muat semula) disimpan pada komputer anda, disulitkan seperti kata laluan, dan digunakan hanya untuk menghantar permintaan anda dan membaca balasan. Drumandbytes mendaftarkan aplikasi "Delistd" dengan Microsoft tetapi tidak menerima token, tidak menerima mel dan tidak menerima senarai siapa yang log masuk. Microsoft, sebagai penyedia akaun anda, memproses log masuk itu di bawah terma privasinya sendiri. Microsoft memaparkan aplikasi itu pada halaman kelulusannya sebagai daripada penerbit yang disahkan (Drumandbytes OÜ). Batalkan Delistd pada bila-bila masa dalam kebenaran aplikasi akaun Microsoft anda.

## Laman web ini

Laman ini ialah halaman statik yang disajikan oleh Cloudflare Pages. Cloudflare berada di hadapannya
dan menyimpan dua jenis kiraan agregat:

- Paparan halaman (Cloudflare Web Analytics): halaman mana yang dilawati, kira-kira
  berapa kali, dan perujuk.
- Rujukan: laman atau pautan mana yang menghantar lawatan: nama laman perujuk (atau
  teg pendek yang kami tambah pada pautan kami sendiri) dan laluan halaman, tanpa rentetan
  pertanyaan. Disimpan selama tiga bulan.

Kedua-duanya tidak menetapkan kuki, tidak menggunakan pengecam merentas laman, atau menyimpan alamat IP
anda. Tiada cara bagi kami untuk mengenal pasti anda di dalamnya, itulah juga sebabnya
tiada sepanduk kuki untuk diklik.

Satu pemproses terlibat dalam menyajikan halaman ini kepada anda:

| Siapa | Apa yang mereka lihat | Mengapa |
| --- | --- | --- |
| Cloudflare | Alamat IP anda dan pengepala permintaan, seperti mana-mana pelayan web | Menyajikan laman, kiraan pelawat agregat |

## Persediaan dan sokongan berbayar

Alat dan laman web ini tidak pernah melihat bukti kelayakan anda atau balasan broker anda. Jika anda meminta sebut harga daripada [Drumandbytes OÜ](/ms/support/), atau membayar untuk bantuan persediaan, itu ialah hubungan yang berasingan, dan Drumandbytes OÜ (Estonia, butiran di bawah) ialah pengawal bagi apa yang terlibat.

Apa yang kami kumpulkan daripada anda: nama dan alamat e-mel anda, apa yang anda beritahu kami tentang persediaan anda (sistem pengendalian, negara, penyedia mel), masa pilihan anda, dan butiran pengebilan pada invois. Anda perlu memberikan ini kepada kami supaya kami dapat memberi sebut harga dan melakukan kerja itu.

| Apa | Mengapa | Berapa lama |
| --- | --- | --- |
| Nama, alamat e-mel dan apa yang anda tulis kepada kami | Untuk menjawab anda, memberi sebut harga dan melakukan kerja | Selagi pertanyaan atau kerja itu masih terbuka; jika anda tidak menjadi pelanggan, ia dipadam |
| Surat-menyurat dengan pelanggan | Untuk menyokong anda dan menangani sebarang tuntutan | Sehingga tiga tahun selepas kerja, kemudian dipadam |
| Butiran pengebilan pada invois | Untuk membil anda dan memenuhi kewajipan perakaunan kami | Tujuh tahun, seperti yang dikehendaki Akta Perakaunan Estonia |

Sesi persediaan secara langsung tidak dirakam. Semasa sesi kami boleh melihat skrin anda, yang mungkin memaparkan profil atau balasan broker anda, tetapi kami tidak menyimpan satu pun. Anda menaip kata laluan peti mel anda pada komputer anda sendiri; kami tidak pernah menerimanya, mencatatkannya atau menyimpan sebarang akses ke mesin anda selepas itu.

Siapa lagi yang mengendalikannya: Kami menggunakan beberapa penyedia untuk menjalankan ini, dan mereka bertindak mengikut arahan kami:

| Siapa | Apa yang mereka kendalikan | Mengapa |
| --- | --- | --- |
| Stripe | Butiran pembayaran anda dan invois | Menerima bayaran, resit dan sebarang cukai |
| Penyedia e-mel kami | Mesej anda kepada dan daripada kami | Menjawab anda |

Sesetengah penyedia ini mungkin memproses data di luar EEA. Apabila mereka berbuat demikian, mereka bergantung pada perlindungan yang diiktiraf undang-undang, seperti keputusan kecukupan atau klausa kontrak standard. Kami tidak menjual butiran anda atau menggunakannya untuk pemasaran, dan kami tidak membuat keputusan automatik tentang anda.

[Terma untuk persediaan berbayar](/support/terms/) meliputi selebihnya.

## Asas yang sah

Analitik agregat tanpa kuki pada laman awam: kepentingan sah,
GDPR Perkara 6(1)(f). Mengetahui kira-kira berapa ramai orang menemui projek ini adalah
berpatutan, dan ia tidak dapat mengenal pasti sesiapa.

Persediaan dan sokongan berbayar: mengambil langkah yang anda minta sebelum kontrak dan
melaksanakannya (Perkara 6(1)(b)), dan menyimpan invois kerana undang-undang
mewajibkannya (Perkara 6(1)(c)).

## Hak anda

Kami tidak menyimpan data peribadi tentang anda daripada laman web ini; tiada apa-apa disimpan selain
kiraan agregat dan apa sahaja yang disimpan pemproses di atas dalam log mereka sendiri.
Jadi tiada apa-apa milik anda untuk kami eksport atau padam.

Jika anda pernah menulis kepada kami atau menjadi pelanggan, anda boleh bertanya apa yang kami simpan, meminta
ia dibetulkan atau dipadam, meminta kami mengehadkan cara kami menggunakannya, menerimanya dalam format
yang boleh digunakan, atau membantah penggunaannya oleh kami. Pemadaman tidak merangkumi invois yang mesti kami simpan
mengikut undang-undang. Apabila kami bergantung pada persetujuan anda, anda boleh menariknya balik pada bila-bila masa. Tulis kepada
<privacy@drumandbytes.com> dan kami menjawab dalam tempoh sebulan.

Jika anda menggunakan alat itu, data berada pada komputer anda, di bawah kawalan anda. Padam
pangkalan data dan ia hilang.

## Siapa yang bertanggungjawab

Delistd dikendalikan oleh Drumandbytes OÜ (kod pendaftaran 17599202), Uus-Sadama tn 21-207,
10120 Tallinn, Estonia. Tulis kepada <privacy@drumandbytes.com> tentang apa-apa pada
halaman ini, termasuk mana-mana hak di atas.

Anda juga boleh mengemukakan apa-apa secara terbuka sebagai
[isu GitHub](https://github.com/drumandbytes/delistd/issues/new).

Jika anda fikir kami tersilap, anda boleh membuat aduan kepada Estonian Data
Protection Inspectorate (Andmekaitse Inspektsioon, <https://www.aki.ee>) atau, jika
anda berada di tempat lain dalam EU atau EEA, kepada pihak berkuasa perlindungan data negara anda; lihat [Pihak berkuasa privasi](/ms/authorities/).
