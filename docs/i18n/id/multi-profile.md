<!-- description: Kirim dan lacak permintaan penghapusan untuk lebih dari satu orang dari satu instalasi Delistd, dengan riwayat yang sepenuhnya terpisah untuk setiap profil. -->

# Beberapa profil

Satu instalasi dapat mengirim dan melacak permintaan penghapusan untuk lebih dari satu identitas (pasangan, anggota keluarga) dari konfigurasi, daftar broker, dan kotak masuk yang sama, dengan riwayat, status alur, dan job pengiriman setiap profil dipisahkan. Sebagian besar instalasi hanya memerlukan profil yang dibuat `delistd init`; semua yang di bawah ini penting begitu Anda menjalankan `delistd profile add`.

Instalasi dengan satu profil tidak memerlukan perubahan apa pun. `config.Load` memindahkan blok `profile:` tingkat atas versi lama (sebelum 0.11) ke `profiles:` sebagai `id: default` dan menyimpan aslinya sebagai `config.yaml.1x.bak`. Di riwayat, kolom `profile_id TEXT NOT NULL DEFAULT 'default'` ditambahkan ke `removal_requests`, `broker_responses`, dan `pending_tasks`, yang mengisi ulang setiap baris lama; `TestMigrationBackfillsExistingRowsToDefaultProfile` memeriksanya.

## Konfigurasi

```yaml
profiles:
  - id: default        # created by `delistd init` or web setup
    first_name: ...
  - id: spouse
    first_name: ...
```

- `GetProfiles()` adalah daftar yang sudah diselesaikan (satu `default` kosong sebelum penyiapan); `PrimaryProfile()` adalah entri `default`, atau jika tidak ada, yang pertama, dan itulah yang diubah oleh `init`.
- `GetProfile(id)` menyelesaikan satu profil: `id` kosong dengan satu profil berarti profil itu, `id` kosong dengan beberapa profil adalah kesalahan yang mencantumkan ID-nya (inilah sebabnya `--profile` “wajib jika ambigu”), dan `id` yang tidak kosong dicocokkan tanpa membedakan huruf besar/kecil atau menghasilkan kesalahan.
- `Validate()` memeriksa setiap profil (ID unik tanpa membedakan huruf besar/kecil, nama dan email wajib).

Kodenya ada di `internal/config/profiles.go` dan `mail.go`.

### Akun email per profil

Secara default setiap profil berbagi blok `email:` (SMTP) dan `inbox:` (IMAP) tingkat atas. Sebuah profil dapat menetapkan blok `mail:` sendiri, sehingga permintaan setiap orang tidak menumpuk pada satu alamat, yang menurunkan batas pengiriman per broker dan membuat balasan lebih mudah dikaitkan ([#75](https://github.com/drumandbytes/delistd/issues/75)):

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

Kedua kolom bersifat opsional: sebuah profil dapat mengirim dari akunnya sendiri dan tetap berbagi kotak masuk default, atau sebaliknya. Penyedia khusus kirim (Amazon SES) hanya mendapat `email`, sehingga balasannya kembali ke kotak masuk bersama.

`EmailForProfile(p)` dan `InboxForProfile(p)` mengembalikan akun yang berlaku (override, atau jika tidak ada, blok bersama); setiap jalur pengiriman melewati `EmailForProfile`. `ConfiguredInboxes()` mendaftar setiap kotak masuk aktif yang berbeda di semua profil, dihapus duplikatnya berdasarkan alamat: `delistd monitor` memindai masing-masing (bersamaan hanya dengan `--watch`; setiap kotak masuk dibatasi batas waktu pemindaian 5 menit), sedangkan pemindaian, pemindaian ulang, dan reklasifikasi di antarmuka web hanya mencakup kotak masuk profil aktif, jadi jalankan `monitor` untuk semuanya. `delistd profile add|edit` dan formulir profil web (`partials/mail-account.html`, `mailform.go`) menetapkan override dengan preset yang sama seperti penyiapan.

## Pemisahan riwayat

Hampir setiap metode `history.Store` menerima `profileID` dan menyaring berdasarkan itu. Satu metode sengaja bersifat global, `GetAllBrokerResponses`, karena bekerja pada satu kotak masuk bersama.

**Kotak masuk bersama.** Kotak surat yang dipakai beberapa profil memuat semua balasan mereka sekaligus, sehingga balasan dikaitkan dengan profil yang benar-benar mengirim email ke broker itu, bukan profil mana pun yang aktif dalam sesi yang sedang memindai. `Store.ResolveProfileForReply(brokerID, refs)` pertama-tama mencari baris `removal_requests` yang `Message-ID`-nya dikutip balasan (`In-Reply-To`, lalu `References`, tidak peka huruf besar/kecil, tanda kurung sudut diabaikan). Hanya bila tidak ada yang cocok, fungsi ini kembali ke `ResolveProfileForBroker`, yaitu permintaan terbaru ke broker itu di semua profil (lalu `default`). `inbox.RecordReply` memanggilnya per email sebelum menyimpan balasan yang sudah diklasifikasikan. Dua profil yang menulis ke broker yang sama karena itu masing-masing mendapat balasannya sendiri bila balasan mengutip pesan mereka.

**Batas harian bersama.** Batas pengiriman penyedia melekat pada akun, jadi `options.daily_send_limit` dihitung per kotak surat: `Config.MailboxProfileIDs` mendaftar setiap profil yang mengirim lewat host SMTP dan nama pengguna yang sama (tidak peka huruf besar/kecil), dan `send` menghitung pengiriman 24 jam terakhir dari semuanya. Profil dengan akun `mail.email` sendiri hanya menghitung dirinya. Email penghapusan akun dihitung dalam total yang sama. Profil yang berbagi satu akun karena itu berbagi satu batas, bukan satu per profil.

## CLI

Flag global `--profile <id>` melewati `resolveProfile(cfg)` dan berlaku untuk `send`, `status`, `monitor`, `pipeline`, `fill`, `confirm`, `mark-bounced`, `export`, `draft`, dan `mark-sent`. `profile list|add|edit|remove` mengelola entrinya. Menjalankan ulang `init` pada konfigurasi yang sudah ada mempertahankan profil yang ditambahkan dengan `profile add`, dan menjaga entri `default` tetap selaras dengan kolom yang baru saja Anda masukkan ulang.

## Antarmuka web

- Profil aktif adalah cookie biasa, `delistd_profile`, bukan `SessionStore`, yang hanya ada untuk wizard penyiapan. `Server.activeProfile(r)` memvalidasinya terhadap profil yang dikonfigurasi dan kembali ke yang pertama.
- `POST /api/profile` (`handleAPISwitchProfile`) memvalidasi `profile_id`, menetapkan cookie, dan mengalihkan ke nilai `redirect` yang berasal dari asal yang sama.
- Data templat setiap halaman membawa `Profiles`, `ActiveProfile`, dan `CurrentPath`, sehingga navigasi dapat menampilkan pengalih (`<select>` yang dikirim otomatis, hanya tampil jika ada lebih dari satu profil) tanpa setiap handler harus menyambungkannya.
- Job pengiriman membawa `ProfileID`, dan `JobManager.GetActive(profileID)` serta `CreateIfNoActive(total, profileID)` dibatasi per profil, sehingga dua profil dapat mengirim bersamaan tanpa benturan “job sudah aktif”.

## Menambahkan jalur data per profil

Metode `history.Store` baru atau jalur web atau CLI yang menyentuh data khusus pengguna menerima `profileID` dan menyaring berdasarkan itu, seperti yang sudah ada. Jika datanya berasal dari kotak masuk bersama, selesaikan pemiliknya dengan `ResolveProfileForBroker` alih-alih memakai profil aktif.
