<!-- description: Persediaan langkah demi langkah untuk pengguna kali pertama: muat turun Delistd, cipta kata laluan apl Gmail, jalankan wizard persediaan dan hantar permintaan pemadaman pertama anda. -->

# Bermula, langkah demi langkah

Panduan ini untuk mereka yang tidak pernah menggunakan baris perintah atau alat yang dihoskan sendiri. Ia mengambil masa kira-kira 15 minit. Jika anda tersekat, terus ke [Penyelesaian masalah](#penyelesaian-masalah).

Delistd berjalan pada komputer anda sendiri dan tidak mempunyai pelayan kami. Ke mana data anda pergi:

- **Penyedia e-mel anda** (Gmail, dll.): menerima e-mel yang dihantar Delistd dan membenarkannya membaca balasan, menggunakan kata laluan apl anda.
- **Broker data**: menerima permintaan pemadaman anda, yang mengandungi nama anda dan sebarang butiran yang anda masukkan. Itulah tujuan alat ini. Borang tarik diri dan pautan pengesahan juga membuka laman web broker. Setiap broker yang anda tulisi menerimanya, termasuk yang rupa-rupanya tidak menyimpan apa-apa tentang anda.
- **GitHub**: hanya jika anda mengklik "Kemas kini senarai broker" (atau menjalankan `delistd update-brokers`), dan ketika itu Delistd memuat turun fail awam. Tiada butiran anda dihantar.
- **Ejen AI anda**: hanya jika anda menghidupkan [ciri MCP](mcp.md) yang eksperimen.

Tiada apa-apa dihantar kepada projek Delistd, dan tiada penjejakan atau telemetri.

## Sebelum anda bermula

Anda memerlukan:

- Komputer yang menjalankan macOS, Windows atau Linux. Delistd bukan aplikasi telefon.
- Alamat e-mel yang anda sanggup gunakan untuk menghantar (Gmail, iCloud, Fastmail dan lain-lain berfungsi). Delistd menghantar setiap permintaan pemadaman daripadanya, jadi balasan broker masuk ke peti masuk anda.
- Nama anda dan, jika anda mahu broker menemui anda dengan pasti, alamat pos anda.

Anda **tidak** perlu tahu cara menulis kod.

## Langkah 1: Tentukan cara e-mel dihantar

Delistd boleh menghantar e-mel untuk anda atau menyerahkannya kepada anda untuk dihantar sendiri. Pilih satu sekarang, kerana ia menentukan apa yang anda masukkan kemudian.

| | Delistd menghantarnya | Anda menghantarnya sendiri |
|---|---|---|
| Persediaan | Satu langkah tambahan: cipta kata laluan apl (di bawah) | Tiada apa-apa untuk disediakan |
| Kata laluan yang diberikan kepada Delistd | Kata laluan apl, bukan yang sebenar | Tiada |
| Usaha bagi setiap broker | Tiada untuk penghantaran; sesetengah balasan memerlukan tindakan anda | Buka, semak dan hantar setiap e-mel secara manual |
| Sesuai untuk | Kebanyakan orang | Mereka yang tidak akan memberi mana-mana alat akses e-mel |

Jika anda memilih "hantar sendiri", langkau ke [Langkah 5](#langkah-5-jalankan-wizard-persediaan) dan pilih pilihan **Langkau** pada halaman e-mel. Lihat [Menghantar secara manual](#menghantar-secara-manual) tentang cara ia berfungsi.

## Langkah 2: Dapatkan kata laluan apl (Gmail)

Ramai yang bertanya: "Adakah saya perlu memasukkan kata laluan Google saya?" Tidak. Delistd meminta **kata laluan apl**, kata laluan 16 aksara yang berasingan yang dijana Google untuk satu aplikasi. Ia hanya boleh menghantar dan membaca mel, anda boleh memadamkannya pada bila-bila masa, dan kata laluan Google sebenar anda kekal peribadi.

Delistd tidak menggunakan "Log masuk dengan Google" (OAuth). Google memerlukan semakan aplikasi untuk itu, yang tidak munasabah untuk dilepasi oleh alat sumber terbuka yang dihoskan sendiri. Kata laluan apl ialah alternatif yang disokong.

1. Pergi ke [myaccount.google.com/security](https://myaccount.google.com/security) dan log masuk.
2. Cari **Pengesahan 2 Langkah** (2-Step Verification). Jika tertera **Off** (dimatikan), hidupkannya dan ikut arahan (nombor telefon atau aplikasi pengesah tidak mengapa). Kata laluan apl tidak tersedia tanpanya.
3. Buka [myaccount.google.com/apppasswords](https://myaccount.google.com/apppasswords). Jika halaman itu menyatakan tetapan itu "isn't available for your account", lihat [Penyelesaian masalah](#penyelesaian-masalah).
4. Taip nama seperti `Delistd` dan klik **Create**.
5. Google memaparkan kata laluan 16 aksara dalam kotak kuning, seperti `abcd efgh ijkl mnop`. Salinnya sekarang. Google tidak akan memaparkannya lagi. Ruang tidak penting apabila anda menampalnya ke dalam Delistd.

Biarkan tetingkap itu terbuka atau tampal kata laluan itu di tempat sementara sehingga Langkah 5.

Menggunakan penyedia lain? [Jadual penyedia](email-providers.md) menyenaraikan apa yang diperlukan setiap satu (iCloud dan Fastmail juga menggunakan kata laluan apl; Proton Mail memerlukan aplikasi Bridge-nya).

## Langkah 3: Muat turun Delistd

Pilih baris yang sepadan dengan komputer anda.

**macOS atau Linux dengan Homebrew** (buka aplikasi Terminal dan tampal dua baris ini):

```bash
brew tap drumandbytes/tap
brew install --cask drumandbytes/tap/delistd
```

**Windows, atau macOS/Linux tanpa Homebrew:**

1. Buka [halaman Releases](https://github.com/drumandbytes/delistd/releases/latest).
2. Di bawah **Assets**, muat turun fail untuk sistem anda:
   - Windows: fail yang berakhir dengan `_windows_amd64.exe` (contohnya `delistd_<version>_windows_amd64.exe`)
   - Mac dengan cip Apple (M1 atau lebih baharu): `_darwin_arm64.tar.gz`
   - Mac dengan cip Intel: `_darwin_amd64.tar.gz`
   - Linux: `_linux_amd64.tar.gz` (atau `_arm64` pada ARM)
3. Letakkannya di tempat yang mudah dicari, seperti folder Downloads anda. Pada Mac atau Linux, klik dua kali `.tar.gz` untuk membukanya.

Tidak pasti Mac yang anda ada? Menu Apple > **About This Mac**: "Chip: Apple M…" bermaksud cip Apple, "Processor: Intel" bermaksud Intel.

Windows mungkin memaparkan skrin biru "Windows protected your PC" kali pertama kerana fail itu tidak ditandatangani kod. Klik **More info**, kemudian **Run anyway**. Pada Mac, jika ia menyatakan aplikasi tidak boleh dibuka, lihat [Penyelesaian masalah](#penyelesaian-masalah).

## Langkah 4: Mulakan Delistd

**Windows:** klik dua kali `.exe` yang anda muat turun. Tetingkap hitam terbuka dan pelayar anda membuka Delistd. Biarkan tetingkap hitam itu terbuka: menutupnya menghentikan Delistd.

**macOS (fail yang dimuat turun):** klik dua kali fail `delistd` yang telah dibuka. Terminal terbuka dan pelayar anda membuka Delistd. Jika macOS menolak, lihat [Penyelesaian masalah](#penyelesaian-masalah).

**macOS atau Linux dengan Homebrew:** buka aplikasi **Terminal** (tekan Cmd+Space, taip `Terminal`, tekan Enter), taip `delistd` dan tekan Enter.

**Linux (fail yang dimuat turun):** buka terminal dalam folder yang mengandungi fail itu dan jalankan `./delistd`.

Jika pelayar anda tidak terbuka sendiri, buka **<http://localhost:8080>**. Alamat ini hanya berfungsi pada komputer anda sendiri. Untuk menggunakan port lain, jalankan `delistd serve -p 3000` sebaliknya.

## Langkah 5: Jalankan wizard persediaan

Halaman itu membimbing anda melalui tiga skrin.

**1. Selamat Datang.** Klik **Mulakan**. Jika anda lebih suka bahasa lain, pemilih di kaki halaman menukar seluruh antara muka (35 bahasa, lihat [languages.md](languages.md)); pilihan itu diingati dalam pelayar anda.


<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-ms-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-profile-ms-light.webp" alt="Skrin Maklumat Anda" width="420">
</picture>

**2. Maklumat Anda.** Masukkan nama, alamat e-mel dan, sebaik-baiknya, alamat serta negara anda. Broker memadankan permintaan dengan rekod menggunakan ini, jadi semakin tepat maklumat itu, semakin banyak rekod ditemui. Ia kekal pada komputer anda. Medan pilihan (telefon, tarikh lahir, nama terdahulu) membantu tetapi tidak diwajibkan. Setiap syarikat yang anda tulisi menerima medan yang anda isi, jadi medan pilihan perlu dipertimbangkan.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-ms-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/docs/images/wizard-email-ms-light.webp" alt="Skrin Sambungkan E-mel Anda dengan Gmail dipilih" width="420">
</picture>

**3. Sambungkan E-mel Anda.**

- **Penyedia e-mel:** pilih **Gmail** (atau penyedia anda). Tetapan pelayan diisi secara automatik. Abaikan senarai juntai bawah **Tetapan pelayan**.
- **Alamat e-mel:** alamat Gmail anda.
- **Kata laluan apl:** tampal kod 16 aksara daripada Langkah 2.
- Klik **Teruskan**.

Untuk menghantar secara manual sebaliknya, klik **Langkau - saya akan hantar e-mel sendiri** di bawah butang Teruskan dan biarkan medan kosong.

Delistd kemudian menawarkan untuk menghantar **e-mel ujian** kepada anda sendiri. Klik, semak peti masuk anda (dan folder spam), dan teruskan. Jika ujian gagal, lihat [Penyelesaian masalah](#penyelesaian-masalah).

## Langkah 6: Hantar permintaan pertama anda

1. Buka **Broker** dalam menu atas. Baca **Sebelum penghantaran pertama anda**: ia menunjukkan bilangan syarikat yang akan menerima e-mel dan butiran anda yang mana terkandung dalam setiap surat. Delistd tidak tahu yang mana menyimpan data anda: banyak yang akan membalas bahawa mereka tiada apa-apa, dan e-mel yang telah dihantar tidak boleh ditarik balik.
2. Pilih siapa yang menerima permintaan anda, tandakan “Hantar hanya butiran yang diperlukan untuk mencari rekod saya” jika mahu, kemudian tekan **Simpan dan benarkan penghantaran**. Untuk melihat dahulu, buka **Penapis penghantaran lanjutan** dan tekan **Pratonton Hantar kepada Semua**.
3. Klik **Hantar kepada Semua**. Anda diminta mengesahkan dahulu bilangan syarikat yang akan menerima e-mel sekarang. Delistd menghantar sehingga 450 e-mel sehari (sedikit di bawah had Gmail) dan menyambung pada larian seterusnya sehingga setiap broker dihubungi.
4. Tunggu beberapa hari. **Papan Pemuka** menunjukkan siapa yang membalas dan apa yang memerlukan tindakan anda.

Hantar kepada Semua menghantar e-mel kepada broker yang menerima permintaan melalui e-mel (lebih 1,000 daripada 1,400+ dalam senarai). Selebihnya hanya menerima borang penyingkiran di laman mereka sendiri; halaman **Broker** menandakannya dan memaut borang itu, dan anda melengkapkannya sendiri.

Sesetengah broker menjawab dengan pautan untuk diklik atau borang untuk diisi. Delistd menyenaraikannya pada halaman **Aliran Kerja**, supaya anda boleh melihat apa yang memerlukan tindakan anda. [Balasan broker](broker-replies.md) menerangkan maksud setiap jenis balasan.

Negara anda menentukan surat itu. Profil EU dan EEA menghantar surat GDPR, dalam bahasa broker jika terjemahan wujud. 20 negara yang mempunyai surat undang-undang tempatan, dari United Kingdom, Brazil dan Mexico hingga Turki, Arab Saudi dan Singapura, mendapat surat yang ditulis untuk undang-undang mereka sendiri (surat UK GDPR dalam bahasa Inggeris), dan penduduk Colorado boleh memilih surat Colorado Privacy Act di bawah **Tetapan**. [templates.md](templates.md) mempunyai senarainya.

Broker menyenaraikan semula orang dari semasa ke semasa, jadi ulang setiap beberapa minggu. Untuk Delistd melakukannya secara automatik, buka **Tetapan → Automasi** dan pasang jadual itu.

## Menghantar secara manual

Dengan pilihan Langkau dipilih, Delistd tidak pernah menghantar apa-apa. Pada halaman **Broker**, setiap broker mempunyai pautan **E-mel** yang menunjukkan mesej sedia hantar dengan butang **Buka dalam aplikasi mel**. Hantar daripada aplikasi mel biasa anda, kemudian tekan **Tandakan dihantar** supaya Delistd menjejaknya. Ia lebih perlahan untuk 1,400+ broker, jadi ramai orang menggunakannya untuk segelintir yang penting dan membiarkan Delistd menghantar selebihnya.

## Penyelesaian masalah

**Halaman "Kata laluan apl" (App passwords) menyatakan ia tidak tersedia.** Google menyembunyikannya apabila 2-Step Verification dimatikan, untuk akaun dalam Advanced Protection, dan untuk banyak akaun kerja atau sekolah (Google Workspace) yang pentadbirnya mematikannya. Penyelesaian: hidupkan 2-Step Verification, atau gunakan alamat Gmail peribadi, atau gunakan pilihan Langkau dan hantar secara manual.

**E-mel ujian gagal dengan "authentication failed" atau "username and password not accepted".** Kata laluan apl tersalah taip atau telah dibatalkan. Cipta yang baharu dalam Langkah 2 dan tampal semula di bawah **Tetapan**. Gunakan kata laluan apl, bukan kata laluan Google anda.

**Penghantaran berhenti dengan "says the sending limit was reached".** Penyedia e-mel anda telah menghadkan anda buat sementara (had harian, atau terlalu banyak percubaan log masuk berturut-turut). Tetapannya tidak mengapa: jangan cipta semula kata laluan apl. Had biasanya ditetapkan semula dalam masa 24 jam, dan Delistd menyambung dari tempat ia berhenti pada larian seterusnya. Jika ia berterusan, rendahkan `daily_send_limit` di bawah had penyedia anda.

**E-mel ujian tidak pernah tiba.** Semak spam. Kemudian semak folder **Sent** Gmail anda: jika ada di sana, penghantaran berjaya.

**macOS: "can't be opened because Apple cannot check it for malicious software".** Fail itu tidak ditandatangani. Sama ada klik kanan padanya, pilih **Open**, kemudian **Open** sekali lagi, atau jalankan ini sekali dalam Terminal daripada folder yang menyimpan fail itu:

```bash
xattr -dr com.apple.quarantine ./delistd
```

**`localhost:8080` tidak dimuatkan.** Pastikan tetingkap hitam atau Terminal daripada Langkah 4 masih terbuka. Jika program lain menggunakan port 8080, jalankan `delistd serve -p 3000` dan lawati `http://localhost:3000`.

**Saya menutup tetingkap dan Delistd berhenti.** Mulakannya semula seperti dalam Langkah 4. Tetapan dan sejarah anda disimpan dan kembali.

**Saya lebih suka tidak membiarkan tetingkap terbuka.** Gunakan **Tetapan → Automasi** supaya komputer anda menjalankan Delistd mengikut jadual di latar belakang.

Masih tersekat? [Buka isu](https://github.com/drumandbytes/delistd/issues/new) dan nyatakan langkah mana yang gagal dan apa yang dipaparkan skrin. Jangan sekali-kali menampal kata laluan apl anda ke dalam isu.

## Seterusnya

- Tab **Akaun** menyenaraikan tempat memadam akaun anda di media sosial, beli-belah, temu janji dan perkhidmatan lain yang tidak menerima e-mel pemadaman: [account-checklist.md](account-checklist.md)
- [security.md](security.md): tempat data dan kata laluan anda disimpan, dan apa yang Delistd akan dan tidak akan lakukan dengannya
- [broker-replies.md](broker-replies.md): apa yang perlu dilakukan dengan setiap jenis respons
- [multi-profile.md](multi-profile.md): menghantar untuk pasangan atau saudara juga
- [commands.md](commands.md): rujukan penuh perintah dan tetapan apabila anda mahukan lebih kawalan
