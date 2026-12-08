<!-- description: Hantar dan jejak permintaan penyingkiran untuk lebih daripada seorang daripada satu pemasangan Delistd, dengan sejarah yang sepenuhnya berasingan bagi setiap profil. -->

# Berbilang profil

Satu pemasangan boleh menghantar dan menjejak permintaan penyingkiran untuk lebih daripada satu identiti (pasangan, ahli keluarga) daripada konfigurasi, senarai broker dan peti masuk yang sama, dengan sejarah, status saluran paip dan tugas penghantaran setiap profil dipisahkan. Kebanyakan pemasangan hanya memerlukan profil yang dicipta `delistd init`; semua di bawah ini penting sebaik sahaja anda menjalankan `delistd profile add`.

Pemasangan satu profil tidak memerlukan sebarang perubahan. `config.Load` memindahkan blok `profile:` peringkat atas yang lama (pra-0.11) ke dalam `profiles:` sebagai `id: default` dan menyimpan yang asal sebagai `config.yaml.1x.bak`. Dalam sejarah, lajur `profile_id TEXT NOT NULL DEFAULT 'default'` ditambah pada `removal_requests`, `broker_responses` dan `pending_tasks`, yang mengisi semula setiap baris lama; `TestMigrationBackfillsExistingRowsToDefaultProfile` menyemaknya.

## Konfigurasi

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` ialah senarai yang diselesaikan (satu `default` kosong sebelum persediaan); `PrimaryProfile()` ialah entri `default`, jika tiada maka yang pertama, dan itulah yang disunting oleh `init`.
- `GetProfile(id)` menyelesaikan satu: `id` kosong dengan satu profil ialah profil itu, `id` kosong dengan beberapa profil ialah ralat yang menyenaraikan ID (inilah sebabnya `--profile` "diwajibkan jika kabur"), dan `id` bukan kosong dipadankan tanpa mengira huruf besar atau kecil, atau menghasilkan ralat.
- `Validate()` menyemak setiap profil (ID unik tanpa mengira huruf besar atau kecil, nama dan e-mel diwajibkan).

Kod terletak dalam `internal/config/profiles.go` dan `mail.go`.

### Akaun e-mel bagi setiap profil

Secara lalai setiap profil berkongsi blok `email:` (SMTP) dan `inbox:` (IMAP) peringkat atas. Profil boleh menetapkan blok `mail:` sendiri sebagai ganti, supaya permintaan setiap orang tidak bertimbun pada satu alamat, yang merendahkan had penghantaran bagi setiap broker dan memudahkan balasan dikaitkan ([#75](https://github.com/drumandbytes/delistd/issues/75)):

```yaml
profiles:
  - id: spouse
    first_name: ...
    mail:
      email:               # replaces the shared email: block for this profile's sends
        from: spouse@example.org
        smtp: { host: smtp.fastmail.com, port: 465, username: spouse@example.org, password: app-password }
      inbox:               # replaces the shared inbox: block for this profile's replies
        enabled: true
        provider: fastmail # a preset id fills server and port, or set them directly
        email: spouse@example.org
        password: app-password
```

Kedua-dua medan adalah pilihan: profil boleh menghantar daripada akaunnya sendiri dan masih berkongsi peti masuk lalai, atau sebaliknya. Pembekal hantar sahaja (Amazon SES) hanya mendapat `email`, jadi balasan mereka kembali kepada peti masuk kongsi.

`EmailForProfile(p)` dan `InboxForProfile(p)` mengembalikan akaun yang berkesan (penggantian, jika tiada maka blok kongsi); setiap laluan penghantaran melalui `EmailForProfile`. `ConfiguredInboxes()` menyenaraikan setiap peti masuk berbeza yang didayakan merentas profil, dinyahduplikasi mengikut alamat: `delistd monitor` mengimbas setiap satu (serentak hanya di bawah `--watch`; setiap peti masuk dihadkan oleh tamat masa imbasan 5 minit), manakala imbasan, imbas semula dan klasifikasi semula UI web hanya meliputi peti masuk profil aktif, jadi jalankan `monitor` untuk kesemuanya. `delistd profile add|edit` dan borang profil web (`partials/mail-account.html`, `mailform.go`) menetapkan penggantian dengan pratetap yang sama seperti persediaan.

## Skop sejarah

Hampir setiap kaedah `history.Store` menerima `profileID` dan menapis mengikutnya. Satu sengaja dibuat global, `GetAllBrokerResponses`, kerana ia bertindak pada satu peti masuk kongsi.

**Peti masuk kongsi.** Peti mel yang dikongsi beberapa profil membawa semua balasan mereka bersama-sama, jadi balasan dikaitkan dengan profil yang sebenarnya menghantar e-mel kepada broker itu, bukan dengan profil mana yang aktif dalam sesi yang melakukan imbasan. `Store.ResolveProfileForReply(brokerID, refs)` mula-mula mencari baris `removal_requests` yang `Message-ID`-nya dipetik oleh balasan (`In-Reply-To`, kemudian `References`, tidak peka huruf besar-kecil, kurungan sudut diabaikan). Hanya apabila tiada yang sepadan ia kembali kepada `ResolveProfileForBroker`, permintaan terkini kepada broker itu merentas semua profil (kemudian `default`). `inbox.RecordReply` memanggilnya bagi setiap e-mel sebelum menyimpan balasan yang telah dikelaskan. Dua profil yang menulis kepada broker yang sama oleh itu masing-masing mendapat balasan sendiri apabila ia memetik mesej mereka.

**Had harian kongsi.** Had penghantaran pembekal dimiliki oleh akaun, jadi `options.daily_send_limit` dikira bagi setiap peti mel: `Config.MailboxProfileIDs` menyenaraikan setiap profil yang menghantar melalui hos SMTP dan nama pengguna yang sama (tidak peka huruf besar-kecil), dan `send` mengira penghantaran 24 jam terakhir daripada kesemuanya. Profil dengan akaun `mail.email` sendiri hanya mengira dirinya. E-mel pemadaman akaun dikira dalam jumlah yang sama. Profil yang berkongsi satu akaun oleh itu berkongsi satu had, bukan satu setiap seorang.

## CLI

Bendera global `--profile <id>` melalui `resolveProfile(cfg)` dan terpakai pada `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft` dan `mark-sent`. `profile list|add|edit|remove` menguruskan entri. Menjalankan semula `init` pada konfigurasi sedia ada mengekalkan profil yang ditambah dengan `profile add`, dan memastikan entri `default` selaras dengan medan yang baru anda masukkan semula.

## UI web

- Profil aktif ialah kuki biasa, `delistd_profile`, bukan `SessionStore`, yang wujud hanya untuk wizard persediaan. `Server.activeProfile(r)` mengesahkannya terhadap profil yang dikonfigurasikan dan kembali kepada yang pertama.
- `POST /api/profile` (`handleAPISwitchProfile`) mengesahkan `profile_id`, menetapkan kuki dan mengubah hala ke nilai `redirect` asal yang sama.
- Data templat setiap halaman membawa `Profiles`, `ActiveProfile` dan `CurrentPath`, supaya navigasi boleh memaparkan penukar (`<select>` yang dihantar secara automatik, dipaparkan hanya dengan lebih daripada satu profil) tanpa setiap pengendali menyambungkannya.
- Tugas penghantaran membawa `ProfileID`, dan `JobManager.GetActive(profileID)` serta `CreateIfNoActive(total, profileID)` berskop profil, jadi dua profil boleh menghantar pada masa yang sama tanpa konflik "job already active".

## Menambah laluan data bagi setiap profil

Kaedah `history.Store` baharu atau laluan web atau CLI yang menyentuh data khusus pengguna menerima `profileID` dan menapis mengikutnya, seperti yang sedia ada. Jika data datang daripada peti masuk kongsi, selesaikan pemiliknya dengan `ResolveProfileForBroker` dan bukan menggunakan profil aktif.
