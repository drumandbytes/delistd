---
title: "Soalan dan jawapan"
description: "Jawapan jelas tentang Delistd: apa yang dilakukannya, apa yang diperlukan daripada anda, ke mana data anda pergi, apa yang boleh dijangka daripada broker, dan apa yang perlu disediakan untuk sesi persediaan berbayar."
---

## Asas

### Apakah yang Delistd lakukan?

Ia menghantar permintaan pemadaman data kepada broker data dalam senarainya, daripada akaun e-mel anda sendiri, dengan perkataan yang sesuai untuk tempat anda tinggal (GDPR Perkara 17 untuk EU, UK dan EEA; CCPA untuk California). Ia membaca balasan, mengisihnya, dan memberitahu anda yang mana memerlukan sesuatu daripada anda. Ia menyimpan rekod tentang apa yang dihantar dan bila.

### Adakah ia benar-benar percuma?

Ya. Alat, senarai broker dan dokumentasinya berlesen MIT. [Bantuan persediaan berbayar](/ms/support/) wujud untuk mereka yang tidak mahu melakukannya sendirian, dan tiada apa-apa dalam alat ini ditahan untuk pelanggan.

### Ke mana data saya pergi?

Butiran anda kekal pada komputer anda sehingga anda menghantarnya kepada broker. Permintaan dihantar daripada akaun mel anda kepada broker. Tiada apa-apa dihantar kepada projek Delistd: tiada akaun, tiada penyegerakan, tiada telemetri. [Halaman privasi](/ms/privacy/) mempunyai butirannya.

### Adakah saya perlu mahir teknikal?

Tidak. [Panduan langkah demi langkah](/docs/) ditulis untuk mereka yang tidak pernah menggunakan baris perintah, dan mengambil masa kira-kira 15 minit. Jika anda lebih suka ditemani seseorang, lihat [persediaan berbayar](/ms/support/).

## Apa yang diperlukan

### Apa yang saya perlukan?

Komputer yang menjalankan macOS, Windows atau Linux (ia bukan aplikasi telefon), alamat e-mel untuk menghantar, dan nama anda serta, sebaik-baiknya, alamat pos anda, kerana broker memadankan permintaan dengan rekod menggunakannya.

### Mengapa kata laluan apl dan bukan kata laluan biasa saya?

Kata laluan apl ialah kata laluan 16 aksara yang berasingan yang dibuat oleh penyedia anda untuk satu aplikasi. Ia hanya boleh menghantar dan membaca mel, dan anda boleh memadamkannya pada bila-bila masa. Kata laluan sebenar anda tidak pernah diberikan kepada Delistd. Gmail, iCloud dan Fastmail berfungsi dengan cara ini; Outlook.com, Hotmail dan Live menggunakan log masuk Microsoft; Proton Mail memerlukan aplikasi Bridge-nya.

### Patutkah saya menggunakan alamat e-mel utama saya?

Boleh, tetapi alamat khusus untuk permintaan pemadaman memastikan balasan dan mana-mana spam baharu jauh daripada peti masuk utama anda. Kami mengesyorkan alamat khusus, dan kami menciptanya bersama anda dalam sesi persediaan jika anda mahu.

### Saya tidak mahu memberi mana-mana alat akses kepada e-mel saya.

Kalau begitu gunakan pilihan "hantar sendiri". Delistd menyediakan setiap e-mel dan anda menghantarnya daripada aplikasi mel anda sendiri, kemudian menandakannya sebagai dihantar. Ia lebih perlahan, itulah sebabnya ramai orang menghantar beberapa secara manual dan membiarkan Delistd menghantar selebihnya.

## Apa yang boleh dijangka

### Adakah broker akan memadam segala-galanya?

Bukan semua, dan tiada sesiapa boleh berjanji mereka akan berbuat demikian. Ada yang bertindak pantas, ada yang meminta borang atau ID, ada yang tidak pernah membalas. Delistd merekodkan jawapan setiap satu dan menghantar semula mengikut jadual, kerana broker menyenaraikan semula orang. Jika broker mengabaikan tarikh akhir, laporan eksport ialah bukti anda untuk aduan kepada pihak berkuasa perlindungan data anda. Lihat [apabila broker mengabaikan anda](/ms/guides/when-a-broker-ignores-you/).

### Berapa lama ia mengambil masa?

Di bawah GDPR, broker mesti menjawab dalam tempoh sebulan, yang boleh dilanjutkan dalam kes yang kompleks. Undang-undang California membenarkan 45 hari. Balasan tiba selama beberapa minggu, jadi jangkakan untuk menghantar semula.

### Adakah Delistd mencari di mana data saya berada?

Tidak. Ia menghantar permintaan kepada broker dalam senarainya yang sepadan dengan negara dan tetapan anda. Ia tidak mencari butiran anda di web dan tidak tahu broker mana yang menyimpannya, jadi banyak yang akan membalas bahawa mereka tiada apa-apa, dan setiap satu daripadanya sudah melihat butiran dalam surat anda. Sebelum penghantaran pertama anda, ia menunjukkan bilangan syarikat itu dan membolehkan anda mengecilkannya. Ia tidak dapat mengesahkan bahawa broker benar-benar memadam sesuatu, hanya merekodkan jawapannya.

## Senarai dan surat

### Berapa banyak broker dalam senarai?

Lebih 1,300: 1,371 entri pada versi 3.7. 1,093 mempunyai alamat e-mel yang menjadi tujuan penghantaran Delistd. 278 tidak mempunyainya: 229 daripadanya mempunyai borang tarik diri yang anda lengkapkan sendiri, dan 49 tidak mempunyai laluan yang berfungsi pada masa ini. Kira-kira 260 entri memegang data satu negara dan dilangkau untuk profil di negara lain. Senarai yang lebih kecil dan disemak sendiri, iaitu 81 broker, tersedia melalui `send --list verified`. [Direktori broker](/ms/brokers/) menunjukkan setiap satu.

### Surat yang manakah dihantar?

Surat untuk negara anda: surat GDPR untuk EU, EEA dan UK, dengan templat pilihan anda untuk selainnya. California dan Colorado mempunyai surat sendiri (CCPA dan Colorado Privacy Act), dan setiap daripada 19 negara yang mempunyai undang-undang perlindungan data tempatan, dari Brazil, Mexico dan Argentina hingga Jepun, Turki, Arab Saudi dan Singapura, mendapat surat untuk undang-undang mereka sendiri. Lihat [surat dan pihak berkuasa](/templates/).

### Bahasa apakah yang disokong?

Antara muka tersedia dalam 35 bahasa. Surat GDPR dihantar dalam bahasa broker jika terjemahan wujud (24 bahasa termasuk bahasa Inggeris), dan surat aduan ditulis dalam 24 bahasa. Lihat [bahasa](/languages/).

### Kepada siapa saya mengadu jika broker mengabaikan saya?

Pihak berkuasa perlindungan data anda. Delistd menyenaraikan 61 di seluruh dunia, dan `delistd export` serta `delistd complaint` menggunakan yang untuk negara anda. Lihat [apabila broker mengabaikan anda](/ms/guides/when-a-broker-ignores-you/).

### Bolehkah saya mempercayai balasan yang mengatakan data saya telah dipadam?

Hanya setakat pengirimnya dapat disemak. Balasan yang mendakwa berjaya atau "tiada data disimpan" dipercayai untuk menukar status anda hanya jika pelayan mel penerima mengesahkan pengirimnya atau balasan itu memetik mesej anda. Jika tidak, Delistd menyimpannya, menandakannya untuk anda baca dan membiarkan status tidak berubah. Ia juga tidak dapat mengesahkan bahawa broker benar-benar memadam sesuatu.

### Adakah ada had bilangan e-mel yang dihantar?

Ya. 450 bagi mana-mana tempoh 24 jam secara lalai, dikira untuk seluruh peti mel, jadi dua profil yang menghantar daripada satu akaun berkongsinya. Broker yang masih dalam tempoh menunggu dilangkau (31 hari jika mereka belum membalas, 180 jika mereka mengesahkan pemadaman atau tidak memegang data), dan menjalankan semula `delistd send` menyambung di tempat ia berhenti.

### Mengapa kemas kini senarai ditolak?

Kemas kini senarai broker yang lebih daripada 20% entrinya menukar alamat e-mel, pautan tarik diri atau laman web, atau ditambah atau dibuang, akan ditolak, kerana senarai itu menentukan ke mana data peribadi anda dihantar melalui mel. Jika anda menjangkakannya (ini termasuk kemas kini besar yang sah), jalankan `delistd update-brokers --force`; butang web tidak pernah memaksa.

## Akaun yang anda padam sendiri

### Adakah Delistd memadam akaun Facebook, Amazon atau Spotify saya?

Tidak. Perkhidmatan tersebut tidak menerima e-mel pemadaman. [Senarai semak akaun](/accounts/) mempunyai 1,589 perkhidmatan beserta halaman tempat anda memadam akaun atau meminta data anda dipadam, mengikut kategori dan negara. Anda membuka setiap pautan sendiri.

### Bolehkah ia menghantar e-mel kepada sesuatu perkhidmatan untuk saya?

Untuk sepuluh perkhidmatan yang halamannya sendiri menyuruh menghantar permintaan melalui e-mel, boleh, tetapi hanya jika anda menghidupkannya (Tetapan, Senarai Semak Akaun), hanya untuk akaun yang anda tandakan sebagai milik anda, dan hanya selepas anda membaca dan menghantar draf itu. Alamatnya ditentukan oleh senarai semak dan tidak boleh diubah, sesuatu perkhidmatan menerima paling banyak satu e-mel setiap 25 hari, dan automasi tidak pernah menghantarnya. Balasan dipadankan dengan akaun dan dipaparkan di sana.

### Apa yang berlaku kepada balasan tersebut dalam peti masuk saya?

Anda memilih: failkan dalam folder Delistd (lalai), tandakannya sebagai sudah dibaca, labelkannya dalam Gmail dan biarkan dalam peti masuk, atau biarkan sahaja.

## Keselamatan

### Adakah antara muka web selamat dibiarkan berjalan?

Ia hanya mendengar pada localhost dan tidak mempunyai log masuk, jadi kekalkan begitu. Kata laluan mel disulitkan dengan kunci yang terikat pada mesin anda dan boleh dikunci di sebalik frasa laluan. [Halaman keselamatan](/ms/security/) menerangkan apa yang disimpan dan apa yang dilakukan oleh setiap semakan.

## Sesi persediaan berbayar

### Apa yang perlu saya sediakan untuk sesi?

- Komputer yang boleh anda pasang perisian padanya (macOS, Linux atau Windows).
- Akaun e-mel yang anda sanggup khususkan untuk permintaan pemadaman, atau kita mencipta satu bersama-sama.
- Telefon anda, jika penyedia e-mel anda menghantar kod semasa anda log masuk.
- Nama anda dan alamat pos yang anda mahu broker gunakan.

Anda tidak memerlukan dokumen ID atau sebarang pengetahuan teknikal.

### Apa yang anda lihat dan simpan?

Semasa sesi, kami boleh melihat skrin anda. Tiada apa-apa dirakam. Anda menaip kata laluan peti mel anda sendiri pada mesin anda sendiri, dan kami tidak pernah menerimanya atau menyimpan sebarang akses selepas itu.

### Bagaimana saya menempah, membayar dan menukar tempahan?

Anda menerima sebut harga dengan harga akhir, kemudian kita bersetuju tentang slot melalui e-mel dan anda membayar dengan kad. Slot ditawarkan sekurang-kurangnya 24 jam lebih awal. Apa-apa yang lebih awal hanya melalui persetujuan, dengan tambahan €10. Anda boleh memindahkan sesi tanpa caj dengan notis 24 jam. Teks penuhnya terdapat dalam [terma](/support/terms/).

### Adakah anda menawarkan versi dihoskan?

Tidak. Salinan dihoskan bermakna menyimpan bukti kelayakan peti mel dan butiran peribadi anda, jadi ia dijalankan pada mesin anda sendiri.

Ada sesuatu yang tiada pada halaman ini, atau ingin berkongsi sedikit tentang bagaimana Delistd berfungsi untuk anda? Gunakan [borang maklum balas di GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml), atau tulis sahaja kepada [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}) jika anda tidak menggunakan GitHub.
