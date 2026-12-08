<!-- description: Cara menangani balasan broker data kepada permintaan penyingkiran anda: pengesahan, semakan ID, penolakan, dan apa yang dikelaskan Delistd secara automatik. -->

# Menangani balasan broker

Apa yang perlu dilakukan apabila broker data menjawab permintaan penyingkiran. Kebanyakan balasan tidak memerlukan
perubahan repo; yang memerlukannya ialah fakta peringkat broker, direkodkan dalam `data/brokers.yaml`.

## Bagaimana balasan sampai kepada anda

Balasan masuk ke peti mel yang anda gunakan untuk menghantar. `delistd monitor` mengambil mel
domain broker melalui IMAP, mengelaskan setiap satu (`internal/inbox/classify.go`) dan menulis baris
sejarah dan saluran paip; `delistd pipeline` menunjukkan apa yang masih memerlukan manusia.
Membaca peti masuk secara manual ialah kerja yang sama tanpa penulisan pangkalan data.

Status bagi setiap permintaan (dihantar, diakui, disahkan, tertunggak) terdapat dalam peti mel anda dan
sejarah SQLite; bukan dalam repo ini. Hanya fakta tentang *broker itu sendiri* masuk ke dalam
`data/brokers.yaml`. Lihat [EU-NOTES.md](../EU-NOTES.md) tentang sebab tiada
fail status semakan di sini.

**Penghantar tidak disahkan.** Pengepala `From` boleh dipalsukan, jadi balasan yang berbunyi seperti berjaya atau "tiada data disimpan" hanya dipercayai apabila pelayan penerima menjamin penghantar (`dmarc=pass`, atau `dkim=pass` untuk domain penghantar) atau balasan itu memetik `Message-ID` e-mel yang Delistd hantar kepada broker itu. Jika tidak, ia disimpan, ditandakan "perlu semakan" dengan keyakinannya dihadkan pada 0.5, dan tidak memajukan peringkat saluran; halaman **Saluran Paip** menunjukkannya untuk anda baca. Mel tanpa pengepala `Authentication-Results` dikira tidak disahkan, bukan dipalsukan. Notis lantun menjalani semakan yang sama: notis untuk alamat broker sebenar tanpa keputusan DMARC atau DKIM yang lulus dilaporkan sebagai tidak disahkan dan tidak sekali-kali dikosongkan secara automatik.

**Profil mana yang menerima balasan.** Apabila beberapa profil berkongsi peti mel, balasan difailkan di bawah profil yang e-melnya membawa `Message-ID` yang dipetik (`In-Reply-To` atau `References`). Balasan yang tidak memetik apa-apa pergi kepada profil yang paling baru menghantar e-mel kepada broker itu.

**Had sambungan.** `monitor` memberi setiap peti masuk 30 saat untuk bersambung, 60 saat bagi setiap perintah IMAP dan 5 minit keseluruhannya, jadi pelayan yang tergantung tidak dapat menghentikan imbasan.

Setelah anda bertindak ke atas balasan, alihkannya keluar daripada peti masuk (Trash tidak mengapa: ia
boleh dipulihkan, dan tiada apa-apa di sini yang mengosongkan tong sampah).

## Respons → tindakan

Pengelasan sepadan dengan `ResponseType` dalam `internal/inbox/response.go`.

| Balasan menyatakan | Jenis | Tindakan |
|---|---|---|
| Pemadaman selesai / ditindas / "kami tidak lagi menyimpan data anda" | `success` | tiada: arkibkan mel |
| "Tiada rekod / tiada padanan untuk anda" daripada broker yang tulen | `no_data_held` (Tiada data disimpan) | tiada: mereka masih broker sebenar, pengikisan semula pada masa depan mungkin menyenaraikan anda lagi |
| "Kami bukan broker data" / "B2B sahaja, di luar skop" | `rejected` | alih keluar entri daripada `data/brokers.yaml`, kemudian semak had minimum bilangan (di bawah) |
| "Kami tidak akan memproses ini melalui e-mel - gunakan borang / portal web kami" | `form_required` | tetapkan `email: ""`, tetapkan/segarkan `opt_out_url` kepada borang yang mereka namakan, tambah baris `notes:` bertarikh |
| "Kami hanya menyimpan data untuk negara X; berhenti menghantar permintaan dari tempat lain kepada kami" | - | tetapkan `countries: [XX]` (kod ISO) dan tambah baris `notes:` bertarikh; alih keluar entri sebaliknya jika mereka meminta penyingkiran |
| Tidak akan bertindak tanpa dokumen ID kerajaan | - | tetapkan `category: requires-id`, tambah baris `notes:` bertarikh (pengguna mengecualikan kategori ini secara pukal) |
| Pautan pengesahan / identiti untuk diklik | `confirmation_required` | klik padanya (atau jalankan `delistd confirm`): tiada perubahan data. `confirm` hanya membuka pautan `https` pada domain broker itu sendiri |
| Lantunan balik / alamat mati | `bounced` | `delistd mark-bounced <id>`, atau tetapkan `email: ""` + nota bertarikh secara manual. Jangan sekali-kali memadam broker sebenar kerana lantunan balik: `MarkEmailUnreachable` dalam `internal/broker/broker.go` wujud supaya rekod itu kekal untuk alamat yang berfungsi kemudian |
| Menolak berdasarkan pengecualian berkanun yang sebenar (FCRA / GLBA / DPPA), jalan buntu yang tulen | `rejected` | tetapkan `email: ""`, tambah baris `notes:` bertarikh yang memetik asasnya; kekalkan baris itu (lihat entri `goodhire`) |

Balasan `no_data_held` tidak memerlukan tindakan, tetapi semaknya dahulu: permintaan berpindah ke "Tiada data disimpan" hanya apabila balasan itu yakin (sekurang-kurangnya 0.7) dan tidak ditandakan untuk semakan. Baris subjek seperti "not found" atau "no record" tidak dikira sebagai penolakan dengan sendirinya; kandungan mesej yang menentukan. Gunakan tindakan klasifikasi semula (`monitor --reclassify`) pada balasan lama yang masih menunjukkan `rejected` dan berbunyi seperti tiada rekod. Balasan bersyarat dan permintaan pengesahan identiti masih memerlukan semakan.

Klasifikasi semula berfungsi daripada teks yang disimpan, tanpa mengambil mel. Ia menyelesaikan permintaan semasa dan kerja belum selesai yang digantikan hanya apabila balasan terkini yakin, dan mengekalkan permintaan dan tugas yang lebih baharu, kerja yang selesai atau dilangkau, kemajuan saluran paip manual, mesej asal dan nota tugas.

"Alih keluar entri" berbanding "kosongkan e-mel" ialah keputusan penilaian: padam apabila
syarikat itu benar-benar bukan broker dan tiada apa-apa untuk dikembalikan; kosongkan + nota
apabila mereka broker yang anda tidak dapat hubungi melalui e-mel, atau jalan buntu yang wajar diingati.

## Menyunting `data/brokers.yaml`

- **Nota bertarikh**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Tambah pada nota sedia ada dan jangan gantikan sejarahnya.
- **Commit**: perubahan sebanyak satu entri bagi setiap commit jika praktikal, berskop `fix(brokers):` atau `chore(brokers):`. Conventional Commits; release-please membacanya.
- **Fail yang dijana**: `site/data/brokers.json` dan `site/data/guides.json` dihasilkan oleh `delistd guides` dan diabaikan git; Hugo membina halaman panduan daripadanya (`site/content/brokers/_content.gotmpl`). Jangan jana semula untuk suntingan data.
- **Had minimum bilangan**: selepas sebarang penambahan/pengalihan keluar, jalankan `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, dan `EU-NOTES.md` semuanya menyatakan "1,300+": pastikan bilangan sebenar pada atau melebihi 1,300 atau betulkan dokumen tersebut. CI `internal/broker` juga gagal di bawah `MinSaneBrokerCount` (200).
