<!-- description: Cara menangani balasan broker data kepada permintaan pemadaman anda: pengesahan, semakan ID, penolakan, dan apa yang dikelaskan Delistd secara automatik. -->

# Menangani balasan broker

Apa yang perlu dilakukan apabila broker data menjawab permintaan pemadaman. Kebanyakan balasan tidak memerlukan
perubahan repo; yang memerlukannya ialah fakta peringkat broker, direkodkan dalam `data/brokers.yaml`.

## Bagaimana balasan sampai kepada anda

Balasan masuk ke peti mel yang anda gunakan untuk menghantar. `delistd monitor` mengambil mel
domain broker melalui IMAP, mengelaskan setiap satu (`internal/inbox/classify.go`) dan menulis baris
sejarah dan aliran kerja; `delistd pipeline` menunjukkan apa yang masih memerlukan manusia.
Membaca peti masuk secara manual ialah kerja yang sama tanpa penulisan pangkalan data.

Status bagi setiap permintaan (dihantar, diakui, disahkan, tertunggak) terdapat dalam peti mel anda dan
sejarah SQLite; bukan dalam repo ini. Hanya fakta tentang *broker itu sendiri* masuk ke dalam
`data/brokers.yaml`. Lihat [EU-NOTES.md](../EU-NOTES.md) tentang sebab tiada
fail status semakan di sini.

**Penghantar tidak disahkan.** Pengepala `From` boleh dipalsukan, jadi balasan yang berbunyi seperti berjaya atau "tiada data disimpan" hanya dipercayai apabila pelayan penerima menjamin penghantar (`dmarc=pass`, atau `dkim=pass` untuk domain penghantar) atau balasan itu memetik `Message-ID` e-mel yang Delistd hantar kepada broker itu. Jika tidak, ia ditahan: disimpan dengan "Perlu disemak" dan keyakinannya dihadkan pada 0.5, tanpa mengubah status permintaan; halaman **Aliran Kerja** menunjukkannya untuk anda baca. Pengepala `Authentication-Results` hanya dipercayai apabila authserv-id-nya sepadan dengan domain hos peti masuk, penyedia yang dikenali atau `inbox.auth_server_id`, dan DKIM mesti ditandatangani oleh domain penghantar (`header.d`; `header.i` hanya sebagai sandaran; penjajaran longgar). Mel tanpa pengepala yang dipercayai dikira tidak disahkan, bukan dipalsukan. "Tandakan Telah Disemak" mengosongkan tanda itu dan, bagi balasan berjaya atau tiada data, menerapkan statusnya; balasan yang telah disemak tidak ditandakan semula oleh imbasan semula atau `monitor --reclassify`. Notis lantun menjalani semakan yang sama, dan lantunan yang memetik `Message-ID` yang Delistd hantar juga dikira disahkan; yang lain untuk alamat broker sebenar dilaporkan sebagai tidak disahkan dan dikosongkan hanya dengan `bounces clear --include-unverified`. Halaman balasan dan `delistd pipeline replies` menyatakan sebab pengirimnya tidak disahkan.

**Menetapkan sendiri jenis balasan.** Apabila pengelas tidak dapat memastikan maksud balasan ("We do not hold any personal data about you", "The data related to the details you provided has been deleted"), bukanya daripada Perlu disemak dan gunakan "Tetapkan jenis sendiri" pada halaman semakan: selesai, tiada data disimpan, borang diperlukan, pengesahan diperlukan atau ditolak. Jenis itu disimpan dengan keyakinan penuh, tanda dikosongkan, imbasan semula atau `delistd monitor --reclassify` membiarkannya, dan permintaan terkini broker itu berpindah ke peringkat yang sepadan, sama seperti jika balasan itu tiba dengan kelasnya begitu (balasan yang lebih lama daripada penghantaran terkini membiarkan peringkat itu). CLI melakukan perkara yang sama dengan `delistd pipeline replies --needs-review` untuk menyenaraikannya dan `delistd pipeline review <id> [--type t]` untuk menyelesaikan satu.

**Surat susulan.** Dengan `options.followup` dihidupkan, broker yang langsung tidak membalas selepas tarikh akhir menerima surat susulan (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`) pada penghantaran seterusnya; ia muncul dalam sejarah dan laporan bukti di bawah nama templat itu. Sebarang balasan, termasuk lantunan atau yang tidak dikelaskan, menjadikan penghantaran seterusnya permintaan biasa semula, jadi kelaskan balasan sebelum kitaran seterusnya. Broker yang masih senyap selepas susulannya tidak ditanya lagi sehingga `resend_after_days`; sebaliknya, sediakan draf aduan dengan `delistd complaint`.

**Surat minimum.** Dengan `options.minimal_details` dihidupkan, surat hanya membawa nama, e-mel dan negara, jadi jangkakan lebih banyak balasan "kami memerlukan maklumat lanjut untuk mencari anda". Jawab yang itu secara manual dengan butiran tambahan yang diminta broker; itulah kompromi yang disengajakan, bukan kesalahan broker.

**Balasan daripada domain lain.** Balasan dipadankan dengan broker melalui domain penghantarnya dahulu, kemudian melalui subdomainnya (`mg.mailer.intelius.com` untuk `intelius.com`). Induk terindeks yang terdekat menang, dan platform kongsi seperti `hubspot.com` tidak memiliki subdomain.

Platform privasi atau meja bantuan (OneTrust, Zendesk, Jira) yang menjawab daripada domainnya sendiri dipadankan melalui `Message-ID` yang dipetiknya dalam `In-Reply-To` atau `References`: brokernya ialah yang permintaannya membawa id itu. Id yang dipetik itulah cara balasan ditemui, jadi balasan berjaya atau "tiada data disimpan" daripada penghantar sedemikian masih memerlukan keputusan `dmarc` atau `dkim` yang lulus, atau ia ditahan untuk semakan.

Apabila tiada yang sepadan, `delistd monitor --unmatched` menyenaraikan mel terkini yang kelihatan seperti balasan (domain platform privasi atau subjek berkaitan privasi), dan `delistd monitor --attach <message-id> --broker <id>` memfailkan satu di bawah broker yang anda namakan. Pada halaman Aliran Kerja, itu ialah Balasan Tidak Dipadankan, kemudian Failkan di bawah broker ini. Anda membacanya, jadi ia dikira dijamin, dan `Message-ID`-nya sendiri disimpan supaya balasan seterusnya platform itu dalam utas yang sama dipadankan dengan sendirinya. Tiada apa-apa disimpan sehingga anda melampirkan.

Masih tidak dipadankan: balasan daripada domain lain yang tidak memetik apa-apa daripada kami (banyak sistem tiket menghantar pengakuan pertamanya sebagai utas baharu), dan balasan untuk permintaan tanpa `Message-ID` yang disimpan, seperti yang ditandakan sebagai dihantar secara manual.

**Profil mana yang menerima balasan.** Apabila beberapa profil berkongsi peti mel, balasan difailkan di bawah profil yang e-melnya membawa `Message-ID` yang dipetik (`In-Reply-To` atau `References`). Balasan yang tidak memetik apa-apa pergi kepada profil yang paling baru menghantar e-mel kepada broker itu.

**Had sambungan.** `monitor` memberi setiap peti masuk 30 saat untuk bersambung, 60 saat bagi setiap perintah IMAP dan 5 minit keseluruhannya, jadi pelayan yang tergantung tidak dapat menghentikan imbasan.

Setelah anda bertindak ke atas balasan, alihkannya keluar daripada peti masuk (Trash tidak mengapa: ia
boleh dipulihkan, dan tiada apa-apa di sini yang mengosongkan tong sampah).

## Respons → tindakan

Pengelasan sepadan dengan `ResponseType` dalam `internal/inbox/response.go`.

| Balasan menyatakan | Jenis | Tindakan |
|---|---|---|
| Pemadaman selesai / disekat / "kami tidak lagi menyimpan data anda" | `success` | tiada: arkibkan mel |
| "Tiada rekod / tiada padanan untuk anda" daripada broker yang tulen | `no_data_held` (Tiada data disimpan) | tiada: mereka masih broker sebenar, pengikisan semula pada masa depan mungkin menyenaraikan anda lagi |
| "Kami bukan broker data" / "B2B sahaja, di luar skop" | `rejected` | semak dasar privasinya. Jika ia tidak menyimpan data orang selain pelanggannya sendiri: alih keluar entri daripada `data/brokers.yaml`, kemudian semak had minimum bilangan (di bawah). Jika ia hanya menyimpan orang dalam peranan kerja mereka: tetapkan `b2b: true` dan tambah nota bertarikh. Jika syarikat B2B meminta dikeluarkan daripada senarai: alih keluar dan catatkan dalam [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| "Kami tidak akan memproses ini melalui e-mel - gunakan borang / portal web kami" | `form_required` | tetapkan `email: ""`, tetapkan/segarkan `opt_out_url` kepada borang yang mereka namakan, tambah baris `notes:` bertarikh |
| "Kami hanya menyimpan data untuk negara X; berhenti menghantar permintaan dari tempat lain kepada kami" | - | tetapkan `countries: [XX]` (kod ISO) dan tambah baris `notes:` bertarikh; alih keluar entri sebaliknya jika mereka meminta penyingkiran |
| Tidak akan bertindak tanpa dokumen ID kerajaan | - | tolak dahulu dengan `delistd pipeline refuse-id <id> --send` (permintaan GDPR dan UK GDPR). Jika mereka berkeras: tetapkan `category: requires-id`, tambah baris `notes:` bertarikh (pengguna mengecualikan kategori ini secara pukal) |
| Pautan pengesahan / identiti untuk diklik | `confirmation_required` | klik padanya (atau jalankan `delistd confirm`): tiada perubahan data. `confirm` hanya membuka pautan `https` pada domain broker itu sendiri |
| "We hold only mobile advertising IDs; send your MAID / IDFA / AAID" | mana-mana (tanda, bukan jenis) | Ditandakan "Meminta ID pengiklanan". Jawab dengan `delistd pipeline reply-adid <id> [--label phone] --send` atau kotak "Balas dengan ID pengiklanan" pada halaman semakan. ID itu datang daripada `advertising_ids` profil dan dihantar sekali, kepada alamat broker itu sendiri. Jangan sekali-kali meletakkannya dalam templat permintaan atau `notes:`. Balasan yang disimpan lebih awal mendapat tanda itu selepas `delistd monitor --reclassify` |
| Lantunan balik / alamat mati | `bounced` | `delistd bounces mark <id>`, atau tetapkan `email: ""` + nota bertarikh secara manual. Jangan sekali-kali memadam broker sebenar kerana lantunan balik: `MarkEmailUnreachable` dalam `internal/broker/broker.go` wujud supaya rekod itu kekal untuk alamat yang berfungsi kemudian |
| Menolak berdasarkan pengecualian berkanun yang sebenar (FCRA / GLBA / DPPA), jalan buntu yang tulen | `rejected` | tetapkan `email: ""`, tambah baris `notes:` bertarikh yang memetik asasnya; kekalkan baris itu (lihat entri `goodhire`) |

Balasan `no_data_held` tidak memerlukan tindakan, tetapi semaknya dahulu: permintaan berpindah ke "Tiada data disimpan" hanya apabila balasan itu yakin (sekurang-kurangnya 0.7) dan tidak ditandakan untuk semakan. Baris subjek seperti "not found" atau "no record" tidak dikira sebagai penolakan dengan sendirinya; kandungan mesej yang menentukan. Gunakan tindakan klasifikasi semula (`monitor --reclassify`) pada balasan lama yang masih menunjukkan `rejected` dan berbunyi seperti tiada rekod. Balasan bersyarat dan permintaan pengesahan identiti masih memerlukan semakan.

Klasifikasi semula berfungsi daripada teks yang disimpan, tanpa mengambil mel. Ia menyelesaikan permintaan semasa dan kerja belum selesai yang digantikan hanya apabila balasan terkini yakin, dan mengekalkan permintaan dan tugas yang lebih baharu, kerja yang selesai atau dilangkau, kemajuan aliran kerja manual, mesej asal dan nota tugas.

"Alih keluar entri" berbanding "kosongkan e-mel" ialah keputusan penilaian: padam apabila
syarikat itu benar-benar bukan broker dan tiada apa-apa untuk dikembalikan; kosongkan + nota
apabila mereka broker yang anda tidak dapat hubungi melalui e-mel, atau jalan buntu yang wajar diingati.

## Menyunting `data/brokers.yaml`

- **Nota bertarikh**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Tambah pada nota sedia ada dan jangan gantikan sejarahnya.
- **Commit**: perubahan sebanyak satu entri bagi setiap commit jika praktikal, berskop `fix(brokers):` atau `chore(brokers):`. Conventional Commits; release-please membacanya.
- **Fail yang dijana**: `site/data/brokers.json` dan `site/data/guides.json` dihasilkan oleh `delistd guides` dan diabaikan git; Hugo membina halaman panduan daripadanya (`site/content/brokers/_content.gotmpl`). Jangan jana semula untuk suntingan data.
- **Had minimum bilangan**: selepas sebarang penambahan/pengalihan keluar, jalankan `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, laman web dan halaman persediaan web semuanya menyatakan "1,400+": pastikan bilangan sebenar pada atau melebihi 1,400 atau betulkan kesemuanya ([auditing.md](auditing.md#the-public-count-claim)). CI `internal/broker` juga gagal di bawah `MinSaneBrokerCount` (200).
